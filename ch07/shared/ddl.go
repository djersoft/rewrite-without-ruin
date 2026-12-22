package shared

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// ChangeTable runs an ALTER TABLE without making a queue. If it can't
// get the table to itself within the wait time, it steps aside, lets
// the others through, and tries again later.
func ChangeTable(ctx context.Context, db DB, sql string,
	wait time.Duration, tries int) error {
	var err error
	for i := 0; i < tries; i++ {
		if i > 0 {
			select {
			case <-time.After(5 * wait):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if err = changeOnce(ctx, db, sql, wait); !isLockTimeout(err) {
			return err
		}
	}
	return fmt.Errorf("gave up after %d tries: %w", tries, err)
}

func changeOnce(ctx context.Context, db DB, sql string,
	wait time.Duration) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // does nothing after a commit
	_, err = tx.Exec(ctx, fmt.Sprintf(
		"SET LOCAL lock_timeout = %d", wait.Milliseconds()))
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, sql); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func isLockTimeout(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "55P03"
}
