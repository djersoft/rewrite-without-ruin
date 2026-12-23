package quirks

import (
	"context"

	"github.com/djersoft/rewrite-without-ruin/ch03/billcalc"
	"github.com/djersoft/rewrite-without-ruin/ch04/billing"
	"github.com/djersoft/rewrite-without-ruin/ch10/fees"
	"github.com/djersoft/rewrite-without-ruin/ch16/dates"
)

// Tallow Creek's list.
var (
	SeniorCent = &Quirk{
		Name: "senior cent",
		Why: "In the customers' favor. Billing manager: keep it " +
			"until the rates change anyway.",
	}
	NewYear = &Quirk{
		Name: "late over New Year",
		Why: "The office takes these fees off by hand in January. " +
			"Billing manager: fix it, but not before they've stopped.",
	}
)

// Bill is the amount of one bill, in cents.
func Bill(day dates.Day, r billcalc.Reading) int64 {
	rates := billing.Current()
	// FirstDraft drops the fraction once, and Amount twice.
	return SeniorCent.Choose(day, rates.Amount(r), rates.FirstDraft(r))
}

// LateFee is the fee for a bill that was due and paid on these days.
func LateFee(due, paid dates.Day, o fees.Overdue) (int64, error) {
	fee := func(days int) (int64, error) {
		o.Days = days
		f, err := fees.New{}.Quote(context.Background(), o)
		return int64(f), err
	}
	old, err := fee(dates.OldDaysLate(due, paid))
	if err != nil {
		return 0, err
	}
	right, err := fee(int(paid - due))
	return NewYear.Choose(due, old, right), err
}
