package billing

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/djersoft/rewrite-without-ruin/ch03/billcalc"
	"github.com/djersoft/rewrite-without-ruin/ch04/golden"
)

var billLayout = []golden.Field{
	{Name: "account", From: 0, To: 7},
	{Name: "gallons", From: 7, To: 13},
	{Name: "amount", From: 13, To: 22},
}

func read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../legacy/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// night returns the input, what the old system made of it, and a
// function that says which of the old rules a difference involves.
func night(t *testing.T) (in []billcalc.Reading, want []string,
	label func(golden.Diff) string) {
	t.Helper()
	for _, line := range strings.Fields(read(t, "night-readings.txt")) {
		r, err := billcalc.ParseReading(line)
		if err != nil {
			t.Fatal(err)
		}
		in = append(in, r)
	}
	var old billcalc.Program
	var rules []string
	for _, r := range in {
		fired := old.Bill(r).Rules
		name := string(fired[0])
		if slices.Contains(fired, billcalc.Senior) {
			name = string(billcalc.Senior)
		}
		if slices.Contains(fired, billcalc.UnknownRate) {
			name = string(billcalc.UnknownRate)
		}
		rules = append(rules, name)
	}
	label = func(d golden.Diff) string { return rules[d.Line-1] }
	return in, strings.Fields(read(t, "night-bills.txt")), label
}

func compare(t *testing.T, want, got []string) []golden.Diff {
	t.Helper()
	diffs, err := golden.Compare(want, got, billLayout)
	if err != nil {
		t.Fatal(err)
	}
	return diffs
}

// Section 4.5: what the comparison says about the first draft.
func TestFirstDraftDiffers(t *testing.T) {
	in, want, label := night(t)
	diffs := compare(t, want, Records(in, Current().FirstDraft))
	first := "line 3, 0040003: amount was 000002041, now 000002042"
	if got := diffs[0].String(); got != first {
		t.Errorf("got %q, want %q", got, first)
	}
	groups := golden.Group(diffs, label)
	wantGroups := map[string]int{
		"senior discount": 71, "unknown rate code": 16,
	}
	if !maps.Equal(groups, wantGroups) {
		t.Errorf("got %v, want %v", groups, wantGroups)
	}
}

var approved = []golden.Approved{{
	Label: "unknown rate code",
	Field: "amount",
	Got:   "000000000",
	Why: "Fire hydrants. Billing manager, January 20: charge " +
		"nothing until the city agrees a rate.",
}}

// The main test: any difference nobody has approved is a failure.
func TestMatchesTheOldSystem(t *testing.T) {
	in, want, label := night(t)
	diffs := compare(t, want, Records(in, Current().Amount))
	for _, d := range golden.Unexplained(diffs, label, approved) {
		t.Error(d)
	}
}

// The faithful copy from Chapter 3 matches with nothing approved, so
// the labels can be trusted.
func TestFaithfulCopyMatchesExactly(t *testing.T) {
	in, want, _ := night(t)
	var old billcalc.Program
	got := Records(in, func(r billcalc.Reading) int64 {
		return old.Bill(r).Amount
	})
	if diffs := compare(t, want, got); len(diffs) != 0 {
		t.Errorf("%d differences, first: %v", len(diffs), diffs[0])
	}
}

// Section 4.8: break one thing at a time, and see who notices.
func TestTheTestNotices(t *testing.T) {
	in, want, label := night(t)
	for _, tt := range []struct {
		name    string
		breakIt func(*Rates)
		noticed int
	}{
		{"nothing broken", func(*Rates) {}, 0},
		{"base charge 1 cent higher",
			func(r *Rates) { r.Base++ }, 1766},
		{"tier limit 5,001", func(r *Rates) { r.TierLimit++ }, 293},
		{"senior pays 86%",
			func(r *Rates) { r.SeniorPercent++ }, 200},
		{"cap 1 cent higher",
			func(r *Rates) { r.EstimateCap++ }, 6},
		{"contract forgotten", func(r *Rates) { r.Flat = nil }, 1},
	} {
		rates := Current()
		tt.breakIt(&rates)
		diffs := compare(t, want, Records(in, rates.Amount))
		n := len(golden.Unexplained(diffs, label, approved))
		if n != tt.noticed {
			t.Errorf("%s: noticed %d, want %d", tt.name, n, tt.noticed)
		}
	}
}

// How often the night uses each rule.
func TestNightUsesEveryRule(t *testing.T) {
	in, _, _ := night(t)
	var old billcalc.Program
	var bills []billcalc.Bill
	for _, r := range in {
		bills = append(bills, old.Bill(r))
	}
	got := billcalc.Count(bills)
	want := map[billcalc.Rule]int{
		billcalc.Residential: 1795,
		billcalc.SecondTier:  1113,
		billcalc.Senior:      200,
		billcalc.Commercial:  189,
		billcalc.Rollover:    33,
		billcalc.UnknownRate: 16,
		billcalc.EstimateCap: 6,
		billcalc.Contract:    1,
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// Section 4.9: pull the hydrants out of the file and their old bills
// no longer make sense, because the customer before has gone.
func TestPickingRecordsChangesTheAnswer(t *testing.T) {
	in, want, _ := night(t)
	var picked []billcalc.Reading
	var saved []string
	for i, r := range in {
		if r.Rate == 'F' {
			picked = append(picked, r)
			saved = append(saved, want[i])
		}
	}
	var old billcalc.Program
	got := Records(picked, func(r billcalc.Reading) int64 {
		return old.Bill(r).Amount
	})
	diffs := compare(t, saved, got)
	if len(picked) != 16 || len(diffs) != 16 {
		t.Errorf("%d of %d differ", len(diffs), len(picked))
	}
}

// Section 4.7: the report matches once the run time is masked.
func TestReport(t *testing.T) {
	var bills []billcalc.Bill
	for _, line := range strings.Fields(read(t, "small-bills.txt")) {
		var b billcalc.Bill
		if _, err := fmt.Sscanf(line, "%7d%6d%9d",
			&b.Account, &b.Usage, &b.Amount); err != nil {
			t.Fatal(err)
		}
		bills = append(bills, b)
	}
	want := read(t, "small-report.txt")
	got := Report(bills, "2027/01/12", "02/00/07")
	if got == want {
		t.Error("the run times should differ")
	}
	if golden.MaskRunTime(got) != golden.MaskRunTime(want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
