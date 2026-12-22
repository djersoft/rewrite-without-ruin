package move

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

var ctx = context.Background()

func connect(t *testing.T, database string) *pgx.Conn {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL isn't set")
	}
	c, err := pgx.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	if database != "" {
		c.Database = database
	}
	conn, err := pgx.ConnectConfig(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close(ctx) })
	return conn
}

func exec(t *testing.T, db *pgx.Conn, sql string, args ...any) {
	t.Helper()
	if _, err := db.Exec(ctx, sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func runFile(t *testing.T, db *pgx.Conn, name string) {
	t.Helper()
	sql, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	exec(t, db, string(sql))
}

// setup makes the old database from Chapter 7 with its 1,000 customers,
// and an empty new one. The clerk is a second connection to the old one.
func setup(t *testing.T) (m *Mover, clerk *pgx.Conn) {
	t.Helper()
	admin := connect(t, "")
	for _, name := range []string{"move_old", "move_new"} {
		exec(t, admin, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
		exec(t, admin, "CREATE DATABASE "+name)
	}
	m = &Mover{Old: connect(t, "move_old"), New: connect(t, "move_new")}
	runFile(t, m.Old, "../../ch07/sql/old.sql")
	runFile(t, m.New, "../sql/new.sql")
	return m, connect(t, "move_old")
}

func watch(t *testing.T, m *Mover) {
	t.Helper()
	runFile(t, m.Old, "../sql/changes.sql")
}

func checkAll(t *testing.T, m *Mover) Result {
	t.Helper()
	r, err := m.CheckAll(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// work is what the clerks and the nightly job do in the meantime: a
// payment, a new email address, a new customer or a removed one.
func work(t *testing.T, db *pgx.Conn, r *rand.Rand, times int) {
	t.Helper()
	for i := 0; i < times; i++ {
		acct := fmt.Sprintf("%07d", 40001+r.Intn(1000))
		switch n := r.Intn(20); {
		case n < 14:
			exec(t, db, "UPDATE account SET balance = balance - 5"+
				" WHERE acct_no = $1", acct)
		case n < 18:
			exec(t, db, "UPDATE account SET email = $2"+
				" WHERE acct_no = $1", acct,
				fmt.Sprintf("n%d@example.com", r.Intn(1e6)))
		case n < 19:
			exec(t, db, "INSERT INTO account (acct_no, cust_name)"+
				" VALUES ($1, 'NEW') ON CONFLICT DO NOTHING",
				fmt.Sprintf("%07d", 41001+r.Intn(1000)))
		default:
			exec(t, db, "DELETE FROM account WHERE acct_no = $1", acct)
		}
	}
}

// backfillAlone copies everything, with people working in between.
func backfillAlone(t *testing.T, m *Mover, clerk *pgx.Conn) {
	t.Helper()
	jobs := 0
	r := rand.New(rand.NewSource(12))
	for {
		finished, err := m.Backfill(ctx, 100)
		if err != nil {
			t.Fatal(err)
		}
		if finished {
			if jobs != 550 {
				t.Errorf("%d pieces of work", jobs)
			}
			return
		}
		work(t, clerk, r, 50)
		jobs += 50
	}
}

// Three ways to do it, with the same 550 pieces of work going on.
func TestOrder(t *testing.T) {
	t.Run("only a backfill", func(t *testing.T) {
		m, clerk := setup(t)
		backfillAlone(t, m, clerk)
		if got := len(checkAll(t, m).Different); got != 261 {
			t.Errorf("%d different", got)
		}
	})
	t.Run("changes from after the backfill", func(t *testing.T) {
		m, clerk := setup(t)
		backfillAlone(t, m, clerk)
		watch(t, m)
		work(t, clerk, rand.New(rand.NewSource(13)), 100)
		if err := m.CatchUp(ctx); err != nil {
			t.Fatal(err)
		}
		if got := len(checkAll(t, m).Different); got != 236 {
			t.Errorf("%d different", got)
		}
	})
	t.Run("changes from before the backfill", func(t *testing.T) {
		m, clerk := setup(t)
		watch(t, m)
		backfillAlone(t, m, clerk)
		if err := m.CatchUp(ctx); err != nil {
			t.Fatal(err)
		}
		if r := checkAll(t, m); len(r.Different) != 0 {
			t.Error(r.Different)
		}
	})
}

// The clerks really do work at the same time here.
func TestRunWhilePeopleWork(t *testing.T) {
	m, clerk := setup(t)
	watch(t, m)
	done := make(chan error)
	go func() { done <- m.Run(ctx, 50, 5*time.Millisecond) }()
	work(t, clerk, rand.New(rand.NewSource(14)), 500)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := m.CatchUp(ctx); err != nil {
		t.Fatal(err)
	}
	r := checkAll(t, m)
	if len(r.Different) != 0 || r.Checked < 900 {
		t.Errorf("%+v", r)
	}
	checkTotals(t, m)
}

// checkTotals doesn't use any of the code that did the copying.
func checkTotals(t *testing.T, m *Mover) {
	t.Helper()
	var before, after int64
	err := errors.Join(
		m.Old.QueryRow(ctx, "SELECT (sum(balance) * 100)::bigint"+
			" FROM account").Scan(&before),
		m.New.QueryRow(ctx, "SELECT sum(balance_cents)::bigint"+
			" FROM customer").Scan(&after))
	if err != nil || before != after || before == 0 {
		t.Errorf("%d and %d, %v", before, after, err)
	}
}

// If it stops halfway, it carries on, and doing a part twice is
// harmless.
func TestStopAndCarryOn(t *testing.T) {
	m, _ := setup(t)
	watch(t, m)
	for i := 0; i < 4; i++ {
		if _, err := m.Backfill(ctx, 100); err != nil {
			t.Fatal(err)
		}
	}
	var last string
	var n int
	err := m.New.QueryRow(ctx, "SELECT last_done, (SELECT count(*)"+
		" FROM customer) FROM backfill").Scan(&last, &n)
	if err != nil || last != "0040400" || n != 400 {
		t.Errorf("%s, %d, %v", last, n, err)
	}
	again := &Mover{Old: connect(t, "move_old"),
		New: connect(t, "move_new")}
	if err := again.Run(ctx, 100, 0); err != nil {
		t.Fatal(err)
	}
	if err := again.Copy(ctx, []string{"0040001", "0040002"}); err !=
		nil {
		t.Fatal(err)
	}
	if r := checkAll(t, m); len(r.Different) != 0 ||
		r.Checked != 1000 {
		t.Errorf("%+v", r)
	}
}

// A slow transaction gets its number early and shows up late.
func TestLateChange(t *testing.T) {
	m, clerk := setup(t)
	watch(t, m)
	if err := m.Run(ctx, 500, 0); err != nil {
		t.Fatal(err)
	}
	slow, err := connect(t, "move_old").Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	const pay = "UPDATE account SET balance = 1 WHERE acct_no = $1"
	if _, err := slow.Exec(ctx, pay, "0040001"); err != nil {
		t.Fatal(err)
	}
	exec(t, clerk, pay, "0040002")

	// The simple way: remember the highest number that we've seen.
	numbers := func(after int64) []int64 {
		rows, err := m.Old.Query(ctx, "SELECT change_no FROM"+
			" account_change WHERE change_no > $1 ORDER BY 1", after)
		if err != nil {
			t.Fatal(err)
		}
		n, err := pgx.CollectRows(rows, pgx.RowTo[int64])
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	first := numbers(0)
	if err := slow.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	second := numbers(first[0])
	if len(first) != 1 || first[0] != 2 || len(second) != 0 {
		t.Errorf("saw %v, then %v", first, second)
	}

	// Ours: whatever is still on the list hasn't been done.
	if err := m.CatchUp(ctx); err != nil {
		t.Fatal(err)
	}
	if r := checkAll(t, m); len(r.Different) != 0 {
		t.Error(r.Different)
	}
}

// A second copier can put back something that's out of date.
func TestTwoCopiers(t *testing.T) {
	m, clerk := setup(t)
	watch(t, m)
	if err := m.Run(ctx, 500, 0); err != nil {
		t.Fatal(err)
	}
	// Another program reads the account, and is then held up.
	stale, _, err := m.readOld(ctx, []string{"0040001"})
	if err != nil {
		t.Fatal(err)
	}
	exec(t, clerk, "UPDATE account SET balance = 1"+
		" WHERE acct_no = '0040001'")
	if err := m.CatchUp(ctx); err != nil {
		t.Fatal(err)
	}
	c := stale["0040001"]
	exec(t, m.New, upsert, c.Account, c.Name, c.Email, c.Balance,
		c.ClosedOn)
	if err := m.CatchUp(ctx); err != nil {
		t.Fatal(err)
	}
	got := checkAll(t, m).Different
	if !slices.Equal(got,
		[]string{"0040001: balance is 100, but 1919 in the new one"}) {
		t.Error(got)
	}
}

// Writing to both from the application, the way people often start.
func TestDualWrite(t *testing.T) {
	m, clerk := setup(t)
	watch(t, m)
	if err := m.Run(ctx, 500, 0); err != nil {
		t.Fatal(err)
	}
	exec(t, m.Old, "DROP TRIGGER account_moved ON account")

	newIsDown := errors.New("can't connect")
	failed := 0
	for i := 1; i <= 200; i++ {
		acct := fmt.Sprintf("%07d", 40000+i)
		exec(t, clerk, "UPDATE account SET balance = balance - 5"+
			" WHERE acct_no = $1", acct)
		var err error
		if i > 100 && i <= 107 {
			err = newIsDown
		} else {
			_, err = m.New.Exec(ctx, "UPDATE customer SET"+
				" balance_cents = balance_cents - 500"+
				" WHERE account = $1", acct)
		}
		if err != nil {
			failed++ // logged, and the clerk carries on
		}
	}
	if got := len(checkAll(t, m).Different); got != 7 || failed != 7 {
		t.Errorf("%d different after dual writes", got)
	}
	// And the nightly job has never heard of the new database.
	exec(t, clerk, "UPDATE account SET balance = balance + 1"+
		" WHERE status = 'A'")
	if got := len(checkAll(t, m).Different); got != 967 {
		t.Errorf("%d different after the nightly job", got)
	}
}

// The right number of rows, with nothing in them.
func TestCountingIsNotEnough(t *testing.T) {
	m, _ := setup(t)
	exec(t, m.New, "INSERT INTO customer (account, name, balance_cents)"+
		" SELECT lpad((40000 + n)::text, 7, '0'), 'archived', 0"+
		" FROM generate_series(1, 1000) n")
	var a, b int
	err := errors.Join(
		m.Old.QueryRow(ctx, "SELECT count(*) FROM account").Scan(&a),
		m.New.QueryRow(ctx, "SELECT count(*) FROM customer").Scan(&b))
	if err != nil || a != 1000 || b != 1000 {
		t.Errorf("%d and %d rows, %v", a, b, err)
	}
	if got := len(checkAll(t, m).Different); got != 1000 {
		t.Errorf("%d different", got)
	}
}

func TestBadRows(t *testing.T) {
	m, clerk := setup(t)
	watch(t, m)
	exec(t, clerk, "UPDATE account SET closed_on = '20230229'"+
		" WHERE acct_no = '0040007'")
	exec(t, clerk, "UPDATE account SET cust_name = ''"+
		" WHERE acct_no = '0040009'")
	if err := m.Run(ctx, 100, 0); err != nil {
		t.Fatal(err)
	}
	r := checkAll(t, m)
	want := []string{
		`0040007: closed on "20230229", which isn't a date`,
		"0040009: no name",
	}
	if !slices.Equal(r.NotCopied, want) || len(r.Different) != 0 {
		t.Errorf("got %+v", r)
	}
	// Somebody corrects one of them in the old system.
	exec(t, clerk, "UPDATE account SET closed_on = '20230228'"+
		" WHERE acct_no = '0040007'")
	if err := m.CatchUp(ctx); err != nil {
		t.Fatal(err)
	}
	var left string
	err := m.New.QueryRow(ctx, "SELECT string_agg(account, ' ')"+
		" FROM not_copied").Scan(&left)
	if err != nil || left != "0040009" {
		t.Errorf("left: %s, %v", left, err)
	}
	exec(t, m.New, "INSERT INTO customer VALUES"+
		" ('9999999', 'EXTRA', NULL, 0, NULL)")
	if got := checkAll(t, m).Different; !slices.Equal(got,
		[]string{"9999999: should be gone"}) {
		t.Error(got)
	}
}
