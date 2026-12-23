// Package text compares, cuts and sorts text like an old system does.
package text

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/djersoft/rewrite-without-ruin/ch06/mainframe"
)

// Same is COBOL's idea of equal: spaces at the end don't count. Spaces
// at the front do.
func Same(a, b string) bool {
	return strings.TrimRight(a, " ") == strings.TrimRight(b, " ")
}

// Fit makes text fit in a field of so many bytes, and returns what had
// to be left out. It never cuts a letter in half.
func Fit(s string, size int) (kept, lost string) {
	if len(s) <= size {
		return s, ""
	}
	for size > 0 && !utf8.RuneStart(s[size]) {
		size--
	}
	return s[:size], s[size:]
}

// SortKey turns text into the bytes that a mainframe would have. If you
// compare two keys, you get the mainframe's order.
func SortKey(s string, size int, page *mainframe.CodePage) ([]byte,
	error) {
	b := mainframe.NewBuilder(page)
	b.Text("sort key", size, s)
	return b.Bytes()
}

// SortMainframe sorts text in the mainframe's order.
func SortMainframe(list []string, size int,
	page *mainframe.CodePage) error {
	type item struct {
		key  []byte
		text string
	}
	items := make([]item, len(list))
	for i, s := range list {
		key, err := SortKey(s, size, page)
		if err != nil {
			return err
		}
		items[i] = item{key, s}
	}
	slices.SortStableFunc(items, func(a, b item) int {
		return bytes.Compare(a.key, b.key)
	})
	for i, it := range items {
		list[i] = it.text
	}
	return nil
}

// Matched is what came out of comparing two sorted lists.
type Matched struct {
	Both         int
	OnlyA, OnlyB []string
}

// Match walks through two sorted lists side by side, which is how old
// programs compare two files. Both have to be in the same order, and it
// checks that they are.
func Match(a, b []string,
	order func(x, y string) int) (Matched, error) {
	for _, list := range [][]string{a, b} {
		for i := 1; i < len(list); i++ {
			if order(list[i-1], list[i]) > 0 {
				return Matched{}, fmt.Errorf(
					"%q comes before %q: is this another order?",
					list[i-1], list[i])
			}
		}
	}
	return match(a, b, order), nil
}

func match(a, b []string, order func(x, y string) int) (m Matched) {
	for len(a) > 0 && len(b) > 0 {
		switch c := order(a[0], b[0]); {
		case c == 0:
			m.Both++
			a, b = a[1:], b[1:]
		case c < 0:
			m.OnlyA = append(m.OnlyA, a[0])
			a = a[1:]
		default:
			m.OnlyB = append(m.OnlyB, b[0])
			b = b[1:]
		}
	}
	m.OnlyA = append(m.OnlyA, a...)
	m.OnlyB = append(m.OnlyB, b...)
	return m
}
