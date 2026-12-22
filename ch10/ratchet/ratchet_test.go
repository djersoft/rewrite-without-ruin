package ratchet

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func write(t *testing.T, root, name string, uses int) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	text := "package x\n" + strings.Repeat("feecalc.Run(line)\n", uses)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRatchet(t *testing.T) {
	root := t.TempDir()
	write(t, root, "pages/account.go", 1)
	write(t, root, "letters/overdue.go", 2)
	write(t, root, "nightly/charge.go", 1)
	write(t, root, "nightly/other.go", 0)
	write(t, root, "notes.txt", 5)

	allowed := map[string]int{
		"pages/account.go":   1,
		"letters/overdue.go": 2,
		"nightly/charge.go":  1,
	}
	check := func(want ...string) {
		t.Helper()
		counts, err := Count(root, "feecalc.Run(")
		if err != nil {
			t.Fatal(err)
		}
		got := Check(counts, allowed)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %q", got)
		}
	}
	check()

	// Somebody adds a new page the old way, and somebody else has
	// moved the letters.
	write(t, root, "pages/quote.go", 1)
	write(t, root, "letters/overdue.go", 0)
	check(
		"letters/overdue.go: only 0 left, so lower the limit from 2",
		"pages/quote.go: 1 uses, 0 allowed",
	)
}
