package billcalc

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func readings(t *testing.T) []Reading {
	t.Helper()
	data, err := os.ReadFile("../legacy/readings.txt")
	if err != nil {
		t.Fatal(err)
	}
	var out []Reading
	for _, line := range strings.Fields(string(data)) {
		r, err := ParseReading(line)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

func run(rs []Reading) []Bill {
	var p Program
	var out []Bill
	for _, r := range rs {
		out = append(out, p.Bill(r))
	}
	return out
}

// The table in section 3.6.
func TestSampleBills(t *testing.T) {
	want := []Bill{
		{10001, 4200, 2964, []Rule{Residential}},
		{10002, 8125, 5331, []Rule{Residential, SecondTier}},
		{10003, 3338, 2210, []Rule{Residential, Senior}},
		{10004, 61200, 25144, []Rule{Commercial}},
		{10005, 330, 25144, []Rule{UnknownRate}},
		{10006, 3200, 2544, []Rule{Rollover, Residential}},
		{41877, 88000, 12000, []Rule{Commercial, Contract}},
		{41900, 78500, 25000, []Rule{Commercial, EstimateCap}},
	}
	got := run(readings(t))
	if len(got) != len(want) {
		t.Fatalf("got %d bills, want %d", len(got), len(want))
	}
	for i, w := range want {
		g := got[i]
		if g.Account != w.Account || g.Usage != w.Usage ||
			g.Amount != w.Amount || !slices.Equal(g.Rules, w.Rules) {
			t.Errorf("bill %d: got %+v, want %+v", i, g, w)
		}
	}
	if n := Count(got)[Residential]; n != 4 {
		t.Errorf("residential fired %d times, want 4", n)
	}
}

// bills.txt is what BILLCALC.cbl itself wrote for readings.txt, when
// compiled with GnuCOBOL 3.1.2.
func TestMatchesTheRealProgram(t *testing.T) {
	data, err := os.ReadFile("../legacy/bills.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Fields(string(data))
	var got []string
	for _, b := range run(readings(t)) {
		got = append(got,
			fmt.Sprintf("%07d%06d%09d", b.Account, b.Usage, b.Amount))
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}

// The same customer with the same reading gets a different bill
// depending on who comes before them in the file.
func TestUnknownRateDependsOnTheCustomerBefore(t *testing.T) {
	rs := readings(t)
	hydrant := rs[4]
	for _, tt := range []struct {
		name   string
		before []Reading
		want   int64
	}{
		{"after the commercial customer", rs[3:4], 25144},
		{"after the first house", rs[0:1], 2964},
		{"first in the file", nil, 0},
	} {
		bills := run(append(slices.Clone(tt.before), hydrant))
		if got := bills[len(bills)-1].Amount; got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

// Dropping the fraction once instead of twice changes the bill.
func TestSeniorDropsTheFractionTwice(t *testing.T) {
	const usage = 3338
	var p Program
	old := p.Bill(Reading{Rate: 'S', Current: usage}).Amount
	once := int64((120000 + usage*42) * 85 / 10000)
	if old != 2210 || once != 2211 {
		t.Errorf("got %d and %d, want 2210 and 2211", old, once)
	}
}

// A reading that's ten gallons too low looks like a full trip round
// the dial.
func TestSmallMisreadBecomesAHugeBill(t *testing.T) {
	var p Program
	b := p.Bill(Reading{Rate: 'R', Previous: 412000, Current: 411990})
	if b.Usage != 999_990 || b.Amount != 650_043 {
		t.Errorf("got %d gallons, %d cents", b.Usage, b.Amount)
	}
}

func TestParseReadingRejectsBadRecords(t *testing.T) {
	for _, line := range []string{
		"", "0010001R104200108400", "00100X1R104200108400A",
		"0010001R-04200108400A",
	} {
		if _, err := ParseReading(line); err == nil {
			t.Errorf("%q: want an error", line)
		}
	}
}
