// Package billing is the first version of Tallow Creek's new bill
// calculation.
package billing

import (
	"fmt"
	"strings"

	"github.com/djersoft/rewrite-without-ruin/ch03/billcalc"
)

// Rates holds the numbers that were buried in the old program. Money
// is in cents, and the Per100 rates are cents for each 100 gallons.
type Rates struct {
	Base             int64
	TierLimit        int64 // gallons at the lower rate
	LowPer100        int64
	HighPer100       int64
	CommercialBase   int64
	CommercialPer100 int64
	SeniorPercent    int64
	EstimateCap      int64
	Flat             map[int64]int64 // account number to cents
}

// Current returns the rates in force today.
func Current() Rates {
	return Rates{
		Base: 1200, TierLimit: 5000, LowPer100: 42, HighPer100: 65,
		CommercialBase: 2500, CommercialPer100: 37,
		SeniorPercent: 85, EstimateCap: 25000,
		Flat: map[int64]int64{41877: 12000},
	}
}

// Usage works out the gallons used. A meter has six digits, so a lower
// reading means that it has gone round.
func Usage(r billcalc.Reading) int64 {
	if r.Current < r.Previous {
		return r.Current - r.Previous + 1_000_000
	}
	return r.Current - r.Previous
}

// Amount works out one bill, in cents.
func (rt Rates) Amount(r billcalc.Reading) int64 {
	usage := Usage(r)
	var amount int64
	switch r.Rate {
	case 'R':
		amount = rt.residential(usage)
	case 'S':
		// The fraction of a cent is dropped twice, once here and once
		// inside residential. The old system does the same.
		amount = rt.residential(usage) * rt.SeniorPercent / 100
	case 'C':
		amount = rt.CommercialBase + usage*rt.CommercialPer100/100
	}
	return rt.special(r, amount)
}

func (rt Rates) residential(usage int64) int64 {
	low := min(usage, rt.TierLimit)
	high := usage - low
	return rt.Base + (low*rt.LowPer100+high*rt.HighPer100)/100
}

func (rt Rates) special(r billcalc.Reading, amount int64) int64 {
	if flat, ok := rt.Flat[r.Account]; ok {
		amount = flat
	}
	if r.Source == 'E' {
		amount = min(amount, rt.EstimateCap)
	}
	return amount
}

// FirstDraft is Amount as it was before anybody compared it with the
// old system. The senior discount is tidied into one formula, which
// drops the fraction once.
func (rt Rates) FirstDraft(r billcalc.Reading) int64 {
	if r.Rate != 'S' {
		return rt.Amount(r)
	}
	usage := Usage(r)
	low := min(usage, rt.TierLimit)
	high := usage - low
	hundredths := rt.Base*100 + low*rt.LowPer100 + high*rt.HighPer100
	return rt.special(r, hundredths*rt.SeniorPercent/10000)
}

// Records writes the bills in the old system's file layout.
func Records(rs []billcalc.Reading,
	amount func(billcalc.Reading) int64) []string {
	var out []string
	for _, r := range rs {
		out = append(out, fmt.Sprintf("%07d%06d%09d",
			r.Account, Usage(r), amount(r)))
	}
	return out
}

// Report writes the nightly report for a set of bills.
func Report(bills []billcalc.Bill, date, time string) string {
	var b strings.Builder
	var total int64
	fmt.Fprintf(&b, "NIGHTLY BILLS RUN %s %s\n", date, time)
	for _, bill := range bills {
		total += bill.Amount
		fmt.Fprintf(&b, "%07d  %7s  %10s\n",
			bill.Account, commas(bill.Usage), dollars(bill.Amount))
	}
	fmt.Fprintf(&b, "%-12s%14s\n", "TOTAL", dollars(total))
	return b.String()
}

func dollars(cents int64) string {
	return fmt.Sprintf("$%s.%02d", commas(cents/100), cents%100)
}

// commas writes 1234567 as 1,234,567.
func commas(n int64) string {
	if n < 1000 {
		return fmt.Sprint(n)
	}
	return fmt.Sprintf("%s,%03d", commas(n/1000), n%1000)
}
