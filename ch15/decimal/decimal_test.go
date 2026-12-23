package decimal

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/djersoft/rewrite-without-ruin/ch03/billcalc"
	"github.com/djersoft/rewrite-without-ruin/ch04/billing"
)

func lines(t *testing.T, name string) []string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func number(t *testing.T, s string) int64 {
	t.Helper()
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// old runs one case the way that ROUNDS.cbl does, and writes it in the
// same layout.
func old(amount, rate, days int64) string {
	signed := Field{Digits: 7, Decimals: 2, Signed: true}
	put := func(f Field, x *big.Rat) int64 {
		n, _ := f.Store(x)
		return n
	}
	up, even := signed, signed
	up.Rounding, even.Rounding = HalfUp, HalfEven
	x := Mul(Cents(amount), big.NewRat(rate, 10_000))
	n, thirty := big.NewRat(days, 1), big.NewRat(30, 1)
	daily := put(signed, Div(Cents(amount), thirty))
	return fmt.Sprintf("%+08d%+08d%+08d%07d%04d%+08d%+08d",
		put(signed, x), put(up, x), put(even, x),
		put(Field{Digits: 7, Decimals: 2}, x),
		put(Field{Digits: 4, Decimals: 2}, x),
		put(signed, Div(Mul(Cents(amount), n), thirty)),
		put(signed, Mul(Cents(daily), n)))
}

// Every result has to be the same as the real COBOL program's.
func TestMatchesCOBOL(t *testing.T) {
	in, want := lines(t, "../legacy/cases.txt"),
		lines(t, "../legacy/results.txt")
	if len(in) != len(want) || len(in) < 5000 {
		t.Fatalf("%d cases and %d results", len(in), len(want))
	}
	wrong := 0
	orders := 0
	for i, c := range in {
		got := old(number(t, c[:8]), number(t, c[8:13]),
			number(t, c[13:15]))
		// COBOL can have a minus sign on a zero.
		w := strings.ReplaceAll(want[i], "-0000000", "+0000000")
		if got != w {
			if wrong++; wrong < 6 {
				t.Errorf("%s:\ngot  %s\nwant %s", c, got, w)
			}
		}
		if w[35:43] != w[43:51] {
			orders++
		}
	}
	if wrong != 0 || orders != 4982 {
		t.Error(wrong, "wrong;", orders, "depend on the order")
	}
}

func TestStore(t *testing.T) {
	money := Field{Digits: 7, Decimals: 2, Signed: true}
	for _, c := range []struct {
		in      string
		f       Field
		r       Rounding
		want    int64
		damaged bool
	}{
		{"1.999", money, Drop, 199, false},
		{"-1.999", money, Drop, -199, false},
		{"0.125", money, HalfUp, 13, false},
		{"-0.125", money, HalfUp, -13, false},
		{"0.125", money, HalfEven, 12, false},
		{"0.135", money, HalfEven, 14, false},
		{"-5", Field{Digits: 4, Decimals: 2}, Drop, 500, true},
		{"123.45", Field{Digits: 4, Decimals: 2}, Drop, 2345, true},
	} {
		c.f.Rounding = c.r
		got, damaged := c.f.Store(Exact(c.in))
		if got != c.want || damaged != c.damaged {
			t.Errorf("%s, %v: %d %v", c.in, c.r, got, damaged)
		}
	}
}

// 1.5% of every amount from one cent to $10,000, in several ways,
// compared with the policy: exact, and half a cent goes up.
func TestWays(t *testing.T) {
	const top = 1_000_000
	different := map[string]int{
		"drop": 500_000, "half to even": 2500, "Sprintf": 3696,
		"math.Round, dollars": 1015, "math.Round, cents": 0,
	}
	ways := map[string]func(cents int64) int64{
		"drop": func(c int64) int64 { return c * 15 / 1000 },
		"half to even": func(c int64) int64 {
			q, rest := c*15/1000, c*15%1000
			if rest > 500 || rest == 500 && q%2 == 1 {
				q++
			}
			return q
		},
		"math.Round, dollars": func(c int64) int64 {
			fee := float64(c) / 100 * 0.015
			return int64(math.Round(fee * 100))
		},
		"math.Round, cents": func(c int64) int64 {
			return int64(math.Round(float64(c) * 0.015))
		},
		"Sprintf": func(c int64) int64 {
			s := fmt.Sprintf("%.2f", float64(c)/100*0.015)
			n, _ := strconv.ParseInt(strings.Replace(s, ".", "", 1),
				10, 64)
			return n
		},
	}
	for name, way := range ways {
		n := 0
		for c := int64(1); c <= top; c++ {
			if way(c) != (c*15+500)/1000 {
				n++
			}
		}
		if n != different[name] {
			t.Error(name, n)
		}
	}
	// $11.00 at 1.5% is 16.5 cents, and $1.00 is 1.5 cents.
	if a, b := ways["math.Round, dollars"](1100),
		ways["Sprintf"](100); a != 16 || b != 1 {
		t.Error(a, b)
	}
}

// Working in cents with a float goes well for 1.5%. For how many of the
// rates from 0.01% to 20% does it, for amounts up to $1,000?
func TestFloatRates(t *testing.T) {
	bad := 0
	for rate := 1; rate <= 2000; rate++ {
		for c := 1; c <= 100_000; c++ {
			f := float64(c) * (float64(rate) / 10_000)
			if int(math.Round(f)) != (c*rate+5000)/10_000 {
				bad++
				break
			}
		}
	}
	if bad != 250 {
		t.Error(bad)
	}
}

// The old program keeps only so many digits in the middle of a sum.
func TestThirds(t *testing.T) {
	want := lines(t, "../legacy/thirds.txt")
	money := Field{Digits: 7, Decimals: 2, Signed: true}
	three := Exact("3")
	n, _ := money.Store(Mul(Div(Exact("100"), three), three))
	if n != 10000 || strings.TrimSpace(want[0]) != "99.99" ||
		strings.TrimSpace(want[1]) != "100.00" {
		t.Errorf("%d %q", n, want)
	}
	// Put a field in the middle, and it's the same as the old one.
	middle := Field{Digits: 18, Decimals: 12, Signed: true}
	m, _ := middle.Store(Div(Exact("100"), three))
	n, _ = money.Store(Mul(big.NewRat(m, 1e12), three))
	if n != 9999 {
		t.Error(n)
	}
}

// How many examples does it take to tell the ways apart?
func TestFit(t *testing.T) {
	ways := Percent(Exact("0.015"))
	half := ways[1].Do
	examples := func(amounts ...int64) (es []Example) {
		for _, a := range amounts {
			es = append(es, Example{a, half(a)})
		}
		return es
	}
	for _, c := range []struct {
		amounts []int64
		want    string
	}{
		{[]int64{2000, 5000, 10000}, "drop, half up, half to even"},
		{[]int64{2000, 5000, 10000, 1999}, "half up, half to even"},
		{[]int64{300}, "half up"},
	} {
		got := strings.Join(Fit(ways, examples(c.amounts...)), ", ")
		if got != c.want {
			t.Errorf("%v: %s", c.amounts, got)
		}
	}
	if got := Fit(ways, []Example{{300, 7}}); got != nil {
		t.Error(got)
	}
}

// The 2,000 bills from Chapter 4: what the dropped fractions come to.
func TestDroppedFractions(t *testing.T) {
	rates := billing.Current()
	dropped, total := new(big.Rat), int64(0)
	differ := 0
	money := Field{Digits: 9, Decimals: 2, Rounding: HalfUp}
	for _, line := range lines(t,
		"../../ch04/legacy/night-readings.txt") {
		r, err := billcalc.ParseReading(line)
		if err != nil {
			t.Fatal(err)
		}
		if r.Rate != 'R' || r.Source == 'E' {
			continue
		}
		usage := billing.Usage(r)
		low := min(usage, 5000)
		exact := Add(Exact("12"), Add(
			Mul(big.NewRat(low, 1), Exact("0.0042")),
			Mul(big.NewRat(usage-low, 1), Exact("0.0065"))))
		bill := rates.Amount(r)
		total++
		dropped.Add(dropped, new(big.Rat).Sub(exact, Cents(bill)))
		if n, _ := money.Store(exact); n != bill {
			differ++
		}
	}
	if total != 1513 || dropped.FloatString(2) != "7.14" ||
		differ != 745 {
		t.Error(total, dropped.FloatString(4), differ)
	}
}

// The share of the votes, and the 5% that a party needs.
func TestThreshold(t *testing.T) {
	const votes, all = 74_014, 1_487_909
	share := big.NewRat(votes*100, all)
	n, _ := Field{Digits: 4, Decimals: 1, Rounding: HalfUp}.Store(share)
	if n != 50 {
		t.Errorf("printed as %d", n)
	}
	if votes*100 >= 5*all {
		t.Error("it's in")
	}
	if s := share.FloatString(2); s != "4.97" {
		t.Error(s)
	}
}
