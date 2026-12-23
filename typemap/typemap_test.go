// Package typemap checks the table in Appendix B against a file that a
// real COBOL program wrote.
package typemap

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/djersoft/rewrite-without-ruin/ch06/mainframe"
	"github.com/djersoft/rewrite-without-ruin/ch16/dates"
)

// Each line of the table: the field, its bytes, and how to read it.
var table = []struct {
	name, bytes string
	read        func(*mainframe.Record) any
	want        any
}{
	{"F-TEXT", "D9 E4 E3 C8 40 40", func(r *mainframe.Record) any {
		return r.Text("", 6)
	}, "RUTH"},
	{"F-COUNT", "F0 F0 F1 F2 F3", func(r *mainframe.Record) any {
		return r.Zoned("", 5)
	}, 123},
	{"F-ZONED", "F0 F0 F1 F2 F3 F4 D5", func(r *mainframe.Record) any {
		return r.Zoned("", 7)
	}, -12345},
	{"F-SEPARATE", "60 F0 F0 F1 F2 F3 F4 F5",
		func(r *mainframe.Record) any {
			n, err := strconv.ParseInt(r.Text("", 8), 10, 64)
			if err != nil {
				return err
			}
			return n
		}, -12345},
	{"F-PACKED", "00 00 12 34 5D", func(r *mainframe.Record) any {
		return r.Packed("", 9)
	}, -12345},
	{"F-PACKED-PLAIN", "00 12 3F", func(r *mainframe.Record) any {
		return r.Packed("", 5)
	}, 123},
	{"F-PACKED-EVEN", "00 12 3D", func(r *mainframe.Record) any {
		return r.Packed("", 4)
	}, -123},
	{"F-HALF", "FF 85", func(r *mainframe.Record) any {
		return r.Binary("", 4)
	}, -123},
	{"F-FULL", "FF FF FF 85", func(r *mainframe.Record) any {
		return r.Binary("", 9)
	}, -123},
	{"F-DOUBLE", "FF FF FF FF FF FF FF 85",
		func(r *mainframe.Record) any {
			return r.Binary("", 18)
		}, -123},
	{"F-TABLE", "F0 F0 F1 F0 F0 F2 F0 F0 F3 F0 F0 F4",
		func(r *mainframe.Record) any {
			var list [4]int64
			for i := range list {
				list[i] = r.Zoned("", 3)
			}
			return list
		}, [4]int64{1, 2, 3, 4}},
	{"F-EDITED", "5B F1 6B F2 F3 F4 4B F5 F0",
		func(r *mainframe.Record) any {
			return r.Text("", 9)
		}, "$1,234.50"},
	{"F-DATE", "F2 F6 F1 F2 F2 F3", func(r *mainframe.Record) any {
		d, err := dates.ReadYYMMDD(r.Text("", 6), dates.Pivot(50))
		if err != nil {
			return err
		}
		return d
	}, "2026-12-23"},
}

func TestTable(t *testing.T) {
	data, err := os.ReadFile("legacy/fields.dat")
	if err != nil {
		t.Fatal(err)
	}
	r := mainframe.NewRecord(data, mainframe.CP037)
	at := 0
	for _, f := range table {
		size := len(strings.Fields(f.bytes))
		if got := fmt.Sprintf("% X", data[at:at+size]); got != f.bytes {
			t.Errorf("%s is %s", f.name, got)
		}
		at += size
		if got := fmt.Sprint(f.read(r)); got != fmt.Sprint(f.want) {
			t.Errorf("%s: got %s, want %v", f.name, got, f.want)
		}
	}
	if err := r.End(); err != nil {
		t.Error(err)
	}
}

// The sizes are what the COBOL compiler says they are.
func TestSizes(t *testing.T) {
	text, err := os.ReadFile("legacy/sizes.txt")
	if err != nil {
		t.Fatal(err)
	}
	var want strings.Builder
	total := 0
	for _, f := range table {
		n := len(strings.Fields(f.bytes))
		total += n
		if f.name == "F-TABLE" {
			n /= 4 // for one of them
		}
		fmt.Fprintln(&want, f.name, n)
	}
	fmt.Fprintln(&want, "ALL-FIELDS", total)
	if string(text) != want.String() {
		t.Errorf("got %s, want %s", text, want.String())
	}
}
