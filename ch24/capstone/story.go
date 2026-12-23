package capstone

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/djersoft/rewrite-without-ruin/ch04/billing"
	"github.com/djersoft/rewrite-without-ruin/ch14/night"
)

// Saved is one night that we've kept: what went in, and what the old
// programs made of it.
type Saved struct {
	Day                     string
	Readings, Bills, Report []string
}

// Load reads the nights that legacy/run.sh made.
func Load(dir string) ([]Saved, error) {
	var nights []Saved
	at := map[string]int{}
	for _, name := range []string{"readings.txt", "bills.txt",
		"reports.txt"} {
		lines, err := read(dir, name)
		if err != nil {
			return nil, err
		}
		i := -1
		for _, line := range lines {
			if day, ok := strings.CutPrefix(line, "="); ok {
				if name == "readings.txt" {
					at[day] = len(nights)
					nights = append(nights, Saved{Day: day})
				}
				i, ok = at[day]
				if !ok {
					return nil, fmt.Errorf("%s: %s?", name, day)
				}
				continue
			}
			if i < 0 {
				return nil, fmt.Errorf("%s doesn't begin with a day",
					name)
			}
			n := &nights[i]
			switch name {
			case "readings.txt":
				n.Readings = append(n.Readings, line)
			case "bills.txt":
				n.Bills = append(n.Bills, line)
			default:
				n.Report = append(n.Report, line)
			}
		}
	}
	return nights, nil
}

// Try runs a new program on a night that we've kept, and compares the
// bills. If the program fails, that's a problem like any other.
func Try(s Saved, p night.Program) (Result, error) {
	dir, err := os.MkdirTemp("", "night-")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(dir)
	if err := write(dir, "READINGS", s.Readings); err != nil {
		return Result{}, err
	}
	if err := p(context.Background(), dir); err != nil {
		return Result{Day: s.Day, Problems: []string{err.Error()}}, nil
	}
	bills, err := read(dir, "BILLS")
	if err != nil {
		return Result{}, err
	}
	return Compare(s.Day, s.Readings, s.Bills, bills)
}

// Story tells what happened between March and May.
func Story(w io.Writer, nights []Saved) error {
	versions := []struct {
		name string
		bill func(day string) night.Program
	}{
		{"the program from Chapter 14",
			func(string) night.Program { return night.NewBills }},
		{"puts readings aside",
			func(string) night.Program {
				return Bills(billing.Current())
			}},
		{"knows the April rates",
			func(day string) night.Program {
				return Bills(RatesOn(day))
			}},
	}
	first := 0 // the first night that counts for this version
	for i, v := range versions {
		fmt.Fprintf(w, "Version %d: %s\n", i+1, v.name)
		var counted []Result
		for j, s := range nights {
			res, err := Try(s, v.bill(s.Day))
			if err != nil {
				return err
			}
			if j >= first {
				counted = append(counted, res)
			}
			if n := len(res.Problems); n > 0 {
				fmt.Fprintf(w, "  %s: %d problems, the first one is\n"+
					"    %s\n", s.Day, n, res.Problems[0])
				first = j + 1
				break
			}
			if Ready(counted, 30) {
				fmt.Fprintf(w, "  %s: ready, after %d good nights\n",
					s.Day, len(counted))
				total(w, nights[:j+1], counted)
				break
			}
		}
	}
	return nil
}

func total(w io.Writer, nights []Saved, counted []Result) {
	var t Result
	for _, r := range counted {
		t.Same += r.Same
		t.Hydrants += r.Hydrants
		t.NoReading += r.NoReading
		t.Explained += r.Explained
	}
	fmt.Fprintf(w, "    the same %d, hydrants %d, no reading %d\n",
		t.Same, t.Hydrants, t.NoReading)
	fmt.Fprintf(w, "    the old bills for those come to $%d.%02d\n",
		t.Explained/100, t.Explained%100)
}

// Replay stands in for an old program, and writes what the real one
// wrote on that night.
func Replay(name string, lines []string) night.Program {
	return func(_ context.Context, dir string) error {
		return write(filepath.Clean(dir), name, lines)
	}
}
