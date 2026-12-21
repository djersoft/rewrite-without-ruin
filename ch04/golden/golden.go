// Package golden compares a new program's output with output saved from
// the old one, and describes the differences so that a person can use
// them.
package golden

import (
	"fmt"
	"regexp"
	"strings"
)

// Field is one column of a fixed-width record.
type Field struct {
	Name     string
	From, To int
}

// Diff is one field that isn't the same.
type Diff struct {
	Line  int    // counting from 1
	Key   string // the first field of the record
	Field string
	Want  string // what the old system produced
	Got   string // what the new one produced
}

func (d Diff) String() string {
	return fmt.Sprintf("line %d, %s: %s was %s, now %s",
		d.Line, d.Key, d.Field, d.Want, d.Got)
}

// Compare checks two sets of records, line by line and field by field.
// The records must be in the same order.
func Compare(want, got []string, layout []Field) ([]Diff, error) {
	if len(want) != len(got) {
		return nil, fmt.Errorf("old has %d records, new has %d",
			len(want), len(got))
	}
	width := layout[len(layout)-1].To
	var diffs []Diff
	for i := range want {
		if len(want[i]) != width || len(got[i]) != width {
			return nil, fmt.Errorf("line %d: %d and %d wide, want %d",
				i+1, len(want[i]), len(got[i]), width)
		}
		for _, f := range layout {
			w, g := want[i][f.From:f.To], got[i][f.From:f.To]
			if w != g {
				key := want[i][layout[0].From:layout[0].To]
				diffs = append(diffs, Diff{i + 1, key, f.Name, w, g})
			}
		}
	}
	return diffs, nil
}

// Group counts the differences by whatever label says about them.
func Group(diffs []Diff, label func(Diff) string) map[string]int {
	counts := map[string]int{}
	for _, d := range diffs {
		counts[label(d)]++
	}
	return counts
}

// Approved is a difference that somebody has agreed to.
type Approved struct {
	Label string // which group it applies to
	Field string
	Got   string // the only new value that's allowed
	Why   string // who agreed, when and why
}

// Unexplained returns the differences that nobody has approved.
func Unexplained(diffs []Diff, label func(Diff) string,
	approved []Approved) []Diff {
	var out []Diff
next:
	for _, d := range diffs {
		for _, a := range approved {
			if a.Label == label(d) && a.Field == d.Field &&
				a.Got == d.Got {
				continue next
			}
		}
		out = append(out, d)
	}
	return out
}

var runTime = regexp.MustCompile(
	`RUN \d{4}/\d{2}/\d{2} \d{2}/\d{2}/\d{2}`)

// MaskRunTime replaces the date and time in a report's first line,
// because they're different on every run. It leaves the rest alone.
func MaskRunTime(report string) string {
	first, rest, _ := strings.Cut(report, "\n")
	return runTime.ReplaceAllString(first, "RUN (date and time)") +
		"\n" + rest
}
