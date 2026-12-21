package billing

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"strings"
	"testing"
)

func TestBill(t *testing.T) {
	rates := Current()
	for _, tt := range []struct {
		name      string
		account   string
		class     Class
		used      Gallons
		estimated bool
		want      Cents
	}{
		{"residential", "0010001", Residential, 4200, false, 2964},
		{"second tier", "0010002", Residential, 8125, false, 5331},
		{"senior", "0010003", Senior, 3338, false, 2210},
		{"commercial", "0010004", Commercial, 61200, false, 25144},
		{"hydrant", "0010005", Hydrant, 330, false, 0},
		{"contract", "0041877", Commercial, 88000, false, 12000},
		{"estimate", "0041900", Commercial, 78500, true, 25000},
	} {
		r := Reading{tt.account, tt.class, tt.used, tt.estimated}
		if got := rates.Bill(r).Amount; got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

// The rules mustn't learn about files, and this is how we make sure.
func TestRulesDoNotKnowAboutFiles(t *testing.T) {
	names, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		if !strings.HasSuffix(n.Name(), ".go") ||
			strings.HasSuffix(n.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), n.Name(), nil,
			parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			t.Errorf("%s imports %s", n.Name(), imp.Path.Value)
		}
	}
}

// check compiles a line of code and returns the compiler's complaint.
func check(t *testing.T, line string) string {
	t.Helper()
	src := "package p\ntype Gallons int64\ntype Cents int64\n" +
		"func f(used Gallons, amount Cents) { " + line + " }"
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = new(types.Config).Check("p", fset, []*ast.File{f}, nil)
	if err == nil {
		return ""
	}
	return err.Error()
}

// Section 5.4: what named types catch, and what they don't.
func TestTheCompilerKeepsUnitsApart(t *testing.T) {
	if got := check(t, "_ = amount + used"); !strings.Contains(got,
		"mismatched types Cents and Gallons") {
		t.Errorf("got %q", got)
	}
	for _, line := range []string{
		"_ = amount + 100",         // a bare number fits any type
		"_ = amount + Cents(used)", // a conversion is a promise
	} {
		if got := check(t, line); got != "" {
			t.Errorf("%s: %s", line, got)
		}
	}
}
