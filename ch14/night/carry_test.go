package night

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/djersoft/rewrite-without-ruin/ch03/billcalc"
	"github.com/djersoft/rewrite-without-ruin/ch04/billing"
)

// readings makes up one night for 2,000 customers. A tenth of them are
// seniors.
func readings(rnd *rand.Rand) []billcalc.Reading {
	var rs []billcalc.Reading
	for i := range 2000 {
		rate := byte('R')
		if i%10 == 0 {
			rate = 'S'
		}
		previous := rnd.Int64N(900_000)
		rs = append(rs, billcalc.Reading{Account: int64(50_001 + i),
			Rate: rate, Previous: previous,
			Current: previous + 1000 + rnd.Int64N(11_000), Source: 'A'})
	}
	return rs
}

// post adds a night's bills to the balances.
func post(balances map[int64]int64, rs []billcalc.Reading,
	amount func(billcalc.Reading) int64) map[int64]int64 {
	next := map[int64]int64{}
	for _, r := range rs {
		next[r.Account] = balances[r.Account] + amount(r)
	}
	return next
}

func different(a, b map[int64]int64) int {
	n := 0
	for account, balance := range a {
		if b[account] != balance {
			n++
		}
	}
	return n
}

// The new program has the mistake from Chapter 4 for three nights, and
// then it's fixed. It starts each night either from its own balances or
// from the old system's.
func TestCarriedOver(t *testing.T) {
	rnd := rand.New(rand.NewPCG(14, 2026))
	rates := billing.Current()
	old, own := map[int64]int64{}, map[int64]int64{}
	var fromOwn, fromOld []int
	for night := 1; night <= 5; night++ {
		amount := rates.FirstDraft
		if night > 3 {
			amount = rates.Amount
		}
		rs := readings(rnd)
		shared := post(old, rs, amount)
		own = post(own, rs, amount)
		old = post(old, rs, rates.Amount)
		fromOwn = append(fromOwn, different(old, own))
		fromOld = append(fromOld, different(old, shared))
	}
	if !slices.Equal(fromOwn, []int{85, 118, 151, 151, 151}) ||
		!slices.Equal(fromOld, []int{85, 65, 73, 0, 0}) {
		t.Error(fromOwn, fromOld)
	}
}
