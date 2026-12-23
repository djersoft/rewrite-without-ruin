package dates

import (
	"errors"
	"maps"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"
)

func lines(t *testing.T, name string) []string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func day(t *testing.T, yyyymmdd string) Day {
	t.Helper()
	n, err := strconv.Atoi(yyyymmdd)
	if err != nil {
		t.Fatal(err)
	}
	d, err := Of(n/10000, n/100%100, n%100)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// calendar holds the list from the COBOL program, and says that it's
// good through a year.
func calendar(t *testing.T, through int) Calendar {
	c := Calendar{map[Day]bool{}, through}
	for _, s := range strings.Fields(`
		20250101 20250526 20250704 20250901 20251127 20251225
		20260101 20260525 20260703 20260907 20261126 20261225`) {
		c.Holidays[day(t, s)] = true
	}
	return c
}

// Every bill date from 2025 to 2032, paid after five different times.
func TestMatchesCOBOL(t *testing.T) {
	in, out := lines(t, "../legacy/cases.txt"),
		lines(t, "../legacy/results.txt")
	if len(in) != len(out) || len(in) != 5*2922 {
		t.Fatal(len(in), len(out))
	}
	// 9999 makes our calendar as careless as the old program.
	c := calendar(t, 9999)
	bad, wrong := 0, map[int]int{}
	for i, s := range in {
		billed, err1 := ReadYYMMDD(s[:6], Pivot(50))
		paid, err2 := ReadYYMMDD(s[6:12], Pivot(50))
		due, err3 := c.Due(billed)
		if err := errors.Join(err1, err2, err3); err != nil {
			t.Fatal(err)
		}
		late, err := strconv.Atoi(out[i][8:])
		if err != nil {
			t.Fatal(err)
		}
		if due != day(t, out[i][:8]) || OldDaysLate(due, paid) != late {
			if bad++; bad < 6 {
				t.Errorf("%s: got %v %d, want %s", s, due,
					OldDaysLate(due, paid), out[i])
			}
		}
		wrong[late-int(paid-due)]++
	}
	// How far off the old program is, and how often. It's one day short
	// after a leap year, a year short when somebody's very late, and a
	// year too long when they've paid early.
	if !maps.Equal(wrong, map[int]int{0: 13460, -1: 952,
		-365: 56, -366: 52, 365: 66, 366: 24}) {
		t.Error(wrong)
	}
}

func TestNewYear(t *testing.T) {
	for _, c := range []struct {
		due, paid string
		old, real int
	}{
		{"20270106", "20261226", 354, -11}, // paid early
		{"20281220", "20290110", 20, 21},   // after a leap year
		{"20251220", "20270110", 21, 386},  // more than a year
		{"20261230", "20270105", 6, 6},     // this one is fine
	} {
		due, paid := day(t, c.due), day(t, c.paid)
		if old := OldDaysLate(due, paid); old != c.old ||
			int(paid-due) != c.real {
			t.Error(due, paid, old, paid-due)
		}
	}
	// Billed on December 16, that's the due date.
	d, _ := calendar(t, 9999).Due(day(t, "20261216"))
	if d.String() != "2027-01-06" {
		t.Error(d)
	}
}

func TestDayNumbers(t *testing.T) {
	// These come from COBOL.
	for s, want := range map[string]Day{
		"16010101": 1, "20261223": 155585,
	} {
		if got := day(t, s); got != want || strings.ReplaceAll(
			got.String(), "-", "") != s {
			t.Errorf("%s: %d %v", s, got, got)
		}
	}
	if w := day(t, "20261223").Weekday(); w != time.Wednesday {
		t.Error(w)
	}
	for d := day(t, "19000101"); d < day(t, "21010101"); d++ {
		if d.Weekday() != d.utc().Weekday() {
			t.Fatal(d)
		}
	}
	// The mistake with YYDDD: from December 30 to January 5.
	if n := 27005 - 26364; n != 641 {
		t.Error(n)
	}
	a, _ := ReadYYDDD("26364", Pivot(50))
	b, _ := ReadYYDDD("27005", Pivot(50))
	if b-a != 6 || a.String() != "2026-12-30" {
		t.Error(a, b)
	}
}

func TestStrangeDates(t *testing.T) {
	for s, want := range map[string]string{
		"000000": "no date", "      ": "no date",
		"999999": "no end date",
		"260229": "2026-02-29 doesn't exist",
		"261301": "2026-13-01 doesn't exist",
	} {
		_, err := ReadYYMMDD(s, Pivot(50))
		if err == nil || err.Error() != want {
			t.Errorf("%s: %v", s, err)
		}
	}
	for _, s := range []string{"26000", "26366", "2635", "+2635"} {
		if d, err := ReadYYDDD(s, Pivot(50)); err == nil {
			t.Error(s, d)
		}
	}
	if d, err := ReadYYDDD("28366", Pivot(50)); err != nil ||
		d.String() != "2028-12-31" {
		t.Error(d, err)
	}
	if _, err := ReadYYMMDD("280229", Pivot(50)); err != nil {
		t.Error(err)
	}
	// Go's own functions are more helpful than we'd like.
	if d := time.Date(2026, 2, 30, 0, 0, 0, 0, time.UTC); d.Month() !=
		time.March || d.Day() != 2 {
		t.Error(d)
	}
}

// A customer born on May 4, 1961, turned 65 in 2026.
func TestBirthday(t *testing.T) {
	goDate, err := time.Parse("060102", "610504")
	if err != nil || goDate.Year() != 2061 {
		t.Error(goDate, err)
	}
	for _, c := range []struct {
		century Century
		in      string
		want    int
	}{
		{Pivot(50), "610504", 1961},
		{Pivot(50), "490504", 2049}, // born in 1949, and 77 years old
		{NotAfter(2026), "610504", 1961},
		{NotAfter(2026), "490504", 1949},
		{NotAfter(2026), "260504", 2026},
		{NotAfter(2026), "270504", 1927},
	} {
		d, err := ReadYYMMDD(c.in, c.century)
		if err != nil || d.Year() != c.want {
			t.Errorf("%s: %v %v, want %d", c.in, d, err, c.want)
		}
	}
}

func TestNoHolidaysYet(t *testing.T) {
	c := calendar(t, 2026)
	if d, err := c.Due(day(t, "20261204")); err != nil ||
		d.String() != "2026-12-28" {
		t.Error(d, err)
	}
	_, err := c.Due(day(t, "20261211"))
	if err == nil ||
		err.Error() != "there are no holidays for 2027 yet" {
		t.Error(err)
	}
	// The old program doesn't notice, and picks New Year's Day.
	if d, _ := calendar(t, 9999).Due(day(t, "20261211")); d.String() !=
		"2027-01-01" {
		t.Error(d)
	}
}

// The same moment is two different days.
func TestToday(t *testing.T) {
	office, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	paid := time.Date(2026, 11, 30, 19, 15, 0, 0, office)
	here, utc := OfTime(paid, office), OfTime(paid, time.UTC)
	if here.String() != "2026-11-30" || utc.String() != "2026-12-01" {
		t.Error(here, utc)
	}
	// 1:40 happens twice in November, and 2:30 never in March.
	first := time.Date(2026, 11, 1, 1, 40, 0, 0, office)
	again := first.Add(time.Hour)
	if again.Format("15:04") != "01:40" {
		t.Error(again)
	}
	march := time.Date(2026, 3, 8, 2, 30, 0, 0, office)
	if march.Format("15:04") == "02:30" {
		t.Error(march)
	}
}

// A year in packed decimal, read as if it were an ordinary number. It's
// right for the first ten years.
func TestPackedYear(t *testing.T) {
	for year := 2000; year < 2012; year++ {
		yy := year % 100
		packed := byte(yy/10<<4 | yy%10)
		got := 2000 + int(packed)
		if (got == year) != (year < 2010) {
			t.Error(year, got)
		}
		if year == 2010 && got != 2016 {
			t.Error(got)
		}
	}
}
