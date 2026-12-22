package nightly

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/djersoft/rewrite-without-ruin/ch03/billcalc"
	"github.com/djersoft/rewrite-without-ruin/ch04/billing"
)

func account(line string) string { return line[:7] }

func amount(line string) (int64, error) {
	return strconv.ParseInt(line[13:], 10, 64)
}

func load(t *testing.T, name string) []string {
	t.Helper()
	data, err := os.ReadFile("../../ch04/legacy/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(data))
}

// night returns what the COBOL program wrote, and what ours does.
func night(t *testing.T) (old, new []string, rate map[string]byte) {
	t.Helper()
	var in []billcalc.Reading
	rate = map[string]byte{}
	for _, line := range load(t, "night-readings.txt") {
		r, err := billcalc.ParseReading(line)
		if err != nil {
			t.Fatal(err)
		}
		in = append(in, r)
		rate[line[:7]] = r.Rate
	}
	return load(t, "night-bills.txt"),
		billing.Records(in, billing.Current().Amount), rate
}

func TestNight(t *testing.T) {
	old, new, rate := night(t)
	n, err := Compare(old, new, account, amount)
	if err != nil {
		t.Fatal(err)
	}
	if n.Same != 1984 || len(n.Changed) != 16 || n.OnlyOld != nil ||
		n.OnlyNew != nil || n.Twice != nil {
		t.Errorf("got %+v", n)
	}
	// Is the money that's missing exactly the hydrants' money?
	var hydrants int64
	for _, line := range old {
		if !strings.ContainsRune("RCS", rune(rate[account(line)])) {
			cents, _ := amount(line)
			hydrants += cents
		}
	}
	if n.OldTotal-n.NewTotal != hydrants {
		t.Errorf("%d apart, hydrants %d", n.OldTotal-n.NewTotal,
			hydrants)
	}
	if n.OldTotal != 127_127_64 || n.NewTotal != 126_332_45 {
		t.Errorf("totals %d and %d", n.OldTotal, n.NewTotal)
	}
}

// One record is missing from the new file.
func TestMissingRecord(t *testing.T) {
	old, new, _ := night(t)
	new = slices.Delete(new, 499, 500)

	byLine := 1 // the last line of the old file has no partner
	for i := range new {
		if new[i] != old[i] {
			byLine++
		}
	}
	n, err := Compare(old, new, account, amount)
	if err != nil {
		t.Fatal(err)
	}
	if byLine != 1505 {
		t.Errorf("by line: %d", byLine)
	}
	if len(n.OnlyOld) != 1 || n.OnlyOld[0] != "0040500" ||
		len(n.Changed) != 16 || n.Same != 1983 {
		t.Errorf("got %+v", n)
	}
}

func TestTwiceAndExtra(t *testing.T) {
	old, new, _ := night(t)
	new = append(new, new[0], "9999999000000000000001")
	n, err := Compare(old, new, account, amount)
	if err != nil {
		t.Fatal(err)
	}
	if len(n.Twice) != 1 || n.Twice[0] != "0040001" ||
		len(n.OnlyNew) != 1 || n.OnlyNew[0] != "9999999" {
		t.Errorf("got %+v", n)
	}
}
