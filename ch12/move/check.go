package move

import (
	"context"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
)

// Result is what a full comparison found.
type Result struct {
	Checked   int
	Different []string // such as "0040003: email"
	NotCopied []string // accounts, with the reason
}

// CheckAll compares every account in either database, value by value.
func (m *Mover) CheckAll(ctx context.Context, size int) (Result,
	error) {
	var r Result
	last := ""
	for {
		// The next accounts from both sides, so that an extra one in
		// the new database is found as well.
		a, err := m.list(ctx, m.Old, `
			SELECT acct_no::text FROM account
			WHERE acct_no > $1::text::bpchar
			ORDER BY acct_no LIMIT $2`, last, size)
		if err != nil {
			return r, err
		}
		b, err := m.list(ctx, m.New, `
			SELECT account FROM customer WHERE account COLLATE "C" > $1
			ORDER BY account COLLATE "C" LIMIT $2`, last, size)
		if err != nil {
			return r, err
		}
		next := merge(a, b, size)
		if len(next) == 0 {
			return r, nil
		}
		if err := m.check(ctx, next, &r); err != nil {
			return r, err
		}
		last = next[len(next)-1]
	}
}

// merge returns the first few of two sorted lists together.
func merge(a, b []string, size int) []string {
	seen := map[string]bool{}
	var all []string
	for _, s := range append(append([]string(nil), a...), b...) {
		if !seen[s] {
			seen[s] = true
			all = append(all, s)
		}
	}
	sort.Strings(all)
	return all[:min(size, len(all))]
}

func (m *Mover) check(ctx context.Context, accounts []string,
	r *Result) error {
	old, bad, err := m.readOld(ctx, accounts)
	if err != nil {
		return err
	}
	rows, err := m.New.Query(ctx, `
		SELECT account, name, coalesce(email, ''), balance_cents,
		       coalesce(to_char(closed_on, 'YYYY-MM-DD'), '')
		FROM customer WHERE account = ANY($1)`, accounts)
	if err != nil {
		return err
	}
	now := map[string]Customer{}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Customer])
	if err != nil {
		return err
	}
	for _, c := range list {
		now[c.Account] = c
	}
	for _, a := range accounts {
		r.Checked++
		if reason, ok := bad[a]; ok {
			r.NotCopied = append(r.NotCopied, a+": "+reason)
			continue
		}
		if d := differ(old[a], now[a]); d != "" {
			r.Different = append(r.Different, a+": "+d)
		}
	}
	return nil
}

// differ names the first thing that isn't the same.
func differ(old, now Customer) string {
	switch {
	case old == now:
		return ""
	case now == Customer{}:
		return "missing"
	case old == Customer{}:
		return "should be gone"
	case old.Name != now.Name:
		return "name"
	case old.Email != now.Email:
		return "email"
	case old.Balance != now.Balance:
		return fmt.Sprintf("balance is %d, but %d in the new one", old.Balance,
			now.Balance)
	}
	return "closing date"
}
