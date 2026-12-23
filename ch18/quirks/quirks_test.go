package quirks

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/djersoft/rewrite-without-ruin/ch03/billcalc"
	"github.com/djersoft/rewrite-without-ruin/ch10/fees"
	"github.com/djersoft/rewrite-without-ruin/ch16/dates"
)

func lines(t *testing.T, name string) []string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func day(t *testing.T, y, m, d int) dates.Day {
	t.Helper()
	n, err := dates.Of(y, m, d)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// reset puts the lists back to how they were, so that every test starts
// counting from zero.
func reset(t *testing.T, q *Quirk) {
	until := q.Until
	q.times.Store(0)
	q.tooMuch.Store(0)
	q.tooLittle.Store(0)
	t.Cleanup(func() { q.Until = until })
}

func TestChoose(t *testing.T) {
	q := &Quirk{Until: day(t, 2027, 3, 1)}
	before, after := day(t, 2027, 2, 28), day(t, 2027, 3, 1)
	if q.Choose(before, 100, 101) != 100 ||
		q.Choose(before, 100, 100) != 100 ||
		q.Choose(after, 100, 101) != 101 {
		t.Error("wrong answer")
	}
	if q.times.Load() != 1 || q.tooLittle.Load() != 1 ||
		q.tooMuch.Load() != 0 {
		t.Error("wrong count")
	}
}

// The night from Chapter 4, and the payments from Chapter 16.
func TestReport(t *testing.T) {
	reset(t, SeniorCent)
	reset(t, NewYear)
	bills := lines(t, "../../ch04/legacy/night-readings.txt")
	run := func(d dates.Day) (total int64) {
		for _, line := range bills {
			r, err := billcalc.ParseReading(line)
			if err != nil {
				t.Fatal(err)
			}
			total += Bill(d, r)
		}
		return total
	}
	old := run(day(t, 2026, 12, 23))
	early, less := 0, 0
	cases, results := lines(t, "../../ch16/legacy/cases.txt"),
		lines(t, "../../ch16/legacy/results.txt")
	for i, c := range cases {
		due, err1 := dates.ReadYYMMDD(results[i][2:8], dates.Pivot(50))
		paid, err2 := dates.ReadYYMMDD(c[6:], dates.Pivot(50))
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		o := fees.Overdue{Account: 1, Class: "R", Balance: 80_00}
		much, little := NewYear.tooMuch.Load(), NewYear.tooLittle.Load()
		if _, err := LateFee(due, paid, o); err != nil {
			t.Fatal(err)
		}
		if NewYear.tooMuch.Load() > much {
			early++
			if paid > due {
				t.Error("only people who paid early pay too much")
			}
		}
		if NewYear.tooLittle.Load() > little {
			less++
		}
	}
	var b bytes.Buffer
	Report(&b, []*Quirk{SeniorCent, NewYear})
	if early != 90 || less != 108 {
		t.Error(early, less)
	}
	if b.String() != "senior cent (no end date)\n"+
		"  71 times, $0.00 too much, $0.71 too little\n"+
		"late over New Year (no end date)\n"+
		"  198 times, $180.00 too much, $216.00 too little\n" {
		t.Error(b.String())
	}

	// The same night, after the change.
	SeniorCent.Until = day(t, 2027, 1, 1)
	if again := run(day(t, 2026, 12, 23)); again != old {
		t.Error("an old night came out differently")
	}
	if n := run(day(t, 2027, 1, 1)); n != old+71 {
		t.Error(n - old)
	}
}

func TestSheet(t *testing.T) {
	for n, want := range map[int]string{
		1: "1900-01-01", 59: "1900-02-28", 61: "1900-03-01",
		46379: "2026-12-23",
	} {
		if d, err := FromSheet(n); err != nil || d.String() != want {
			t.Errorf("%d: %v %v, want %s", n, d, err, want)
		}
	}
	if _, err := FromSheet(60); err == nil {
		t.Error("that day never existed")
	}
}
