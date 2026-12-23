package dates

import (
	"fmt"
	"time"
)

// Calendar knows when the office is open.
type Calendar struct {
	Holidays map[Day]bool
	Through  int // the last year that the list is good for
}

// Open reports whether the office is open. It won't guess about a year
// that isn't in the list.
func (c Calendar) Open(d Day) (bool, error) {
	if d.Year() > c.Through {
		return false, fmt.Errorf("there are no holidays for %d yet",
			d.Year())
	}
	w := d.Weekday()
	return w != time.Saturday && w != time.Sunday && !c.Holidays[d], nil
}

// Due returns the day on which a bill has to be paid: 21 days later, or
// the first day after that when the office is open.
func (c Calendar) Due(billed Day) (Day, error) {
	for d := billed + 21; ; d++ {
		open, err := c.Open(d)
		if open || err != nil {
			return d, err
		}
	}
}

// OldDaysLate counts the days between two dates the way that DUEDATE
// does. It goes wrong around New Year. The real answer is paid - due.
func OldDaysLate(due, paid Day) int {
	late := paid.dayOfYear() - due.dayOfYear()
	if paid.Year() > due.Year() {
		late += 365
	}
	return late
}

func (d Day) dayOfYear() int { return d.utc().YearDay() }
