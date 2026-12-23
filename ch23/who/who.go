// Package who keeps track of who knows what about the old system, and
// warns you before the last one leaves.
package who

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

// Topic is something that somebody has to know.
type Topic struct {
	Name    string
	People  []string // who could explain it tomorrow morning
	Written string   // where it's written down, or ""
}

// Read reads one topic from each line:
//
//	hydrant bills | Ruth, Sam | quirks.go
func Read(in io.Reader) ([]Topic, error) {
	var topics []Topic
	s := bufio.NewScanner(in)
	for n := 1; s.Scan(); n++ {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) != 3 {
			return nil, fmt.Errorf("line %d: it needs three parts", n)
		}
		t := Topic{Name: strings.TrimSpace(parts[0]),
			Written: strings.TrimSpace(parts[2])}
		for _, p := range strings.Split(parts[1], ",") {
			if p = strings.TrimSpace(p); p != "" {
				t.People = append(t.People, p)
			}
		}
		topics = append(topics, t)
	}
	return topics, s.Err()
}

// Worry is a topic that could get lost.
type Worry struct {
	Topic string
	Why   string
	level int
}

// Worries lists what could get lost, with the worst first. Leaving says
// when somebody's last day is.
func Worries(topics []Topic, leaving map[string]time.Time) []Worry {
	var list []Worry
	for _, t := range topics {
		var stay, gone []string
		for _, p := range t.People {
			if last, ok := leaving[p]; ok {
				gone = append(gone, p+" leaves on "+
					last.Format("January 2"))
			} else {
				stay = append(stay, p)
			}
		}
		w := Worry{Topic: t.Name}
		switch {
		case len(t.People) == 0:
			w.level, w.Why = 6, "nobody knows"
		case len(stay) == 0:
			w.level, w.Why = 4, strings.Join(gone, ", ")
		case len(stay) == 1:
			w.level, w.Why = 2, "only "+stay[0]
		case t.Written == "":
			w.level, w.Why = 1, "known, but not written down"
		default:
			continue
		}
		if w.level > 1 && t.Written == "" {
			w.level++
			w.Why += ", and it isn't written down"
		}
		list = append(list, w)
	}
	slices.SortStableFunc(list, func(a, b Worry) int {
		return b.level - a.level
	})
	return list
}
