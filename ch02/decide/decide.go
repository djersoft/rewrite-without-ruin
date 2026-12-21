// Package decide compares the cost of changing an old system with the
// cost of leaving it alone. It goes with Chapter 2.
package decide

// Plan is one way of changing the system. Amounts are whole dollars.
type Plan struct {
	Name       string
	BuildCost  int64 // total cost of the project
	BuildYears int64 // the old system keeps running all this time
	YearlyCost int64 // running cost once the project is finished
}

// Slip returns the plan as it looks if it runs over: costPct is the
// extra cost as a percentage, and years is how late it finishes.
func (p Plan) Slip(costPct, years int64) Plan {
	p.BuildCost += p.BuildCost * costPct / 100
	p.BuildYears += years
	return p
}

// BreakEven returns the first year by the end of which the plan has
// cost no more than leaving the old system alone. The old system costs
// oldYearly a year, and it has to be paid for until the build is done.
// The second result is false if that doesn't happen within the horizon.
func (p Plan) BreakEven(oldYearly, horizon int64) (int64, bool) {
	for y := p.BuildYears + 1; y <= horizon; y++ {
		change := p.BuildCost + oldYearly*p.BuildYears +
			p.YearlyCost*(y-p.BuildYears)
		if change <= oldYearly*y {
			return y, true
		}
	}
	return 0, false
}
