package shared

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Column is a whole-number column, and how full it is.
type Column struct {
	Table, Name string
	Max         int64 // the biggest value in it
	Limit       int64 // the biggest value that fits
}

func (c Column) PercentUsed() float64 {
	return 100 * float64(c.Max) / float64(c.Limit)
}

// Headroom looks at every smallint and integer column in a schema. It
// reads whole tables, so run it on a copy, or when things are quiet.
func Headroom(ctx context.Context, db DB, schema string) ([]Column,
	error) {
	rows, err := db.Query(ctx, `
		SELECT c.table_name, c.column_name,
		       CASE c.data_type WHEN 'smallint' THEN 32767
		                        ELSE 2147483647 END::bigint
		FROM information_schema.columns c
		JOIN information_schema.tables t
		     USING (table_schema, table_name)
		WHERE c.table_schema = $1 AND t.table_type = 'BASE TABLE'
		  AND c.data_type IN ('smallint', 'integer')
		ORDER BY 1, 2`, schema)
	if err != nil {
		return nil, err
	}
	columns, err := pgx.CollectRows(rows,
		func(row pgx.CollectableRow) (Column, error) {
			var c Column
			err := row.Scan(&c.Table, &c.Name, &c.Limit)
			return c, err
		})
	if err != nil {
		return nil, err
	}
	for i, c := range columns {
		err := db.QueryRow(ctx, fmt.Sprintf(
			"SELECT coalesce(max(%s), 0)::bigint FROM %s",
			pgx.Identifier{c.Name}.Sanitize(),
			pgx.Identifier{schema, c.Table}.Sanitize())).
			Scan(&columns[i].Max)
		if err != nil {
			return nil, err
		}
	}
	return columns, nil
}
