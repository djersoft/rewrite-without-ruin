package capstone

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/djersoft/rewrite-without-ruin/ch04/golden"
	"github.com/djersoft/rewrite-without-ruin/ch14/night"
)

var ctx = context.Background()

func load(t *testing.T) []Saved {
	t.Helper()
	nights, err := Load("../legacy")
	if err != nil {
		t.Fatal(err)
	}
	if len(nights) != 92 {
		t.Fatal(len(nights))
	}
	return nights
}

func on(t *testing.T, day string) Saved {
	t.Helper()
	for _, s := range load(t) {
		if s.Day == day {
			return s
		}
	}
	t.Fatal("no such night: " + day)
	return Saved{}
}

func TestStory(t *testing.T) {
	var b bytes.Buffer
	if err := Story(&b, load(t)); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../legacy/story.txt")
	if err != nil {
		t.Fatal(err)
	}
	if b.String() != string(want) {
		t.Error(b.String())
	}
}

// All 92 nights, with nothing old in between: the new report from the
// new bills. It should only differ by what we've explained.
func TestOnItsOwn(t *testing.T) {
	for _, s := range load(t) {
		dir := t.TempDir()
		if err := write(dir, "READINGS", s.Readings); err != nil {
			t.Fatal(err)
		}
		// Nothing old may run here.
		never := func(context.Context, string) error {
			return errors.New("the old one shouldn't run")
		}
		n := Chain(dir, s.Day, never, never)
		n.Steps[0].Use, n.Steps[1].Use = night.New, night.New
		if err := n.Run(ctx, s.Day); err != nil {
			t.Fatal(s.Day, err)
		}
		bills, err := read(dir, "BILLS")
		if err != nil {
			t.Fatal(err)
		}
		res, err := Compare(s.Day, s.Readings, s.Bills, bills)
		if err != nil || len(res.Problems) > 0 {
			t.Fatal(s.Day, err, res.Problems)
		}
		report, err := read(dir, "REPORT")
		if err != nil {
			t.Fatal(err)
		}
		was, is := reportTotal(t, s.Report), reportTotal(t, report)
		if was-is != res.Explained {
			t.Errorf("%s: %d, %d, %d", s.Day, was, is, res.Explained)
		}
	}
}

func reportTotal(t *testing.T, report []string) int64 {
	t.Helper()
	last := strings.NewReplacer("TOTAL", "", "$", "", ",", "", ".", "").
		Replace(report[len(report)-1])
	var n int64
	if _, err := fmt.Sscan(last, &n); err != nil {
		t.Fatal(err)
	}
	return n
}

// The new report from the old bills is the same, every night.
func TestReports(t *testing.T) {
	for _, s := range load(t) {
		dir := t.TempDir()
		if err := write(dir, "BILLS", s.Bills); err != nil {
			t.Fatal(err)
		}
		if err := night.NewReport(ctx, dir); err != nil {
			t.Fatal(err)
		}
		got, err := read(dir, "REPORT")
		if err != nil {
			t.Fatal(err)
		}
		if golden.MaskRunTime(strings.Join(got, "\n")) !=
			golden.MaskRunTime(strings.Join(s.Report, "\n")) {
			t.Error(s.Day)
		}
	}
}

// The new program breaks on a night with a blank reading. Can the old
// one really step in?
func TestSafetyNet(t *testing.T) {
	s := on(t, "2027-03-11")
	oldBills := Replay("BILLS", s.Bills)
	run := func(old night.Program) (string, error) {
		dir := t.TempDir()
		if err := write(dir, "READINGS", s.Readings); err != nil {
			t.Fatal(err)
		}
		n := Chain(dir, s.Day, oldBills, Replay("REPORT", s.Report))
		n.Steps[0].Use, n.Steps[0].Old = night.New, old
		n.Steps[0].New = func(context.Context, string) error {
			return errors.New("no more memory")
		}
		err := n.Run(ctx, s.Day)
		aside, _ := os.ReadFile(filepath.Join(dir, "ASIDE"))
		return string(aside), err
	}
	_, err := run(oldBills)
	if err == nil || err.Error() != "bills: it didn't write ASIDE" {
		t.Error(err)
	}
	aside, err := run(WithAside(oldBills))
	if err != nil || aside != "0041077 no reading\n" {
		t.Error(aside, err)
	}
}

// Would the person who looks at the ten largest bills have seen it?
func TestTenLargest(t *testing.T) {
	seen, missed := 0, 0
	var most, least int64 = 0, 1 << 40
	for _, s := range load(t) {
		was := byAccount(s.Bills)
		var all []int64
		for _, c := range was {
			all = append(all, c)
		}
		sort.Slice(all, func(i, j int) bool { return all[i] > all[j] })
		for _, r := range s.Readings {
			if r[14:20] != "      " {
				continue
			}
			c := was[account(r)]
			most, least = max(most, c), min(least, c)
			if c >= all[9] {
				seen++
			} else {
				missed++
			}
		}
	}
	if got := fmt.Sprint(seen, missed, most, least); got !=
		"18 0 534023 50962" {
		t.Error(got)
	}
}

func TestCompare(t *testing.T) {
	readings := []string{"0000001R000000001000A",
		"0000002F000000001000A", "0000003R000000      A"}
	old := []string{"0000001001000000001620",
		"0000002001000000001620", "0000003551600000005000"}
	for _, c := range []struct{ name, new, want string }{
		{"fine", "0000001001000000001620 0000002001000000000000", ""},
		{"a cent", "0000001001000000001621 0000002001000000000000",
			"0000001: was 1620, is 1621"},
		{"hydrant", "0000001001000000001620 0000002001000000000001",
			"0000002: was 1620, is 1"},
		{"gone", "0000002001000000000000", "0000001: no new bill"},
		{"twice", "0000001001000000001620 0000001001000000001620" +
			" 0000002001000000000000", "0000001: a bill too many"},
		{"new", "0000001001000000001620 0000002001000000000000" +
			" 0000004001000000000000", "0000004: a bill too many"},
	} {
		res, err := Compare("2027-03-01", readings, old,
			strings.Fields(c.new))
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(res.Problems, "; "); got != c.want {
			t.Errorf("%s: %q", c.name, got)
		}
	}
}

func TestReady(t *testing.T) {
	nights := func(days ...string) (list []Result) {
		for _, d := range days {
			r := Result{Day: strings.TrimSuffix(d, "!")}
			if r.Day != d {
				r.Problems = []string{"something"}
			}
			list = append(list, r)
		}
		return list
	}
	for _, c := range []struct {
		list []Result
		want bool
	}{
		{nights("2027-04-29", "2027-04-30", "2027-05-01"), true},
		{nights("2027-04-30", "2027-05-01"), false},
		{nights("2027-04-27", "2027-04-28", "2027-04-29"), false},
		{nights("2027-04-29", "2027-04-30", "2027-05-01",
			"2027-05-02!", "2027-05-03", "2027-05-04",
			"2027-05-05"), false},
	} {
		if Ready(c.list, 3) != c.want {
			t.Error(c.list)
		}
	}
}
