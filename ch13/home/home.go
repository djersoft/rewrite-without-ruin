// Package home moves customers from the old system to the new one, and
// back. At any moment, at most one of the two can change a customer.
package home

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/djersoft/rewrite-without-ruin/ch12/move"
)

// Movers moves customers. Its connections belong to the copier.
type Movers struct {
	copier *move.Mover
	old    *pgx.Conn
	new    *pgx.Conn
}

func New(ctx context.Context, m *move.Mover) (*Movers, error) {
	const iAmTheCopier = "SET tallow.copier = 'on'"
	_, err1 := m.Old.Exec(ctx, iAmTheCopier)
	_, err2 := m.New.Exec(ctx, iAmTheCopier)
	return &Movers{m, m.Old, m.New}, errors.Join(err1, err2)
}

// ToNew moves a customer to the new system. If it stops halfway, do it
// again.
func (m *Movers) ToNew(ctx context.Context, account string) error {
	// 1. Take it away from the old system. If somebody is changing it
	// right now, this waits until they've finished.
	err := pgx.BeginFunc(ctx, m.old, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "SELECT FROM account"+
			" WHERE acct_no = $1 FOR UPDATE", account)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "INSERT INTO moved VALUES ($1)"+
			" ON CONFLICT DO NOTHING", account)
		return err
	})
	if err != nil {
		return err
	}
	// 2. Nobody can change it now, so copy it.
	if err := m.copier.Copy(ctx, []string{account}); err != nil {
		return err
	}
	// 3. Give it to the new system.
	tag, err := m.new.Exec(ctx,
		"UPDATE customer SET here = true WHERE account = $1", account)
	if err == nil && tag.RowsAffected() == 0 {
		err = m.isHere(ctx, account)
	}
	return err
}

// isHere complains if the account hasn't arrived.
func (m *Movers) isHere(ctx context.Context, account string) error {
	var here bool
	err := m.new.QueryRow(ctx,
		"SELECT here FROM customer WHERE account = $1", account).
		Scan(&here)
	if err == nil && !here {
		err = errors.New("account " + account + " didn't arrive")
	}
	return err
}

// ToOld moves a customer back. It's the same three steps.
func (m *Movers) ToOld(ctx context.Context, account string) error {
	var name, email, closed string
	var cents int64
	err := m.new.QueryRow(ctx, `
		UPDATE customer SET here = false WHERE account = $1
		RETURNING name, coalesce(email, ''), balance_cents,
		    coalesce(to_char(closed_on, 'YYYYMMDD'), '00000000')`,
		account).Scan(&name, &email, &cents, &closed)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, m.old, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE account SET cust_name = $2, email = $3,
			    balance = $4::bigint / 100.0, closed_on = $5,
			    changed_by = 'MOVED'
			WHERE acct_no = $1
			AND EXISTS (SELECT FROM moved WHERE acct_no = $1)`,
			account, name, email, cents, closed)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx,
			"DELETE FROM moved WHERE acct_no = $1", account)
		return err
	})
}

// Follow moves everybody to where they should be, and says how many
// went in each direction.
func (m *Movers) Follow(ctx context.Context,
	isNew func(account string) bool) (there, back int, err error) {
	rows, err := m.old.Query(ctx, `
		SELECT a.acct_no::text, m.acct_no IS NOT NULL
		FROM account a LEFT JOIN moved m USING (acct_no)
		ORDER BY a.acct_no`)
	if err != nil {
		return 0, 0, err
	}
	type entry struct {
		Account string
		Moved   bool
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[entry])
	if err != nil {
		return 0, 0, err
	}
	for _, e := range list {
		switch want := isNew(e.Account); {
		case want && !e.Moved:
			err = m.ToNew(ctx, e.Account)
			there++
		case !want && e.Moved:
			err = m.ToOld(ctx, e.Account)
			back++
		}
		if err != nil {
			return there, back, err
		}
	}
	return there, back, nil
}
