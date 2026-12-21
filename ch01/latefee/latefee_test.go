package latefee

import "testing"

// These are the tests most of us would write from the policy
// document. The rewrite passes all of them.
func TestRewriteFollowsPolicy(t *testing.T) {
	tests := []struct{ balance, want int64 }{
		{2000, 30},   // $20.00 -> $0.30
		{5000, 75},   // $50.00 -> $0.75
		{10000, 150}, // $100.00 -> $1.50
	}
	for _, tt := range tests {
		if got := Rewrite(tt.balance); got != tt.want {
			t.Errorf("Rewrite(%d) = %d, want %d",
				tt.balance, got, tt.want)
		}
		if got := Legacy(tt.balance); got != tt.want {
			t.Errorf("Legacy(%d) = %d, want %d",
				tt.balance, got, tt.want)
		}
	}
}

// The comparison table in section 1.3.
func TestBookTable(t *testing.T) {
	tests := []struct{ balance, old, new int64 }{
		{2000, 30, 30},
		{5000, 75, 75},
		{10000, 150, 150},
		{1299, 19, 19},
		{4710, 70, 71},
		{8325, 124, 125},
	}
	for _, tt := range tests {
		o, n := Legacy(tt.balance), Rewrite(tt.balance)
		if o != tt.old || n != tt.new {
			t.Errorf("balance %d: got %d and %d, want %d and %d",
				tt.balance, o, n, tt.old, tt.new)
		}
	}
}

// Every balance from one cent to $100.00: half of them disagree, and
// always by exactly one cent.
func TestHalfTheBalancesDisagree(t *testing.T) {
	var balances []int64
	for b := int64(1); b <= 10000; b++ {
		balances = append(balances, b)
	}
	diffs := Compare(balances, Legacy, Rewrite)
	if len(diffs) != 5000 {
		t.Errorf("got %d differences, want 5000", len(diffs))
	}
	for _, d := range diffs {
		if d.New-d.Old != 1 {
			t.Errorf("balance %d: off by %d cents, want 1",
				d.Balance, d.New-d.Old)
		}
	}
}
