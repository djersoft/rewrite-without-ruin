package quirks

import (
	"fmt"

	"github.com/djersoft/rewrite-without-ruin/ch16/dates"
)

// FromSheet turns a spreadsheet's day number into a date. Number 1 is
// January 1, 1900, and number 60 is a day that never existed.
func FromSheet(n int) (dates.Day, error) {
	first, err := dates.Of(1900, 1, 1)
	switch {
	case err != nil:
		return 0, err
	case n < 1:
		return 0, fmt.Errorf("%d isn't a date", n)
	case n == 60:
		return 0, fmt.Errorf("60 is February 29, 1900")
	case n > 60:
		n--
	}
	return first + dates.Day(n-1), nil
}
