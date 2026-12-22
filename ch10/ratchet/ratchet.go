// Package ratchet helps you get rid of something bit by bit. It counts
// where the old thing is still used, and doesn't let the number go up.
package ratchet

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Count returns how often some text appears in each Go file.
func Count(root, text string) (map[string]int, error) {
	counts := map[string]int{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry,
		err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".go" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if n := strings.Count(string(data), text); n > 0 {
			name, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			counts[filepath.ToSlash(name)] = n
		}
		return nil
	})
	return counts, err
}

// Check compares the counts with what's allowed. It complains about new
// uses, and also about limits that can now be lowered.
func Check(counts, allowed map[string]int) []string {
	var problems []string
	for file, n := range counts {
		if n > allowed[file] {
			problems = append(problems, fmt.Sprintf(
				"%s: %d uses, %d allowed", file, n, allowed[file]))
		}
	}
	for file, limit := range allowed {
		if n := counts[file]; n < limit {
			problems = append(problems, fmt.Sprintf(
				"%s: only %d left, so lower the limit from %d",
				file, n, limit))
		}
	}
	sort.Strings(problems)
	return problems
}
