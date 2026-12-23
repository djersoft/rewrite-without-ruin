// Package quirks keeps an old system's mistakes on purpose, for as long
// as somebody needs them, and counts what they do.
package quirks

import (
	"fmt"
	"io"
	"sync/atomic"

	"github.com/djersoft/rewrite-without-ruin/ch16/dates"
)

// Quirk is a mistake that we've decided to keep for now.
type Quirk struct {
	Name  string
	Why   string    // who depends on it, and who decided to keep it
	Until dates.Day // the first day without it, or 0 if nobody knows

	times     atomic.Int64
	tooMuch   atomic.Int64 // cents
	tooLittle atomic.Int64
}

// Choose returns the old answer until the quirk ends, and the right one
// from then on. The day is the day of the bill, and not today: if you
// run an old month again, it has to come out the same.
//
// It gets both answers, so it knows what the quirk is doing.
func (q *Quirk) Choose(day dates.Day, old, right int64) int64 {
	if q.Until != 0 && day >= q.Until {
		return right
	}
	if old != right {
		q.times.Add(1)
		q.tooMuch.Add(max(old-right, 0))
		q.tooLittle.Add(max(right-old, 0))
	}
	return old
}

// Report says how often each quirk made a difference, and how much. It
// doesn't add up the two sides, because they're different people.
func Report(w io.Writer, list []*Quirk) {
	for _, q := range list {
		until := "no end date"
		if q.Until != 0 {
			until = "until " + q.Until.String()
		}
		fmt.Fprintf(w, "%s (%s)\n  %d times, $%.2f too much, "+
			"$%.2f too little\n", q.Name, until, q.times.Load(),
			float64(q.tooMuch.Load())/100,
			float64(q.tooLittle.Load())/100)
	}
}
