// Package capstone puts the pieces of this book together, and runs
// Tallow Creek's nightly billing for three months.
package capstone

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/djersoft/rewrite-without-ruin/ch03/billcalc"
	"github.com/djersoft/rewrite-without-ruin/ch04/billing"
	"github.com/djersoft/rewrite-without-ruin/ch14/night"
)

// RatesOn returns the rates for the night of this day, which is
// written as 2027-04-01.
func RatesOn(day string) billing.Rates {
	r := billing.Current()
	if day >= "2027-04-01" {
		r.Base, r.LowPer100, r.HighPer100 = 1240, 44, 69
		r.CommercialBase, r.CommercialPer100 = 2600, 39
	}
	return r
}

// Bills works out the bills for one night. If it can't use a reading,
// it puts it aside for the office, and goes on with the next one.
func Bills(rates billing.Rates) night.Program {
	return func(_ context.Context, dir string) error {
		good, aside, err := sortOut(dir)
		if err != nil {
			return err
		}
		return errors.Join(
			write(dir, "BILLS", billing.Records(good, rates.Amount)),
			write(dir, "ASIDE", aside))
	}
}

// sortOut separates the readings that we can use from the others.
func sortOut(dir string) (good []billcalc.Reading, aside []string,
	err error) {
	lines, err := read(dir, "READINGS")
	if err != nil {
		return nil, nil, err
	}
	for i, line := range lines {
		if len(line) == 21 && line[14:20] == "      " {
			aside = append(aside, line[:7]+" no reading")
			continue
		}
		r, err := billcalc.ParseReading(line)
		if err != nil {
			return nil, nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		good = append(good, r)
	}
	return good, aside, nil
}

// WithAside lets an old program stand in for the new one. The old one
// doesn't know about the list for the office, so we make it here.
func WithAside(old night.Program) night.Program {
	return func(ctx context.Context, dir string) error {
		if err := old(ctx, dir); err != nil {
			return err
		}
		_, aside, err := sortOut(dir)
		if err != nil {
			return err
		}
		return write(dir, "ASIDE", aside)
	}
}

// Chain is the whole night. With 100 meters, there should be about 100
// bills.
func Chain(dir, day string, oldBills, oldReport night.Program,
) *night.Night {
	return &night.Night{Dir: dir, Steps: []night.Step{
		{
			Name: "bills", In: []string{"READINGS"},
			Out: []string{"BILLS", "ASIDE"},
			Old: WithAside(oldBills), New: Bills(RatesOn(day)),
			Check: night.Records("BILLS", 90, 110),
		},
		{
			Name: "report", In: []string{"BILLS"},
			Out: []string{"REPORT"},
			Old: oldReport, New: night.NewReport,
			Check: night.Records("REPORT", 92, 112),
		},
	}}
}

func read(dir, name string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, nil
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"),
		"\n"), nil
}

func write(dir, name string, lines []string) error {
	text := strings.Join(lines, "\n")
	if text != "" {
		text += "\n"
	}
	return os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644)
}
