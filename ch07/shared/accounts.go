// Package shared works with a database that belongs to an older system.
package shared

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DB is a connection, a pool or a transaction.
type DB interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
	Begin(context.Context) (pgx.Tx, error)
}

// Account is what the website knows about a customer.
type Account struct {
	Number   string
	Name     string
	Email    *string // nil if we don't have one
	Balance  int64   // cents
	Closed   bool
	ClosedOn *time.Time
	Version  string // changes whenever anybody changes the row
}

func Get(ctx context.Context, db DB, number string) (Account, error) {
	var a Account
	err := db.QueryRow(ctx, `
		SELECT account, name, email, balance_cents, closed,
		       closed_on, version
		FROM portal.account WHERE account = $1`, number).
		Scan(&a.Number, &a.Name, &a.Email, &a.Balance, &a.Closed,
			&a.ClosedOn, &a.Version)
	return a, err
}

// ErrChanged means that somebody else has changed the account since we
// read it. Read it again, and ask the customer again if you have to.
var ErrChanged = errors.New("the account has changed")

const emailSize = 40 // the old column can't hold any more

// ChangeEmail replaces the email address, but only if the account is
// still the way it was when we read it.
func ChangeEmail(ctx context.Context, db DB, a Account,
	email string) error {
	if utf8.RuneCountInString(email) > emailSize {
		return fmt.Errorf("the address is longer than %d", emailSize)
	}
	tag, err := db.Exec(ctx, `
		UPDATE public.account
		SET email = $1, changed_by = 'PORTAL'
		WHERE acct_no = $2 AND xmin::text = $3`,
		email, a.Number, a.Version)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrChanged
	}
	return nil
}
