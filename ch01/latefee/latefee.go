// Package latefee shows how a sensible rewrite can disagree with the
// system it replaces. It goes with Chapter 1.
package latefee

// Legacy does what the old COBOL program does. COBOL drops the extra
// decimal places when it stores a result, unless the programmer wrote
// ROUNDED. Amounts are in cents and are never negative here.
func Legacy(balance int64) int64 {
	return balance * 15 / 1000
}

// Rewrite does what the policy document says: 1.5% of the overdue
// balance, rounded to the nearest cent.
func Rewrite(balance int64) int64 {
	return (balance*15 + 500) / 1000
}

// Diff is one input for which the two versions disagree.
type Diff struct {
	Balance, Old, New int64
}

// Compare runs both versions over the same balances and returns
// every disagreement.
func Compare(balances []int64, old, new func(int64) int64) []Diff {
	var diffs []Diff
	for _, b := range balances {
		o, n := old(b), new(b)
		if o != n {
			diffs = append(diffs, Diff{Balance: b, Old: o, New: n})
		}
	}
	return diffs
}
