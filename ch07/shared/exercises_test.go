package shared

import (
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
)

// The answers in Appendix D that need a database.

func TestExerciseFunction(t *testing.T) {
	old, portal := setup(t)
	admin, web := old(), portal()
	runFile(t, admin, "change_email.sql")
	a := get(t, web, "0040001")
	change := func(addr string) (ok bool) {
		t.Helper()
		err := web.QueryRow(ctx, "SELECT portal.change_email($1, $2, $3)",
			a.Number, a.Version, addr).Scan(&ok)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !change("new@example.com") || change("again@example.com") {
		t.Error("it should work once, and not with an old version")
	}
	if a = get(t, web, "0040001"); *a.Email != "new@example.com" {
		t.Error(*a.Email)
	}
	err := ChangeEmail(ctx, web, a, "x@example.com")
	if code(err) != "42501" {
		t.Error("the website shouldn't be able to update it:", err)
	}
	// The trap: the function runs as its owner, so the trigger thinks
	// that it's the old system.
	runFile(t, admin, "email_owner.sql")
	a = get(t, web, "0040001")
	if !change("lost@example.com") {
		t.Error("it says that it worked")
	}
	if a = get(t, web, "0040001"); *a.Email != "new@example.com" {
		t.Error("we expected it to be kept:", *a.Email)
	}
	exec(t, admin, `DROP TRIGGER email_owner ON account`)
	exec(t, admin, `CREATE TRIGGER email_owner BEFORE UPDATE ON account
		FOR EACH ROW
		WHEN (NEW.email <> OLD.email AND session_user <> 'portal')
		EXECUTE FUNCTION keep_email()`)
	a = get(t, web, "0040001")
	if !change("kept@example.com") {
		t.Error("it didn't work")
	}
	if a = get(t, web, "0040001"); *a.Email != "kept@example.com" {
		t.Error(*a.Email)
	}
}

func TestExerciseRefuse(t *testing.T) {
	old, _ := setup(t)
	db := old()
	runFile(t, db, "email_owner.sql")
	runFile(t, db, "refuse_email.sql")
	_, err := db.Exec(ctx, `UPDATE account SET cust_name = 'NEW NAME',
		email = 'old@example.com' WHERE acct_no = '0040001'`)
	if code(err) != "P0001" {
		t.Error(err)
	}
	if name := value(t, db, `SELECT rtrim(cust_name) FROM account
		WHERE acct_no = '0040001'`); name != "CUSTOMER 1" {
		t.Error("the name was saved after all:", name)
	}
}

func sqlFile(t *testing.T, name string) string {
	t.Helper()
	sql, err := os.ReadFile("../sql/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(sql)
}

func TestExerciseRoom(t *testing.T) {
	old, _ := setup(t)
	db := old()
	rows, err := db.Query(ctx, sqlFile(t, "numeric_room.sql"))
	if err != nil {
		t.Fatal(err)
	}
	type room struct {
		Name   string
		TooBig int64
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[room])
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(list); got !=
		"[{account.balance 10000000} {bill.amount 10000000}]" {
		t.Error(got)
	}
	_, err = db.Exec(ctx, "UPDATE account SET balance = 10000000")
	if code(err) != "22003" {
		t.Error(err)
	}
}

func TestExerciseColumns(t *testing.T) {
	old, _ := setup(t)
	db := old()
	sql := sqlFile(t, "columns.sql")
	const want = "acct_no character(7), cust_name character(30), " +
		"email character(40), balance numeric(9,2), " +
		"status character(1), closed_on character(8), " +
		"changed_by character(8)"
	if got := value(t, db, sql); got != want {
		t.Error(got)
	}
	exec(t, db, "ALTER TABLE account ALTER email TYPE char(60)")
	if value(t, db, sql) == want {
		t.Error("it didn't notice")
	}
}

// Chapter 12, exercise 1: with the new trigger on the table, the
// website needs permission for the list as well.
func TestExerciseGrant(t *testing.T) {
	old, portal := setup(t)
	admin, web := old(), portal()
	runFile(t, admin, "../../ch12/sql/changes.sql")
	a := get(t, web, "0040001")
	err := ChangeEmail(ctx, web, a, "new@example.com")
	if code(err) != "42501" {
		t.Error("it should have been refused:", err)
	}
	exec(t, admin, "GRANT INSERT ON account_change TO portal")
	exec(t, admin, "GRANT USAGE ON SEQUENCE "+
		"account_change_change_no_seq TO portal")
	if err := ChangeEmail(ctx, web, a, "new@example.com"); err != nil {
		t.Error(err)
	}
}
