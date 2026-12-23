package text

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/djersoft/rewrite-without-ruin/ch06/mainframe"
)

func lines(t *testing.T, name string) []string {
	t.Helper()
	data, err := os.ReadFile("../legacy/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

func TestSortsLikeTheMainframe(t *testing.T) {
	got := lines(t, "meters.txt")
	if err := SortMainframe(got, 8, mainframe.CP037); err != nil {
		t.Fatal(err)
	}
	if want := lines(t, "sorted.txt"); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got[:20], want[:20])
	}
}

// The same ten numbers in three orders.
func TestThreeOrders(t *testing.T) {
	list := strings.Fields("1200 a100 A100 A-100 A1000 Z9 0007 z9 A.1")
	slices.Sort(list)
	if s := strings.Join(list, " "); s !=
		"0007 1200 A-100 A.1 A100 A1000 Z9 a100 z9" {
		t.Error(s)
	}
	if err := SortMainframe(list, 8, mainframe.CP037); err != nil {
		t.Fatal(err)
	}
	if s := strings.Join(list, " "); s !=
		"a100 z9 A.1 A-100 A100 A1000 Z9 0007 1200" {
		t.Error(s)
	}
}

// The same 2,000 meters on both sides, but one file comes from the
// mainframe and the other from Go.
func TestMatch(t *testing.T) {
	old, new := lines(t, "sorted.txt"), lines(t, "meters.txt")
	slices.Sort(new)
	if len(old) != 2000 || len(new) != 2000 {
		t.Fatal(len(old), len(new))
	}
	m := match(old, new, strings.Compare)
	if m.Both != 100 || len(m.OnlyA) != 1900 || len(m.OnlyB) != 1900 {
		t.Error(m.Both, len(m.OnlyA), len(m.OnlyB))
	}
	_, err := Match(old, new, strings.Compare)
	if err == nil || err.Error() !=
		`"k9901-0" comes before "K0011-4": is this another order?` {
		t.Error(err)
	}
	slices.Sort(old)
	m, err = Match(old, new, strings.Compare)
	if err != nil || m.Both != 2000 || m.OnlyA != nil {
		t.Error(m, err)
	}
}

func TestSame(t *testing.T) {
	if lines(t, "names.txt")[0] != "THE SAME" || !Same("ANN  ",
		"ANN      ") {
		t.Error("spaces at the end")
	}
	if Same(" ANN", "ANN") || Same("ANN\x00", "ANN") {
		t.Error("too easy")
	}
}

func TestFit(t *testing.T) {
	want := lines(t, "names.txt")
	if want[1] != "[ANDERS]" || want[2] != "[DEAR MARY SMITH     ]" {
		t.Error(want)
	}
	for _, c := range []struct {
		in         string
		size       int
		kept, lost string
	}{
		{"ANDERSON", 6, "ANDERS", "ON"},
		{"ANDERSON", 8, "ANDERSON", ""},
		{"René", 4, "Ren", "é"},
		{"René", 5, "René", ""},
		{"é", 1, "", "é"},
	} {
		kept, lost := Fit(c.in, c.size)
		if kept != c.kept || lost != c.lost {
			t.Errorf("%s, %d: %q %q", c.in, c.size, kept, lost)
		}
	}
	// Go's own way cuts the é in half.
	if s := "René"[:4]; utf8.ValidString(s) {
		t.Error(s)
	}
}

// Two ways to write the same name.
func TestAccents(t *testing.T) {
	a, b := "Ren\u00e9", "Rene\u0301"
	if a == b || len(a) != 5 || len(b) != 6 ||
		utf8.RuneCountInString(b) != 5 {
		t.Error(len(a), len(b))
	}
	if s := fmt.Sprintf("%+q %+q", a, b); s !=
		`"Ren\u00e9" "Rene\u0301"` {
		t.Error(s)
	}
	// COBOL's UPPER-CASE leaves the accented letter alone.
	if s := lines(t, "names.txt")[3]; s != "RENé" ||
		strings.ToUpper(a) != "RENÉ" {
		t.Error(s)
	}
	if _, err := SortKey(b, 8, mainframe.CP037); err == nil {
		t.Error("the mainframe has no loose accents")
	}
}

func TestCodes(t *testing.T) {
	adult := Codes[bool]{"title", map[string]bool{
		"MR": true, "MRS": true, "MS": true,
	}}
	if v, err := adult.Read("MS"); err != nil || !v {
		t.Error(v, err)
	}
	_, err := adult.Read("MISS")
	if err == nil || err.Error() !=
		`title: nobody has told us what "MISS" means` {
		t.Error(err)
	}
}
