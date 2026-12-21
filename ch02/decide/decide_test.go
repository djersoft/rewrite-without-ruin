package decide

import "testing"

const (
	oldYearly = 900_000 // what the old system costs to run
	horizon   = 15      // how far ahead we're willing to look
)

var replace = Plan{
	Name: "Replace", BuildCost: 1_800_000, BuildYears: 2,
	YearlyCost: 300_000,
}

// The tables in section 2.5.
func TestBreakEven(t *testing.T) {
	// The savings turn out to be half of what was promised.
	halfSavings := replace
	halfSavings.YearlyCost = 600_000

	// A small project that removes one expensive part.
	small := Plan{
		Name: "Replace one part", BuildCost: 200_000, BuildYears: 1,
		YearlyCost: 800_000,
	}

	tests := []struct {
		name string
		plan Plan
		want int64 // 0 means not within the horizon
	}{
		{"as planned", replace, 5},
		{"50% over, 1 year late", replace.Slip(50, 1), 8},
		{"100% over, 2 years late", replace.Slip(100, 2), 10},
		{"half the savings", halfSavings, 8},
		{"half the savings, 50% over, 1 year late",
			halfSavings.Slip(50, 1), 12},
		{"half the savings, 100% over, 2 years late",
			halfSavings.Slip(100, 2), 0},
		{"one part, as planned", small, 3},
		{"one part, 50% over, 1 year late", small.Slip(50, 1), 5},
	}
	for _, tt := range tests {
		got, ok := tt.plan.BreakEven(oldYearly, horizon)
		if got != tt.want || ok != (tt.want != 0) {
			t.Errorf("%s: got year %d (%t), want %d",
				tt.name, got, ok, tt.want)
		}
	}
}

func TestSlipLeavesTheOriginalAlone(t *testing.T) {
	late := replace.Slip(50, 1)
	if late.BuildCost != 2_700_000 || late.BuildYears != 3 {
		t.Errorf("got %+v", late)
	}
	if replace.BuildCost != 1_800_000 || replace.BuildYears != 2 {
		t.Errorf("Slip changed the original: %+v", replace)
	}
}

// A new system that costs as much to run never pays for itself.
func TestNoSavingsNeverBreaksEven(t *testing.T) {
	p := replace
	p.YearlyCost = oldYearly
	if y, ok := p.BreakEven(oldYearly, 100); ok {
		t.Errorf("got year %d, want never", y)
	}
}
