package shared

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Limit is the most rows that a job should ever remove from a table.
type Limit struct {
	Table string
	Max   int64
}

// Guard runs a job that deletes things. It counts the rows in every
// table on the list before and after. If more have gone than we
// expected, it puts everything back.
func Guard(ctx context.Context, conn *pgx.Conn, limits []Limit,
	job func(pgx.Tx) error) error {
	// In this mode we don't see what others are doing meanwhile, so
	// their changes can't upset the count.
	tx, err := conn.BeginTx(ctx,
		pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // does nothing after a commit

	before, err := count(ctx, tx, limits)
	if err != nil {
		return err
	}
	if err := job(tx); err != nil {
		return err
	}
	after, err := count(ctx, tx, limits)
	if err != nil {
		return err
	}
	var problems []string
	for i, l := range limits {
		if gone := before[i] - after[i]; gone > l.Max {
			problems = append(problems, fmt.Sprintf(
				"%s: %d of %d rows, limit %d",
				l.Table, gone, before[i], l.Max))
		}
	}
	if problems != nil {
		return fmt.Errorf("nothing was deleted, because it would"+
			" have been too much: %s", strings.Join(problems, "; "))
	}
	return tx.Commit(ctx)
}

func count(ctx context.Context, tx pgx.Tx,
	limits []Limit) ([]int64, error) {
	counts := make([]int64, len(limits))
	for i, l := range limits {
		table := pgx.Identifier{l.Table}.Sanitize()
		err := tx.QueryRow(ctx, "SELECT count(*) FROM "+table).
			Scan(&counts[i])
		if err != nil {
			return nil, err
		}
	}
	return counts, nil
}
