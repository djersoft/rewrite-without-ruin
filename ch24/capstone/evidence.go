package capstone

import (
	"fmt"
	"strconv"
	"time"

	"github.com/djersoft/rewrite-without-ruin/ch11/nightly"
)

// Result is what we know after comparing one night.
type Result struct {
	Day       string
	Same      int
	Hydrants  int
	NoReading int
	Explained int64    // cents, for those two
	Problems  []string // whatever nobody has explained
}

// Compare looks at one night's files. The billing manager has agreed
// to two differences: hydrants cost nothing, and without a reading,
// there's no bill. Everything else is a problem.
func Compare(day string, readings, old, new []string) (Result, error) {
	res := Result{Day: day}
	n, err := nightly.Compare(old, new, account, cents)
	if err != nil {
		return res, err
	}
	res.Same = n.Same
	kind := map[string]string{}
	for _, r := range readings {
		switch {
		case r[7] == 'F':
			kind[account(r)] = "hydrant"
		case r[14:20] == "      ":
			kind[account(r)] = "no reading"
		}
	}
	was, is := byAccount(old), byAccount(new)
	problem := func(format string, a ...any) {
		res.Problems = append(res.Problems, fmt.Sprintf(format, a...))
	}
	for _, a := range n.Changed {
		if kind[a] == "hydrant" && is[a] == 0 {
			res.Hydrants++
			res.Explained += was[a]
			continue
		}
		problem("%s: was %d, is %d", a, was[a], is[a])
	}
	for _, a := range n.OnlyOld {
		if kind[a] == "no reading" {
			res.NoReading++
			res.Explained += was[a]
			continue
		}
		problem("%s: no new bill", a)
	}
	for _, a := range append(n.OnlyNew, n.Twice...) {
		problem("%s: a bill too many", a)
	}
	// If we've really explained everything, then the money adds up.
	off := n.OldTotal - n.NewTotal - res.Explained
	if off != 0 && len(res.Problems) == 0 {
		problem("the total is off by %d cents", off)
	}
	return res, nil
}

// Ready says whether we may switch: enough good nights in a row, and
// the end of a month among them. Begin the list again after a fix.
func Ready(nights []Result, need int) bool {
	inARow, monthEnd := 0, false
	for _, n := range nights {
		if len(n.Problems) > 0 {
			inARow, monthEnd = 0, false
			continue
		}
		inARow++
		d, err := time.Parse("2006-01-02", n.Day)
		if err == nil && d.AddDate(0, 0, 1).Day() == 1 {
			monthEnd = true
		}
	}
	return inARow >= need && monthEnd
}

func account(line string) string { return line[:7] }

func cents(line string) (int64, error) {
	if len(line) != 22 {
		return 0, fmt.Errorf("a bill with %d characters", len(line))
	}
	return strconv.ParseInt(line[13:], 10, 64)
}

func byAccount(bills []string) map[string]int64 {
	m := map[string]int64{}
	for _, b := range bills {
		m[account(b)], _ = cents(b) // nightly has checked them
	}
	return m
}
