package home

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/djersoft/rewrite-without-ruin/ch12/move"
	"github.com/djersoft/rewrite-without-ruin/ch13/rollout"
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

func runFiles(t *testing.T, db *pgx.Conn, names ...string) {
	t.Helper()
	for _, name := range names {
		sql, err := os.ReadFile("../../" + name)
		if err != nil {
			t.Fatal(err)
		}
		exec(t, db, string(sql))
	}
}

type world struct {
	*Movers
	copier *move.Mover
	clerk  *pgx.Conn // the old system
	site   *pgx.Conn // the new one
}

// setup makes both databases, with all 1,000 customers in both of them.
// They all live in the old system.
func setup(t *testing.T) world {
	t.Helper()
	admin := connect(t, "")
	for _, name := range []string{"home_old", "home_new"} {
		exec(t, admin, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
		exec(t, admin, "CREATE DATABASE "+name)
	}
	copier := &move.Mover{Old: connect(t, "home_old"),
		New: connect(t, "home_new")}
	runFiles(t, copier.Old, "ch07/sql/old.sql", "ch12/sql/changes.sql",
		"ch13/sql/old.sql")
	runFiles(t, copier.New, "ch12/sql/new.sql", "ch13/sql/new.sql")
	m, err := New(ctx, copier)
	if err != nil {
		t.Fatal(err)
	}
	if err := copier.Run(ctx, 500, 0); err != nil {
		t.Fatal(err)
	}
	return world{m, copier, connect(t, "home_old"),
		connect(t, "home_new")}
}

const (
	payOld = "UPDATE account SET balance = balance - 5" +
		" WHERE acct_no = $1"
	payNew = "UPDATE customer SET balance_cents = balance_cents - 500" +
		" WHERE account = $1"
)

// refused reports whether the database wouldn't let us change it.
func refused(t *testing.T, db *pgx.Conn, sql, acct string) bool {
	t.Helper()
	_, err := db.Exec(ctx, sql, acct)
	if err != nil && !strings.Contains(err.Error(), "is in the ") {
		t.Fatal(err)
	}
	return err != nil
}

// total adds up every customer's balance, wherever they live.
func total(t *testing.T, w world) int64 {
	t.Helper()
	var a, b int64
	err := w.clerk.QueryRow(ctx, "SELECT coalesce(sum(balance) * 100,"+
		" 0)::bigint FROM account WHERE acct_no NOT IN"+
		" (SELECT acct_no FROM moved)").Scan(&a)
	if err != nil {
		t.Fatal(err)
	}
	err = w.site.QueryRow(ctx, "SELECT coalesce(sum(balance_cents), 0)"+
		"::bigint FROM customer WHERE here").Scan(&b)
	if err != nil {
		t.Fatal(err)
	}
	return a + b
}

func plan(percent float64) func(string) bool {
	return (&rollout.Plan{Name: "customers", Percent: percent}).New
}

func TestThereAndBack(t *testing.T) {
	w := setup(t)
	const acct = "0040001"
	if refused(t, w.clerk, payOld, acct) ||
		!refused(t, w.site, payNew, acct) {
		t.Fatal("it should be in the old system")
	}
	for i := 0; i < 2; i++ { // the second time does nothing
		if err := w.ToNew(ctx, acct); err != nil {
			t.Fatal(err)
		}
	}
	if !refused(t, w.clerk, payOld, acct) ||
		refused(t, w.site, payNew, acct) {
		t.Fatal("it should be in the new system")
	}
	exec(t, w.site, "UPDATE customer SET email = 'new@example.com',"+
		" closed_on = '2026-12-01' WHERE account = $1", acct)

	// The list still has the clerk's payment from before the move.
	if err := w.copier.CatchUp(ctx); err != nil {
		t.Fatal(err)
	}
	var email string
	err := w.site.QueryRow(ctx, "SELECT email FROM customer"+
		" WHERE account = $1", acct).Scan(&email)
	if err != nil || email != "new@example.com" {
		t.Errorf("overwritten by old news: %q, %v", email, err)
	}

	for i := 0; i < 2; i++ {
		if err := w.ToOld(ctx, acct); err != nil {
			t.Fatal(err)
		}
	}
	var got string
	err = w.clerk.QueryRow(ctx, "SELECT concat_ws('|', balance,"+
		" rtrim(email), closed_on) FROM account WHERE acct_no = $1",
		acct).Scan(&got)
	if err != nil || got != "9.19|new@example.com|20261201" {
		t.Errorf("back in the old system: %s, %v", got, err)
	}
	if refused(t, w.clerk, payOld, acct) ||
		!refused(t, w.site, payNew, acct) {
		t.Error("it should be in the old system again")
	}
}

// Customers keep paying while they're moved to 1%, 10% and 50%, and
// back to nothing. No payment may be lost, or counted twice.
func TestPayingWhileMoving(t *testing.T) {
	w := setup(t)
	before := total(t, w)
	stop, paid := make(chan bool), make(chan int)
	go func() {
		r, n := rand.New(rand.NewSource(13)), 0
		for {
			select {
			case <-stop:
				paid <- n
				return
			default:
			}
			acct := fmt.Sprintf("%07d", 40001+r.Intn(1000))
			for refused(t, w.clerk, payOld, acct) &&
				refused(t, w.site, payNew, acct) {
			}
			n++
		}
	}()
	var steps []string
	for _, percent := range []float64{1, 10, 50, 0} {
		there, back, err := w.Follow(ctx, plan(percent))
		if err != nil {
			t.Fatal(err)
		}
		steps = append(steps, fmt.Sprint(there, " ", back))
	}
	close(stop)
	n := <-paid
	if n < 100 || !slices.Equal(steps,
		[]string{"5 0", "111 0", "377 0", "0 493"}) {
		t.Errorf("%d payments, %q", n, steps)
	}
	if after := total(t, w); after != before-int64(n)*500 {
		t.Errorf("%d before, %d after %d payments", before, after, n)
	}
}

// It stops between two steps. Nobody can change the customer until
// somebody runs it again, and that's better than both.
func TestStopHalfway(t *testing.T) {
	w := setup(t)
	exec(t, w.old, "INSERT INTO moved VALUES ('0040001')")
	if !refused(t, w.clerk, payOld, "0040001") ||
		!refused(t, w.site, payNew, "0040001") {
		t.Error("somebody can change it")
	}
	if err := w.ToNew(ctx, "0040001"); err != nil {
		t.Fatal(err)
	}
	if refused(t, w.site, payNew, "0040001") {
		t.Error("it didn't arrive")
	}
}

// A payment is under way when the move begins.
func TestWaitsForThePayment(t *testing.T) {
	w := setup(t)
	tx, err := w.clerk.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, payOld, "0040001"); err != nil {
		t.Fatal(err)
	}
	done := make(chan error)
	go func() { done <- w.ToNew(ctx, "0040001") }()
	watch := connect(t, "home_old")
	for waiting := false; !waiting; {
		err := watch.QueryRow(ctx, "SELECT EXISTS (SELECT FROM"+
			" pg_stat_activity WHERE datname = 'home_old'"+
			" AND wait_event_type = 'Lock')").Scan(&waiting)
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	var cents int64
	err = w.site.QueryRow(ctx, "SELECT balance_cents FROM customer"+
		" WHERE account = '0040001'").Scan(&cents)
	if err != nil || cents != 1919-500 {
		t.Errorf("balance %d, %v", cents, err)
	}
}

// The nightly job changes everybody in one statement.
func TestNightlyJob(t *testing.T) {
	w := setup(t)
	if _, _, err := w.Follow(ctx, plan(1)); err != nil {
		t.Fatal(err)
	}
	const job = "UPDATE account SET balance = balance + 1" +
		" WHERE status = 'A'"
	_, err := w.clerk.Exec(ctx, job)
	if err == nil || !strings.Contains(err.Error(),
		"is in the new system") {
		t.Errorf("the job ran: %v", err)
	}
	tag, err := w.clerk.Exec(ctx, job+
		" AND acct_no NOT IN (SELECT acct_no FROM moved)")
	if err != nil {
		t.Fatal(err)
	}
	if tag.RowsAffected() != 955 { // 960, without the five
		t.Errorf("%d customers", tag.RowsAffected())
	}
}

// Something that the old system has no room for is refused right away,
// and not on the day that we have to go back.
func TestHasToFit(t *testing.T) {
	w := setup(t)
	if err := w.ToNew(ctx, "0040001"); err != nil {
		t.Fatal(err)
	}
	_, err := w.site.Exec(ctx, "UPDATE customer SET name = $1"+
		" WHERE account = '0040001'", strings.Repeat("N", 31))
	if err == nil || !strings.Contains(err.Error(), "fits_the_old") {
		t.Errorf("got %v", err)
	}
}
