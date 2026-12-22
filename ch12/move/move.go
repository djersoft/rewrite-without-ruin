// Package move copies customers from the old database to the new one
// while the old one is still in use.
package move

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Customer is an account the way the new system sees it.
type Customer struct {
	Account  string
	Name     string
	Email    string // empty if there isn't one
	Balance  int64  // cents
	ClosedOn string // 2015-06-30, or empty
}

// convert turns an old row into a Customer, or says why it can't.
func convert(acct, name, email string, cents int64, closed string) (
	Customer, error) {
	c := Customer{Account: acct, Name: strings.TrimRight(name, " "),
		Email: strings.TrimRight(email, " "), Balance: cents}
	if c.Name == "" {
		return c, errors.New("no name")
	}
	if closed != "00000000" {
		day, err := time.Parse("20060102", closed)
		if err != nil {
			return c, fmt.Errorf("closed on %q, which isn't a date",
				closed)
		}
		c.ClosedOn = day.Format("2006-01-02")
	}
	return c, nil
}

// Mover copies from one database to the other. Only run one at a time.
type Mover struct {
	Old, New *pgx.Conn
}

// readOld returns the accounts that exist, and the reasons for the ones
// that can't be converted.
func (m *Mover) readOld(ctx context.Context, accounts []string) (
	map[string]Customer, map[string]string, error) {
	rows, err := m.Old.Query(ctx, `
		SELECT acct_no::text, cust_name::text, email::text,
		       (balance * 100)::bigint, closed_on::text
		FROM account WHERE acct_no = ANY($1::text[]::bpchar[])`,
		accounts)
	if err != nil {
		return nil, nil, err
	}
	good, bad := map[string]Customer{}, map[string]string{}
	var acct, name, email, closed string
	var cents int64
	_, err = pgx.ForEachRow(rows,
		[]any{&acct, &name, &email, &cents, &closed}, func() error {
			c, err := convert(acct, name, email, cents, closed)
			if err != nil {
				bad[acct] = err.Error()
			} else {
				good[acct] = c
			}
			return nil
		})
	return good, bad, err
}

const upsert = `
	INSERT INTO customer
	    (account, name, email, balance_cents, closed_on)
	VALUES ($1, $2, nullif($3, ''), $4, nullif($5, '')::date)
	ON CONFLICT (account) DO UPDATE SET
	    name = excluded.name, email = excluded.email,
	    balance_cents = excluded.balance_cents,
	    closed_on = excluded.closed_on`

// Copy makes the new database agree with the old one for these
// accounts. It's safe to do it again.
func (m *Mover) Copy(ctx context.Context, accounts []string) error {
	return m.copy(ctx, accounts, "", nil)
}

// copy can also save something in the same transaction.
func (m *Mover) copy(ctx context.Context, accounts []string,
	also string, args []any) error {
	good, bad, err := m.readOld(ctx, accounts)
	if err != nil {
		return err
	}
	var b pgx.Batch
	for _, a := range accounts {
		b.Queue("DELETE FROM not_copied WHERE account = $1", a)
		if c, ok := good[a]; ok {
			b.Queue(upsert, c.Account, c.Name, c.Email, c.Balance,
				c.ClosedOn)
			continue
		}
		b.Queue("DELETE FROM customer WHERE account = $1", a)
		if reason, ok := bad[a]; ok {
			b.Queue("INSERT INTO not_copied VALUES ($1, $2)", a, reason)
		}
	}
	if also != "" {
		b.Queue(also, args...)
	}
	return pgx.BeginFunc(ctx, m.New, func(tx pgx.Tx) error {
		return tx.SendBatch(ctx, &b).Close()
	})
}

// Backfill copies the next few accounts, and reports whether that was
// the last of them. It carries on from where it stopped.
func (m *Mover) Backfill(ctx context.Context, size int) (bool, error) {
	var last string
	var finished bool
	err := m.New.QueryRow(ctx,
		"SELECT last_done, finished FROM backfill").
		Scan(&last, &finished)
	if err != nil || finished {
		return finished, err
	}
	accounts, err := m.list(ctx, m.Old, `
		SELECT acct_no::text FROM account
		WHERE acct_no > $1::text::bpchar ORDER BY acct_no LIMIT $2`,
		last, size)
	if err != nil {
		return false, err
	}
	if len(accounts) == 0 {
		_, err := m.New.Exec(ctx, "UPDATE backfill SET finished = true")
		return err == nil, err
	}
	return false, m.copy(ctx, accounts,
		"UPDATE backfill SET last_done = $1",
		[]any{accounts[len(accounts)-1]})
}

func (m *Mover) list(ctx context.Context, db *pgx.Conn, sql string,
	args ...any) ([]string, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// Changes copies accounts that have changed, and says how many entries
// it dealt with.
func (m *Mover) Changes(ctx context.Context, limit int) (int, error) {
	rows, err := m.Old.Query(ctx, `
		SELECT change_no, acct_no::text FROM account_change
		ORDER BY change_no LIMIT $1`, limit)
	if err != nil {
		return 0, err
	}
	var numbers []int64
	var accounts []string
	seen := map[string]bool{}
	var number int64
	var acct string
	_, err = pgx.ForEachRow(rows, []any{&number, &acct}, func() error {
		numbers = append(numbers, number)
		if !seen[acct] {
			seen[acct] = true
			accounts = append(accounts, acct)
		}
		return nil
	})
	if err != nil || len(numbers) == 0 {
		return 0, err
	}
	// First copy, and only then cross them off.
	if err := m.Copy(ctx, accounts); err != nil {
		return 0, err
	}
	_, err = m.Old.Exec(ctx,
		"DELETE FROM account_change WHERE change_no = ANY($1)", numbers)
	return len(numbers), err
}

// CatchUp deals with changes until there are none left.
func (m *Mover) CatchUp(ctx context.Context) error {
	for {
		n, err := m.Changes(ctx, 500)
		if err != nil || n == 0 {
			return err
		}
	}
}

// Run does the whole backfill, with a rest after each part so that the
// old system can get on with its work.
func (m *Mover) Run(ctx context.Context, size int,
	rest time.Duration) error {
	for {
		finished, err := m.Backfill(ctx, size)
		if err != nil {
			return err
		}
		if err := m.CatchUp(ctx); err != nil {
			return err
		}
		if finished {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(rest):
		}
	}
}
