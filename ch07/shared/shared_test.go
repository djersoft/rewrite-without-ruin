package shared

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ctx = context.Background()

// These tests need a PostgreSQL server that they may do anything with.
// run-tests.sh starts one. Without DATABASE_URL they're skipped.
func config(t *testing.T) *pgx.ConnConfig {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL isn't set")
	}
	c, err := pgx.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func connect(t *testing.T, c *pgx.ConnConfig) *pgx.Conn {
	t.Helper()
	conn, err := pgx.ConnectConfig(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close(ctx) })
	return conn
}

func runFile(t *testing.T, conn *pgx.Conn, name string) {
	t.Helper()
	sql, err := os.ReadFile("../sql/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, string(sql)); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// setup makes a fresh copy of the old database. It returns functions
// that connect to it as the old system and as the new website.
func setup(t *testing.T) (old, portal func() *pgx.Conn) {
	t.Helper()
	c := config(t)
	admin := connect(t, c)
	for _, sql := range []string{
		"DROP DATABASE IF EXISTS tallow WITH (FORCE)",
		"DROP ROLE IF EXISTS portal",
		"CREATE DATABASE tallow",
	} {
		if _, err := admin.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	runFile(t, admin, "role.sql")
	c.Database = "tallow"
	p := c.Copy()
	p.User, p.Password = "portal", "throwaway-test-only"
	first := connect(t, c)
	runFile(t, first, "old.sql")
	runFile(t, first, "portal.sql")
	return func() *pgx.Conn { return connect(t, c) },
		func() *pgx.Conn { return connect(t, p) }
}

func get(t *testing.T, db DB, number string) Account {
	t.Helper()
	a, err := Get(ctx, db, number)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func exec(t *testing.T, db DB, sql string, args ...any) {
	t.Helper()
	if _, err := db.Exec(ctx, sql, args...); err != nil {
		t.Fatal(err)
	}
}

func value(t *testing.T, db DB, sql string) string {
	t.Helper()
	var s string
	if err := db.QueryRow(ctx, sql).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func code(err error) string {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return pg.Code
	}
	return fmt.Sprint(err)
}

func TestTheViewHidesTheOldHabits(t *testing.T) {
	_, portal := setup(t)
	conn := portal()
	a := get(t, conn, "0040003")
	if a.Name != "CUSTOMER 3" || a.Email != nil || a.Closed ||
		a.ClosedOn != nil || a.Balance != 17757 {
		t.Errorf("%+v", a)
	}
	a = get(t, conn, "0040101")
	if *a.Email != "c101@example.com" || !a.Closed ||
		a.ClosedOn.Format(time.DateOnly) != "2015-06-30" {
		t.Errorf("%+v", a)
	}
}

func TestWhatThePortalMayDo(t *testing.T) {
	_, portal := setup(t)
	conn := portal()
	const denied, tooSlow = "42501", "57014"
	for _, tt := range []struct{ sql, want string }{
		{"SELECT * FROM portal.account", "<nil>"},
		{"SELECT * FROM public.account", denied},
		{"SELECT * FROM public.bill", denied},
		{"SELECT * FROM public.event_log", denied},
		{"UPDATE public.account SET balance = 0", denied},
		{"DELETE FROM public.account", denied},
		{"SELECT pg_sleep(3)", tooSlow},
	} {
		if _, err := conn.Exec(ctx, tt.sql); code(err) != tt.want {
			t.Errorf("%s: %v", tt.sql, err)
		}
	}
}

// The old trigger runs with our permissions, not its owner's.
func TestTheHiddenTrigger(t *testing.T) {
	old, portal := setup(t)
	exec(t, old(), "REVOKE INSERT (event_no, acct_no, what)"+
		" ON event_log FROM portal")
	conn := portal()
	a := get(t, conn, "0040001")
	err := ChangeEmail(ctx, conn, a, "x@y.example")
	if err == nil || err.Error() != "ERROR: permission denied for"+
		" table event_log (SQLSTATE 42501)" {
		t.Errorf("got %v", err)
	}
}

func TestConnectionLimit(t *testing.T) {
	_, portal := setup(t)
	for i := 0; i < 5; i++ {
		portal()
	}
	c := config(t)
	c.Database = "tallow"
	c.User, c.Password = "portal", "throwaway-test-only"
	_, err := pgx.ConnectConfig(ctx, c)
	if code(err) != "53300" {
		t.Errorf("the sixth connection: %v", err)
	}
}

// oldSave is what the old screen does when a clerk presses Save. It
// writes back every field, whether or not the clerk touched it.
func oldSave(t *testing.T, db DB, number, name, email string) {
	t.Helper()
	exec(t, db, `UPDATE account SET cust_name = $1, email = $2,
		changed_by = 'CLERK07' WHERE acct_no = $3`, name, email, number)
}

func TestWeDoNotOverwriteAClerk(t *testing.T) {
	old, portal := setup(t)
	clerk, web := old(), portal()
	a := get(t, web, "0040001")
	oldSave(t, clerk, a.Number, "CUSTOMER ONE", *a.Email)
	err := ChangeEmail(ctx, web, a, "new@example.com")
	if !errors.Is(err, ErrChanged) {
		t.Errorf("got %v", err)
	}
	a = get(t, web, a.Number)
	if err := ChangeEmail(ctx, web, a, "new@example.com"); err != nil {
		t.Error(err)
	}
}

const row = `SELECT concat_ws(' | ', rtrim(cust_name), rtrim(email),
	rtrim(changed_by)) FROM account WHERE acct_no = '0040001'`

func TestAClerkOverwritesUs(t *testing.T) {
	old, portal := setup(t)
	clerk, web := old(), portal()
	try := func() string {
		// The clerk opens the screen, and sees the old address.
		a := get(t, web, "0040001")
		// The customer changes it on the website.
		err := ChangeEmail(ctx, web, a, "new@example.com")
		if err != nil {
			t.Fatal(err)
		}
		got := value(t, clerk, row)
		if !strings.HasSuffix(got, "| new@example.com | PORTAL") {
			t.Errorf("after our change: %s", got)
		}
		// The clerk corrects the name, and saves the whole screen.
		oldSave(t, clerk, a.Number, "CUSTOMER ONE", *a.Email)
		return value(t, clerk, row)
	}
	if got, want := try(),
		"CUSTOMER ONE | c1@example.com | CLERK07"; got != want {
		t.Errorf("got %s", got)
	}
	runFile(t, clerk, "email_owner.sql")
	if got, want := try(),
		"CUSTOMER ONE | new@example.com | CLERK07"; got != want {
		t.Errorf("got %s", got)
	}
	got := value(t, clerk, `SELECT string_agg(rtrim(what), '; '
		ORDER BY event_no) FROM event_log WHERE event_no >
		(SELECT max(event_no) - 3 FROM event_log)`)
	if want := "CHANGED BY PORTAL; KEPT EMAIL, NOT c1@example.com;" +
		" CHANGED BY CLERK07"; got != want {
		t.Errorf("got %s", got)
	}
}

func deleteOld(where string) func(pgx.Tx) error {
	return func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "DELETE FROM account WHERE "+where)
		return err
	}
}

func counts(t *testing.T, db DB) string {
	return value(t, db, `SELECT concat_ws(' ',
		(SELECT count(*) FROM account), (SELECT count(*) FROM meter),
		(SELECT count(*) FROM bill))`)
}

func TestGuard(t *testing.T) {
	old, _ := setup(t)
	conn := old()
	limits := []Limit{{"account", 50}, {"meter", 60}, {"bill", 300}}

	// It looks right. But for an open account, closed_on is 00000000,
	// and that's less than 20200101 too.
	err := Guard(ctx, conn, limits, deleteOld("closed_on < '20200101'"))
	want := "nothing was deleted, because it would have been too" +
		" much: account: 985 of 1000 rows, limit 50; meter: 985 of" +
		" 1000 rows, limit 60; bill: 2955 of 3000 rows, limit 300"
	if err == nil || err.Error() != want {
		t.Errorf("got %v", err)
	}
	if got := counts(t, conn); got != "1000 1000 3000" {
		t.Errorf("left: %s", got)
	}

	err = Guard(ctx, conn, limits,
		deleteOld("status = 'C' AND closed_on < '20200101'"))
	if err != nil {
		t.Error(err)
	}
	if got := counts(t, conn); got != "975 975 2925" {
		t.Errorf("left: %s", got)
	}
}

func TestHeadroom(t *testing.T) {
	old, _ := setup(t)
	columns, err := Headroom(ctx, old(), "public")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range columns {
		got = append(got, fmt.Sprintf("%s.%s %d %.1f%%",
			c.Table, c.Name, c.Max, c.PercentUsed()))
	}
	want := "bill.bill_no 3000 0.0%, event_log.event_no" +
		" 2100000001 97.8%"
	if s := strings.Join(got, ", "); s != want {
		t.Errorf("got %s", s)
	}
}

// When the event log is full, nobody can change an account.
func TestOutOfNumbers(t *testing.T) {
	old, portal := setup(t)
	conn, web := old(), portal()
	exec(t, conn, "SELECT setval('event_log_event_no_seq', 2147483647)")
	a := get(t, web, "0040001")
	err := ChangeEmail(ctx, web, a, "x@example.com")
	want := `ERROR: nextval: reached maximum value of sequence` +
		` "event_log_event_no_seq" (2147483647) (SQLSTATE 2200H)`
	if err == nil || err.Error() != want {
		t.Errorf("got %v", err)
	}
	get(t, web, "0040001") // reading still works
}

const addColumn = "ALTER TABLE account ADD COLUMN paperless boolean"

// While a report is reading the table, ALTER TABLE has to wait, and
// everybody who comes after it has to wait behind it.
func TestAlterTableMakesAQueue(t *testing.T) {
	old, portal := setup(t)
	report, dba, web := old(), old(), portal()
	tx, err := report.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	value(t, tx, "SELECT count(*)::text FROM account")
	get(t, web, "0040001") // no trouble so far

	done := make(chan error, 1)
	go func() {
		_, err := dba.Exec(ctx, addColumn)
		done <- err
	}()
	waitForLock(t, report)
	if _, err := Get(ctx, web, "0040001"); code(err) != "55P03" {
		t.Errorf("the website: %v", err)
	}
	tx.Rollback(ctx)
	if err := <-done; err != nil {
		t.Error(err)
	}
	get(t, web, "0040001") // and everything moves again
}

func waitForLock(t *testing.T, db DB) {
	t.Helper()
	for i := 0; i < 100; i++ {
		if value(t, db, `SELECT count(*)::text FROM pg_locks
			WHERE NOT granted`) != "0" {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("nobody is waiting")
}

func TestChangeTableStepsAside(t *testing.T) {
	old, portal := setup(t)
	report, dba, web := old(), old(), portal()
	tx, err := report.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	value(t, tx, "SELECT count(*)::text FROM account")

	wait := 50 * time.Millisecond
	err = ChangeTable(ctx, dba, addColumn, wait, 2)
	if !isLockTimeout(err) {
		t.Errorf("got %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- ChangeTable(ctx, dba, addColumn, wait, 50) }()
	for i := 0; i < 20; i++ { // the website never has to wait long
		start := time.Now()
		get(t, web, "0040001")
		if d := time.Since(start); d > 400*time.Millisecond {
			t.Errorf("the website waited %v", d)
		}
		time.Sleep(20 * time.Millisecond)
	}
	tx.Rollback(ctx)
	if err := <-done; err != nil {
		t.Error(err)
	}
}
