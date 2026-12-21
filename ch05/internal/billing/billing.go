// Package billing holds Tallow Creek's billing rules. It doesn't know
// where readings come from or where bills go.
package billing

// Money and water are both whole numbers, but they aren't the same
// thing, so they have different types.
type (
	Gallons int64
	Cents   int64
	Price   int64 // cents for each 100 gallons
)

// Class is the kind of customer.
type Class int

const (
	Residential Class = iota + 1
	Senior
	Commercial
	Hydrant
)

// Reading is what we need to know to bill one customer.
type Reading struct {
	Account   string // digits, but not a number: 0041877
	Class     Class
	Used      Gallons
	Estimated bool
}

// Bill is what one customer owes.
type Bill struct {
	Account string
	Used    Gallons
	Amount  Cents
}

// Rates holds everything that can change without changing the rules.
type Rates struct {
	Base           Cents
	TierLimit      Gallons
	Low, High      Price
	CommercialBase Cents
	Commercial     Price
	SeniorPercent  int64
	EstimateCap    Cents
	Flat           map[string]Cents // by account
}

// Current returns the rates in force today.
func Current() Rates {
	return Rates{
		Base: 1200, TierLimit: 5000, Low: 42, High: 65,
		CommercialBase: 2500, Commercial: 37,
		SeniorPercent: 85, EstimateCap: 25000,
		Flat: map[string]Cents{"0041877": 12000},
	}
}

// Bill works out one bill.
func (rt Rates) Bill(r Reading) Bill {
	var amount Cents
	switch r.Class {
	case Residential:
		amount = rt.residential(r.Used)
	case Senior:
		// The fraction of a cent is dropped twice, once here and once
		// inside residential. The old system does the same.
		amount = rt.residential(r.Used) * Cents(rt.SeniorPercent) / 100
	case Commercial:
		amount = rt.CommercialBase +
			Cents(cost(r.Used, rt.Commercial)/100)
	case Hydrant:
		// Free until the city agrees a rate.
	}
	if flat, ok := rt.Flat[r.Account]; ok {
		amount = flat
	}
	if r.Estimated {
		amount = min(amount, rt.EstimateCap)
	}
	return Bill{Account: r.Account, Used: r.Used, Amount: amount}
}

func (rt Rates) residential(used Gallons) Cents {
	low := min(used, rt.TierLimit)
	high := used - low
	return rt.Base + Cents((cost(low, rt.Low)+cost(high, rt.High))/100)
}

// cost returns hundredths of a cent, so that the caller decides when
// the fraction is dropped.
func cost(used Gallons, p Price) int64 {
	return int64(used) * int64(p)
}
