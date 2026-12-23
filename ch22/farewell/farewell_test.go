package farewell

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/djersoft/rewrite-without-ruin/ch06/customers"
	"github.com/djersoft/rewrite-without-ruin/ch06/mainframe"
)

var page = mainframe.CP037

func archive(t *testing.T) (string, Proof) {
	t.Helper()
	old, err := os.Open("../../ch06/legacy/custmast.dat")
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	var out bytes.Buffer
	p, err := Archive(old, page, &out)
	if err != nil {
		t.Fatal(err)
	}
	return out.String(), p
}

func TestNothingIsLost(t *testing.T) {
	text, p := archive(t)
	if err := Check(strings.NewReader(text), page, p); err != nil {
		t.Error(err)
	}
	want := `{"Account":"0040001","Last":"ANDERSON-WRIGHT",` +
		`"First":"RENÉ","Business":"","Balance":1919,` +
		`"LastPayment":3171,"Meters":2,` +
		`"QuarterUse":[6421,12842,19263,25684]}` + "\n"
	if p.Records != 2000 || !strings.HasPrefix(text, want) {
		t.Error(p.Records, text[:200])
	}
}

// An archive with a field missing looks perfectly all right.
func TestSomethingIsLost(t *testing.T) {
	text, p := archive(t)
	lines := strings.Split(strings.TrimSpace(text), "\n")

	var short bytes.Buffer
	for _, line := range lines {
		var c customers.Customer
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			t.Fatal(err)
		}
		c.QuarterUse = [4]int64{} // the list in Chapter 6 had none
		if err := json.NewEncoder(&short).Encode(c); err != nil {
			t.Fatal(err)
		}
	}
	err := Check(&short, page, p)
	if err == nil || err.Error() !=
		"the archive isn't the same as the old file" {
		t.Error(err)
	}
	err = Check(strings.NewReader(strings.Join(lines[1:], "\n")), page,
		p)
	if err == nil || err.Error() !=
		"1999 customers, and there were 2000" {
		t.Error(err)
	}
}

func TestFind(t *testing.T) {
	text, _ := archive(t)
	var want customers.Customer
	lines := strings.Split(text, "\n")
	if err := json.Unmarshal([]byte(lines[1234]), &want); err != nil {
		t.Fatal(err)
	}
	got, err := Find(strings.NewReader(text), want.Account)
	if err != nil || got != want {
		t.Error(got, err)
	}
	_, err = Find(strings.NewReader(text), "9999999")
	if !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
}

func TestStillNeeded(t *testing.T) {
	day := func(m time.Month, d int) time.Time {
		return time.Date(2027, m, d, 0, 0, 0, 0, time.UTC)
	}
	const days = 24 * time.Hour
	users := []User{
		{"front desk", "Office", day(3, 14), day(3, 13), days},
		{"bank file", "Accounting", day(3, 14), day(6, 1), 31 * days},
		{"tax report", "Accounting", day(3, 14), day(1, 5), 365 * days},
		{"server 10.0.4.17", "", time.Time{}, day(5, 31), 7 * days},
	}
	got := strings.Join(StillNeeded(users, day(6, 15)), "\n")
	want := `bank file: Accounting says it's moved, ` +
		`but it was here on Jun 1, 2027
tax report: it's not due until Jan 5, 2028
server 10.0.4.17: nobody has moved it, last seen May 31, 2027`
	if got != want {
		t.Error(got)
	}
	if StillNeeded(users[:1], day(6, 15)) != nil {
		t.Error("the front desk is done")
	}
}

func TestUnaccounted(t *testing.T) {
	missing, strange := Unaccounted(
		[]string{"WX41-0001", "WX41-0002", "WX41-0003"},
		[]string{"WX41-0001", "WX41-0003", "WX14-0002"})
	if !slices.Equal(missing, []string{"WX41-0002"}) ||
		!slices.Equal(strange, []string{"WX14-0002"}) {
		t.Error(missing, strange)
	}
}
