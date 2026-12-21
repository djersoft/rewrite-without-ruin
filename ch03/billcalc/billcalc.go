// Package billcalc is a line-by-line copy of BILLCALC.cbl that also
// records which rules produced each bill. It's for understanding the
// old program, not for replacing it.
package billcalc

import (
	"fmt"
	"strconv"
)

// Reading is one record from the READINGS file.
type Reading struct {
	Account  int64
	Rate     byte
	Previous int64
	Current  int64
	Source   byte // A is an actual reading, E is an estimate
}

// ParseReading splits a 21-character record into its fields.
func ParseReading(line string) (Reading, error) {
	if len(line) != 21 {
		return Reading{}, fmt.Errorf("got %d characters, want 21",
			len(line))
	}
	r := Reading{Rate: line[7], Source: line[20]}
	for _, f := range []struct {
		name string
		text string
		to   *int64
	}{
		{"account", line[0:7], &r.Account},
		{"previous", line[8:14], &r.Previous},
		{"current", line[14:20], &r.Current},
	} {
		n, err := strconv.ParseUint(f.text, 10, 63)
		if err != nil {
			return Reading{}, fmt.Errorf("%s: %w", f.name, err)
		}
		*f.to = int64(n)
	}
	return r, nil
}

// Rule names one path through the old program.
type Rule string

const (
	Rollover    Rule = "meter rolled over"
	Residential Rule = "residential"
	SecondTier  Rule = "over 5,000 gallons"
	Commercial  Rule = "commercial"
	Senior      Rule = "senior discount"
	UnknownRate Rule = "unknown rate code"
	Contract    Rule = "1994 contract"
	EstimateCap Rule = "estimate capped"
)

// Bill is one line of output, with the rules that led to it.
type Bill struct {
	Account int64
	Usage   int64 // gallons
	Amount  int64 // cents
	Rules   []Rule
}

// Program holds what the COBOL program keeps in WORKING-STORAGE. The
// amount is here, and not inside Bill, because the old program doesn't
// clear it between customers.
type Program struct {
	amount int64
}

// Bill does what 2000-BILL-ONE does for one reading.
func (p *Program) Bill(r Reading) Bill {
	b := Bill{Account: r.Account}
	fired := func(rule Rule) { b.Rules = append(b.Rules, rule) }

	// 3000-USAGE
	b.Usage = r.Current - r.Previous
	if r.Current < r.Previous {
		b.Usage += 1_000_000
		fired(Rollover)
	}

	// 4000-CHARGE
	switch r.Rate {
	case 'R':
		p.residential(b.Usage, fired)
	case 'C':
		p.amount = 2500 + b.Usage*37/100
		fired(Commercial)
	case 'S':
		p.residential(b.Usage, fired)
		p.amount = p.amount * 85 / 100
		fired(Senior)
	default:
		// The old program does nothing here, so the amount is still
		// the previous customer's.
		fired(UnknownRate)
	}

	// 5000-SPECIAL
	if r.Account == 41877 {
		p.amount = 12000
		fired(Contract)
	}
	if r.Source == 'E' && p.amount > 25000 {
		p.amount = 25000
		fired(EstimateCap)
	}

	b.Amount = p.amount
	return b
}

// residential is 4100-RESIDENTIAL.
func (p *Program) residential(usage int64, fired func(Rule)) {
	fired(Residential)
	if usage > 5000 {
		p.amount = 1200 + 2100 + (usage-5000)*65/100
		fired(SecondTier)
		return
	}
	p.amount = 1200 + usage*42/100
}

// Count says how many bills each rule had a hand in.
func Count(bills []Bill) map[Rule]int {
	counts := map[Rule]int{}
	for _, b := range bills {
		for _, r := range b.Rules {
			counts[r]++
		}
	}
	return counts
}
