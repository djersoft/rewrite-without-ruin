// Package solutions has the answers to those exercises that ask for
// code or for a number. Appendix D explains them.
package solutions

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"

	"github.com/djersoft/rewrite-without-ruin/ch02/decide"
	"github.com/djersoft/rewrite-without-ruin/ch03/billcalc"
	"github.com/djersoft/rewrite-without-ruin/ch04/billing"
	"github.com/djersoft/rewrite-without-ruin/ch15/decimal"
)

// Saved is Chapter 2, exercise 1: how much better off we are after so
// many years than if we'd left the old system alone.
func Saved(p decide.Plan, oldYearly, years int64) int64 {
	building := min(years, p.BuildYears)
	change := p.BuildCost + oldYearly*building +
		p.YearlyCost*(years-building)
	return oldYearly*years - change
}

// BreakEven is exercise 2: the old system gets more expensive by pct
// percent every year.
func BreakEven(p decide.Plan, oldYearly, pct, horizon int64) (int64,
	bool) {
	leave, change := int64(0), p.BuildCost
	for y := int64(1); y <= horizon; y++ {
		leave += oldYearly
		if y <= p.BuildYears {
			change += oldYearly
		} else {
			change += p.YearlyCost
		}
		if y > p.BuildYears && change <= leave {
			return y, true
		}
		oldYearly += oldYearly * pct / 100
	}
	return 0, false
}

// Step is exercise 3: one small project after the other.
type Step struct {
	Cost, Years int64
	Saves       int64 // each year, once it's done
}

// Balance says where we are at the end of each year. Below zero, we've
// spent more than we've saved.
func Balance(steps []Step, years int) []int64 {
	var list []int64
	var balance, saving int64
	for _, s := range steps {
		for y := int64(0); y < s.Years; y++ {
			balance += saving - s.Cost/s.Years
			list = append(list, balance)
		}
		saving += s.Saves
	}
	for len(list) < years {
		balance += saving
		list = append(list, balance)
	}
	return list
}

// Thru is Chapter 3, exercise 1: the paragraphs that PERFORM from THRU
// to runs.
func Thru(all []string, from, to string) ([]string, error) {
	a, b := slices.Index(all, from), slices.Index(all, to)
	switch {
	case a < 0 || b < 0:
		return nil, fmt.Errorf("%s or %s isn't in the program", from, to)
	case b < a:
		return nil, fmt.Errorf("%s comes before %s: ask somebody", to,
			from)
	}
	return all[a : b+1], nil
}

// Seen is Chapter 3, exercise 2.
type Seen struct {
	Times             int
	Smallest, Largest int64 // meter readings
}

func Codes(readings []billcalc.Reading) map[string]Seen {
	codes := map[string]Seen{}
	for _, r := range readings {
		s, ok := codes[string(r.Rate)]
		if !ok {
			s.Smallest = r.Current
		}
		s.Times++
		s.Smallest = min(s.Smallest, r.Current)
		s.Largest = max(s.Largest, r.Current)
		codes[string(r.Rate)] = s
	}
	return codes
}

// Dated is Chapter 5, exercise 3: rates, and the first day they're for.
type Dated struct {
	From  string // 2027-04-01
	Rates billing.Rates
}

// RatesOn finds the rates for a day. The list has to be sorted.
func RatesOn(list []Dated, day string) (billing.Rates, error) {
	for i := len(list) - 1; i >= 0; i-- {
		if day >= list[i].From {
			return list[i].Rates, nil
		}
	}
	return billing.Rates{}, fmt.Errorf("there are no rates for %s", day)
}

// Up is Chapter 15, exercise 2: any fraction makes it one cent more.
func Up(amount int64, rate *big.Rat) int64 {
	x := decimal.Mul(big.NewRat(amount, 1), rate)
	whole, rest := new(big.Int).QuoRem(x.Num(), x.Denom(), new(big.Int))
	if rest.Sign() > 0 {
		whole.Add(whole, big.NewInt(1))
	}
	return whole.Int64()
}

// WholeDollars is exercise 3: the usual ways, but the cents of the
// amount are dropped first.
func WholeDollars(rate *big.Rat) []decimal.Way {
	var ways []decimal.Way
	for _, w := range decimal.Percent(rate) {
		ways = append(ways, decimal.Way{
			Name: "whole dollars, " + w.Name,
			Do:   func(a int64) int64 { return w.Do(a / 100 * 100) },
		})
	}
	return ways
}

// Order is Chapter 16, exercise 1: is this column of dates YYMMDD or
// DDMMYY? Both orders have the month in the middle. But most files are
// about a few years and many days, so the end that changes less is
// probably the year.
func Order(column []string) string {
	first, last := map[string]bool{}, map[string]bool{}
	yearFirst, yearLast := true, true
	isDay := func(s string) bool { return s >= "01" && s <= "31" }
	for _, s := range column {
		first[s[:2]], last[s[4:]] = true, true
		yearFirst = yearFirst && isDay(s[4:])
		yearLast = yearLast && isDay(s[:2])
	}
	switch {
	case yearFirst && (!yearLast || len(first) < len(last)):
		return "YYMMDD"
	case yearLast && (!yearFirst || len(last) < len(first)):
		return "DDMMYY"
	}
	return "can't tell"
}

// Kind is Chapter 17, exercise 2: what sort of difference is this?
func Kind(a, b string) string {
	x, y := strings.TrimRight(a, " "), strings.TrimRight(b, " ")
	switch {
	case a == b:
		return "the same"
	case x == y:
		return "spaces at the end"
	case norm.NFC.String(x) == norm.NFC.String(y):
		return "stored differently"
	case strings.EqualFold(x, y):
		return "capitals"
	case x != "" && y != "" &&
		(strings.HasPrefix(x, y) || strings.HasPrefix(y, x)):
		return "cut off"
	}
	return "something else"
}

// Records is Chapter 6, exercise 3: each record starts with four bytes,
// and the first two say how long it is, including those four.
func Records(file []byte) ([][]byte, error) {
	var records [][]byte
	for at := 0; at < len(file); {
		rest := file[at:]
		if len(rest) < 4 {
			return nil, errors.New("the file ends too early")
		}
		n := int(rest[0])<<8 | int(rest[1])
		if n < 4 || n > len(rest) {
			return nil, fmt.Errorf("byte %d: a record can't have a"+
				" length of %d", at+1, n)
		}
		records = append(records, rest[4:n])
		at += n
	}
	return records, nil
}
