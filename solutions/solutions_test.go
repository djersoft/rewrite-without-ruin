package solutions

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/djersoft/rewrite-without-ruin/ch01/latefee"
	"github.com/djersoft/rewrite-without-ruin/ch02/decide"
	"github.com/djersoft/rewrite-without-ruin/ch03/billcalc"
	"github.com/djersoft/rewrite-without-ruin/ch04/billing"
	"github.com/djersoft/rewrite-without-ruin/ch06/customers"
	"github.com/djersoft/rewrite-without-ruin/ch06/mainframe"
	"github.com/djersoft/rewrite-without-ruin/ch14/night"
	"github.com/djersoft/rewrite-without-ruin/ch15/decimal"
	"github.com/djersoft/rewrite-without-ruin/ch16/dates"
	"github.com/djersoft/rewrite-without-ruin/ch17/text"
	"github.com/djersoft/rewrite-without-ruin/ch20/speed"
	"github.com/djersoft/rewrite-without-ruin/ch24/capstone"
)

func same(t *testing.T, name string, got, want any) {
	t.Helper()
	if g, w := fmt.Sprint(got), fmt.Sprint(want); g != w {
		t.Errorf("%s: got %s, want %s", name, g, w)
	}
}

func file(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func upTo(n int64) (list []int64) {
	for b := int64(1); b <= n; b++ {
		list = append(list, b)
	}
	return list
}

func TestChapter1(t *testing.T) {
	right := func(b int64) int64 { return b * 15 / 1000 }
	same(t, "1", len(latefee.Compare(upTo(100_000), latefee.Legacy,
		right)), 0)
	var more int64
	diffs := latefee.Compare(upTo(10_000), latefee.Legacy,
		latefee.Rewrite)
	for _, d := range diffs {
		more += d.New - d.Old
	}
	same(t, "2", fmt.Sprint(len(diffs), more), "5000 5000")
	two := latefee.Compare(upTo(10_000),
		func(b int64) int64 { return b * 20 / 1000 },
		func(b int64) int64 { return (b*20 + 500) / 1000 })
	same(t, "3", fmt.Sprint(len(two), two[0], two[24], two[25]),
		"5000 {25 0 1} {49 0 1} {75 1 2}")
}

var big2 = decide.Plan{BuildCost: 1_800_000, BuildYears: 2,
	YearlyCost: 300_000}
var small = decide.Plan{BuildCost: 200_000, BuildYears: 1,
	YearlyCost: 800_000}

func TestChapter2(t *testing.T) {
	same(t, "1", fmt.Sprint(Saved(big2, 900_000, 5),
		Saved(small, 900_000, 5), Saved(big2, 900_000, 15),
		Saved(small, 900_000, 15)), "0 200000 6000000 1200000")
	var years []int64
	for _, p := range []decide.Plan{big2, big2.Slip(50, 1),
		big2.Slip(100, 2), small} {
		for _, pct := range []int64{0, 5} {
			y, _ := BreakEven(p, 900_000, pct, 20)
			years = append(years, y)
		}
	}
	same(t, "2", years, "[5 5 8 7 10 9 3 3]")
	same(t, "3", Balance([]Step{{1_800_000, 2, 600_000}}, 5),
		"[-900000 -1800000 -1200000 -600000 0]")
	same(t, "3", Balance([]Step{{900_000, 1, 300_000},
		{900_000, 1, 300_000}}, 5),
		"[-900000 -1500000 -900000 -300000 300000]")
}

func readings(t *testing.T, name string) (list []billcalc.Reading) {
	t.Helper()
	for _, line := range strings.Fields(string(file(t, name))) {
		r, err := billcalc.ParseReading(line)
		if err != nil {
			t.Fatal(err)
		}
		list = append(list, r)
	}
	return list
}

func TestChapter3And4(t *testing.T) {
	all := []string{"A", "B", "C", "D"}
	list, err := Thru(all, "B", "C")
	same(t, "3.1", fmt.Sprint(list, err), "[B C] <nil>")
	if _, err := Thru(all, "C", "B"); err == nil {
		t.Error("that's worth a question")
	}
	same(t, "3.2", Codes(readings(t, "ch03/legacy/readings.txt")),
		"map[C:{3 398000 778500} F:{1 450 450} "+
			"R:{3 1900 228275} S:{1 90648 90648}]")
	// The contract first and then the cap, or the other way around.
	// It matters when the flat rate is over $250.
	for _, c := range [][3]int64{{12000, 12000, 12000},
		{30000, 25000, 30000}} {
		rates := billing.Current()
		rates.Flat = map[int64]int64{41877: c[0]}
		same(t, "3.4", rates.Amount(billcalc.Reading{Account: 41877,
			Rate: 'C', Current: 90_000, Source: 'E'}), c[1])
		same(t, "3.4", rates.Amount(billcalc.Reading{Account: 41877,
			Rate: 'C', Current: 90_000, Source: 'A'}), c[2])
	}
	var p billcalc.Program
	same(t, "4.1", p.Bill(billcalc.Reading{Account: 41877, Rate: 'C',
		Current: 90_000, Source: 'E'}).Amount, 12000)
	groups := map[int64]int{}
	for i, line := range strings.Fields(string(file(t,
		"ch01/legacy/fees.txt"))) {
		var balance, fee int64
		if _, err := fmt.Sscanf(line, "%7d%7d", &balance, &fee); err !=
			nil {
			t.Fatal(i, err)
		}
		if n := latefee.Rewrite(balance) - fee; n != 0 {
			groups[n]++
		}
	}
	same(t, "4.4", groups, "map[1:5000]")
}

func TestRatesOn(t *testing.T) {
	old, new := billing.Current(), billing.Current()
	new.Base = 1240
	list := []Dated{{"2020-01-01", old}, {"2027-04-01", new}}
	for day, want := range map[string]int64{"2027-03-31": 1200,
		"2027-04-01": 1240, "2030-01-01": 1240} {
		r, err := RatesOn(list, day)
		if err != nil || r.Base != want {
			t.Error(day, r.Base, err)
		}
	}
	if _, err := RatesOn(list, "2019-12-31"); err == nil {
		t.Error("there were no rates then")
	}
}

func TestChapter6(t *testing.T) {
	c, err := customers.Decode(file(t, "ch06/legacy/custmast.dat")[:64],
		mainframe.CP037)
	same(t, "1", fmt.Sprint(c.Meters, c.QuarterUse, err),
		"2 [6421 12842 19263 25684] <nil>")
	got, err := Records([]byte("\x00\x07\x00\x00ABC\x00\x04\x00\x00"))
	same(t, "3", fmt.Sprintf("%q %v", got, err), `["ABC" ""] <nil>`)
	for _, bad := range []string{"\x00\x03\x00\x00", "\x00\x09\x00\x00A",
		"\x00\x04\x00"} {
		if _, err := Records([]byte(bad)); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
}

func TestChapter15(t *testing.T) {
	// 1: without the first Store, the seniors' bills are the first
	// draft of Chapter 4.
	rate := decimal.Exact
	cents := decimal.Field{Digits: 9, Decimals: 2}
	bill := func(usage int64, first bool) int64 {
		low := min(usage, 5000)
		x := decimal.Add(rate("12"), decimal.Add(
			decimal.Mul(big.NewRat(low, 1), rate("0.0042")),
			decimal.Mul(big.NewRat(usage-low, 1), rate("0.0065"))))
		if first {
			n, _ := cents.Store(x)
			x = decimal.Cents(n)
		}
		n, _ := cents.Store(decimal.Mul(x, rate("0.85")))
		return n
	}
	wrong, without := 0, 0
	bills := strings.Fields(string(file(t,
		"ch04/legacy/night-bills.txt")))
	for i, r := range readings(t, "ch04/legacy/night-readings.txt") {
		if r.Rate != 'S' {
			continue
		}
		var old int64
		if _, err := fmt.Sscanf(bills[i][13:], "%d", &old); err != nil {
			t.Fatal(err)
		}
		if bill(billing.Usage(r), true) != old {
			wrong++
		}
		if bill(billing.Usage(r), false) != old {
			without++
		}
	}
	same(t, "1", fmt.Sprint(wrong, without), "0 71")

	fee := rate("0.015")
	ways := decimal.Percent(fee)
	// 2: half up, and always up.
	var both []int64
	for _, a := range []int64{2000, 5000, 10000, 1999, 300} {
		both = append(both, ways[1].Do(a), Up(a, fee))
	}
	same(t, "2", both, "[30 30 75 75 150 150 30 30 5 5]")
	same(t, "2", []int64{ways[1].Do(2001), Up(2001, fee)}, "[30 31]")

	// 3: two examples are never enough. Three can be.
	all := append(slices.Clone(ways), WholeDollars(fee)...)
	answers := func(a int64) (list [6]int64) {
		for i, w := range all {
			list[i] = w.Do(a)
		}
		return list
	}
	apart := func(amounts ...int64) bool {
		seen := map[string]bool{}
		for i := range all {
			key := ""
			for _, a := range amounts {
				key += fmt.Sprint(answers(a)[i], " ")
			}
			seen[key] = true
		}
		return len(seen) == len(all)
	}
	// Many amounts split the six ways in the same groups, so keep one
	// amount for each kind of split.
	splits := map[[6]int]int64{}
	for a := int64(1); a <= 100_000; a++ {
		list := answers(a)
		var split [6]int
		for i := range list {
			split[i] = slices.Index(list[:], list[i])
		}
		if _, ok := splits[split]; !ok {
			splits[split] = a
		}
	}
	for _, a := range splits {
		for _, b := range splits {
			if apart(a, b) {
				t.Error("two are enough:", a, b)
			}
		}
	}
	same(t, "3", apart(100, 300, 199), true)
	same(t, "3", fmt.Sprint(answers(100), answers(300), answers(199)),
		"[1 2 2 1 2 2] [4 5 4 4 5 4] [2 3 3 1 2 2]")

	// 4: a float in dollars, at 2%.
	first := func(f func(float64) float64, exact int) (n int64, all int) {
		w := decimal.Percent(rate("0.02"))[exact]
		for a := int64(1); a < 1_000_000; a++ {
			if int64(f(float64(a)/100*0.02*100)) != w.Do(a) {
				if all++; n == 0 {
					n = a
				}
			}
		}
		return n, all
	}
	n, k := first(math.Trunc, 0)
	same(t, "4", []any{n, k}, "[1450 354]")
	n, k = first(math.Round, 1)
	same(t, "4", []any{n, k}, "[725 354]")
}

func TestChapter16(t *testing.T) {
	for want, column := range map[string]string{
		"YYMMDD":     "261221 261222 261223 270104",
		"DDMMYY":     "211226 221226 231226 040127",
		"can't tell": "010203 020304",
	} {
		same(t, "1", Order(strings.Fields(column)), want)
	}
	same(t, "1", Order([]string{"990105"}), "YYMMDD")
	// 5: a contract from 2020 that runs for 30 years.
	end, err := dates.ReadYYMMDD("500301", dates.Pivot(50))
	same(t, "5", fmt.Sprint(end, err), "1950-03-01 <nil>")
	// 3: the six holidays of Tallow Creek's list, for 2027 to 2032.
	day := func(y, m, d int) dates.Day {
		n, err := dates.Of(y, m, d)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	hol := map[dates.Day]bool{}
	add := func(d dates.Day) {
		switch d.Weekday() {
		case 6:
			d--
		case 0:
			d++
		}
		hol[d] = true
	}
	nth := func(y, m, wd, n int) dates.Day {
		d := day(y, m, 1)
		for int(d.Weekday()) != wd {
			d++
		}
		return d + dates.Day(7*(n-1))
	}
	for y := 2027; y <= 2033; y++ {
		add(day(y, 1, 1))
		add(day(y, 7, 4))
		add(day(y, 12, 25))
		add(nth(y, 9, 1, 1))
		add(nth(y, 11, 4, 4))
		d := day(y, 5, 31)
		for d.Weekday() != 1 {
			d--
		}
		add(d)
	}
	list := dates.Calendar{Holidays: hol, Through: 9999}
	none := dates.Calendar{Holidays: map[dates.Day]bool{}, Through: 9999}
	n, total := 0, 0
	for d := day(2027, 1, 1); d <= day(2032, 12, 31); d++ {
		total++
		due, _ := none.Due(d)
		if open, _ := list.Open(due); !open {
			n++
		}
	}
	same(t, "3", []int{n, total}, "[68 2192]")
}

func TestChapter17(t *testing.T) {
	for _, c := range [][3]string{
		{"RUTH", "RUTH", "the same"},
		{"RUTH  ", "RUTH", "spaces at the end"},
		{"Ruth", "RUTH", "capitals"},
		{"ANDERSON-WRIGHT", "ANDERSON-WR", "cut off"},
		{"Ren\u00e9", "Rene\u0301", "stored differently"},
		{"", "RUTH", "something else"},
		{"SAM", "RUTH", "something else"},
	} {
		same(t, c[0]+"/"+c[1], Kind(c[0], c[1]), c[2])
	}
	names := map[string]bool{}
	err := customers.Each(bytes.NewReader(file(t,
		"ch06/legacy/custmast.dat")), mainframe.CP037,
		func(c customers.Customer) error {
			names[c.Business+fmt.Sprintf("%-18s%s", c.Last, c.First)] =
				true
			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
	var list []string
	for n := range names {
		list = append(list, strings.TrimSpace(n))
	}
	slices.Sort(list)
	same(t, "4", len(list), 38)
	same(t, "4", mainframeOrder(t, list), list)
	// These would move.
	list = []string{"4 SEASONS", "RENEE", "SMITH", "RENÉ", "de Vries"}
	slices.Sort(list)
	same(t, "4", list, "[4 SEASONS RENEE RENÉ SMITH de Vries]")
	same(t, "4", mainframeOrder(t, list),
		"[de Vries RENÉ RENEE SMITH 4 SEASONS]")
}

func mainframeOrder(t *testing.T, list []string) []string {
	t.Helper()
	list = slices.Clone(list)
	if err := text.SortMainframe(list, 30, mainframe.CP037); err != nil {
		t.Fatal(err)
	}
	return list
}

func TestChapter20(t *testing.T) {
	var r, c, out, cut bytes.Buffer
	if err := speed.Make(string(file(t,
		"ch04/legacy/night-readings.txt")), 2000, &r, &c); err != nil {
		t.Fatal(err)
	}
	// 3: every second reading only, so half of the customers have none.
	var half []string
	for i, line := range strings.Fields(r.String()) {
		if i%2 == 0 {
			half = append(half, line)
		}
	}
	in, people := strings.Join(half, "\n"), c.String()
	if err := speed.Merge(strings.NewReader(in),
		strings.NewReader(people), &out); err != nil {
		t.Fatal(err)
	}
	same(t, "3", strings.Count(out.String(), "\n"), 1000)
	// 4: the same as Buffered, but nobody calls Flush.
	w := bufio.NewWriterSize(&cut, 64*1024)
	if err := speed.Merge(&r, strings.NewReader(people), w); err !=
		nil {
		t.Fatal(err)
	}
	same(t, "4", 2000-strings.Count(cut.String(), "\n"), 690)
}

func TestChapter22(t *testing.T) {
	c, err := customers.Decode(file(t, "ch06/legacy/custmast.dat")[:64],
		mainframe.CP037)
	if err != nil {
		t.Fatal(err)
	}
	line, err := json.Marshal(c)
	same(t, "4", fmt.Sprint(len(line), err), "159 <nil>")
}

func TestChapter24(t *testing.T) {
	nights, err := capstone.Load("../ch24/legacy")
	if err != nil {
		t.Fatal(err)
	}
	// 1: the cap for estimates is one cent too high.
	seen := ""
	for i, s := range nights {
		rates := capstone.RatesOn(s.Day)
		rates.EstimateCap++
		res, err := capstone.Try(s, capstone.Bills(rates))
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Problems) > 0 {
			seen = fmt.Sprint(i+1, " ", s.Day, " ", res.Problems)
			break
		}
	}
	same(t, "1", seen,
		"3 2027-03-03 [0040220: was 25000, is 25001]")

	// 2: one bill for two months, or two bills.
	april := capstone.RatesOn("2027-04-15")
	amount := func(gallons int64) int64 {
		return april.Amount(billcalc.Reading{Rate: 'R',
			Current: gallons})
	}
	best, worst := int64(0), int64(0)
	for a := int64(0); a <= 20_000; a += 50 {
		for b := int64(0); b <= 20_000; b += 50 {
			more := amount(a+b) - amount(a) - amount(b)
			best, worst = min(best, more), max(worst, more)
		}
	}
	same(t, "2", []int64{best, worst, amount(4000) * 2, amount(8000),
		amount(7000) * 2, amount(14000)},
		"[-1240 11 6000 5510 9640 9650]")

	// 3: 40 readings are missing, and the new program is refused.
	s := nights[0]
	dir := t.TempDir()
	lines := slices.Clone(s.Readings)
	for i := range 40 {
		lines[i] = lines[i][:14] + "      A"
	}
	if err := os.WriteFile(filepath.Join(dir, "READINGS"),
		[]byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	n := capstone.Chain(dir, s.Day, capstone.Replay("BILLS", s.Bills),
		capstone.Replay("REPORT", s.Report))
	n.Steps[0].Use, n.Steps[1].Use = night.New, night.New
	err = n.Run(context.Background(), s.Day)
	log, err2 := night.ReadLog(dir)
	if err := errors.Join(err, err2); err != nil {
		t.Fatal(err)
	}
	same(t, "3", log.Steps[0].Note, "old, because the new one failed: "+
		"BILLS has 60 records, and it should have 90 to 110")
}
