// Package nightly compares the files that two programs made on the same
// night.
package nightly

import "fmt"

// Night is the result of comparing one night's files.
type Night struct {
	Same             int
	Changed          []string // the keys, in the old file's order
	OnlyOld, OnlyNew []string
	Twice            []string // more than once in the new file
	OldTotal         int64    // cents
	NewTotal         int64
}

// Compare matches the records by key, not by line number. So one
// missing record counts as one.
func Compare(old, new []string, key func(string) string,
	amount func(string) (int64, error)) (Night, error) {
	var n Night
	found := map[string]string{}
	for _, line := range new {
		cents, err := amount(line)
		if err != nil {
			return n, fmt.Errorf("new file: %w", err)
		}
		n.NewTotal += cents
		if _, ok := found[key(line)]; ok {
			n.Twice = append(n.Twice, key(line))
		}
		found[key(line)] = line
	}
	inOld := map[string]bool{}
	for _, line := range old {
		cents, err := amount(line)
		if err != nil {
			return n, fmt.Errorf("old file: %w", err)
		}
		n.OldTotal += cents
		inOld[key(line)] = true
		other, ok := found[key(line)]
		switch {
		case !ok:
			n.OnlyOld = append(n.OnlyOld, key(line))
		case other != line:
			n.Changed = append(n.Changed, key(line))
		default:
			n.Same++
		}
	}
	for _, line := range new {
		if !inOld[key(line)] {
			n.OnlyNew = append(n.OnlyNew, key(line))
		}
	}
	return n, nil
}
