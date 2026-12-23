package decimal

import "math/big"

// Example is something that the old system worked out.
type Example struct {
	Amount int64 // cents
	Result int64 // cents
}

// Way is one way in which it might have done that.
type Way struct {
	Name string
	Do   func(amount int64) int64
}

// Fit returns the names of the ways that explain every example. If
// there's more than one, you need more examples. If there are none, it
// does something that you haven't thought of.
func Fit(ways []Way, examples []Example) []string {
	var names []string
next:
	for _, w := range ways {
		for _, e := range examples {
			if w.Do(e.Amount) != e.Result {
				continue next
			}
		}
		names = append(names, w.Name)
	}
	return names
}

// Percent lists the usual ways of taking a percentage.
func Percent(rate *big.Rat) []Way {
	var ways []Way
	for _, w := range []struct {
		name string
		r    Rounding
	}{
		{"drop", Drop}, {"half up", HalfUp}, {"half to even", HalfEven},
	} {
		f := Field{Digits: 11, Decimals: 2, Signed: true, Rounding: w.r}
		ways = append(ways, Way{w.name, func(amount int64) int64 {
			n, _ := f.Store(Mul(Cents(amount), rate))
			return n
		}})
	}
	return ways
}
