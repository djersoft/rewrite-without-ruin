// Package dates reads and counts the dates of an old system.
package dates

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Day is a date, as a number of days. Day 1 is January 1, 1601, the
// same as COBOL's INTEGER-OF-DATE. It has no time, and no time zone.
type Day int

var dayZero = time.Date(1600, 12, 31, 0, 0, 0, 0, time.UTC)

// Of says no to dates that don't exist. time.Date would turn February
// 30 into March 2.
func Of(year, month, day int) (Day, error) {
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if t.Year() != year || int(t.Month()) != month || t.Day() != day {
		return 0, fmt.Errorf("%04d-%02d-%02d doesn't exist",
			year, month, day)
	}
	return Day((t.Unix() - dayZero.Unix()) / (24 * 60 * 60)), nil
}

// OfTime needs to know where you are, because it isn't the same day
// everywhere.
func OfTime(t time.Time, where *time.Location) Day {
	y, m, d := t.In(where).Date()
	day, _ := Of(y, int(m), d)
	return day
}

func (d Day) utc() time.Time { return dayZero.AddDate(0, 0, int(d)) }

func (d Day) Year() int             { return d.utc().Year() }
func (d Day) Weekday() time.Weekday { return time.Weekday(d % 7) }
func (d Day) String() string {
	return d.utc().Format("2006-01-02")
}

// Two things that aren't dates, but are often found in date fields.
var (
	ErrNone  = errors.New("no date")     // zeros or spaces
	ErrNever = errors.New("no end date") // nines
)

// Century turns the last two digits of a year into all four.
type Century func(yy int) int

// Pivot is the usual rule: with 50, 49 is 2049, and 50 is 1950.
func Pivot(first int) Century {
	return func(yy int) int {
		if yy < first {
			return 2000 + yy
		}
		return 1900 + yy
	}
}

// NotAfter is a rule for dates in the past, such as a date of birth:
// the last year with those two digits that isn't after this one.
func NotAfter(year int) Century {
	return func(yy int) int {
		y := year - year%100 + yy
		if y > year {
			y -= 100
		}
		return y
	}
}

// ReadYYMMDD reads a date such as 261223.
func ReadYYMMDD(s string, c Century) (Day, error) {
	n, err := digits(s, 6)
	if err != nil {
		return 0, err
	}
	return Of(c(n/10000), n/100%100, n%100)
}

// ReadYYDDD reads a date such as 26357, the 357th day of 2026. Many
// people call this a Julian date.
func ReadYYDDD(s string, c Century) (Day, error) {
	n, err := digits(s, 5)
	if err != nil {
		return 0, err
	}
	first, _ := Of(c(n/1000), 1, 1)
	d := first + Day(n%1000-1)
	if n%1000 == 0 || d.Year() != first.Year() {
		return 0, fmt.Errorf("%s doesn't exist", s)
	}
	return d, nil
}

func digits(s string, size int) (int, error) {
	if len(s) != size {
		return 0, fmt.Errorf("%q should have %d digits", s, size)
	}
	same := true // is it the same character all the way?
	for i := range s {
		same = same && s[i] == s[0]
	}
	switch {
	case same && (s[0] == '0' || s[0] == ' '):
		return 0, ErrNone
	case same && s[0] == '9':
		return 0, ErrNever
	}
	n, err := strconv.ParseUint(s, 10, 32)
	return int(n), err
}
