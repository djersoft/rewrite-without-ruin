package customers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/djersoft/rewrite-without-ruin/ch06/mainframe"
)

var page = mainframe.CP037

func master(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../legacy/custmast.dat")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// latin1 turns bytes into text. Each byte is one character.
func latin1(data []byte) string {
	runes := make([]rune, len(data))
	for i, b := range data {
		runes[i] = rune(b)
	}
	return string(runes)
}

// The COBOL program wrote custlist.txt from the same values, before
// they were packed.
func TestMatchesTheCOBOLListing(t *testing.T) {
	data, err := os.ReadFile("../legacy/custlist.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSpace(latin1(data)), "\n")
	n := 0
	in := bytes.NewReader(master(t))
	err = Each(in, page, func(c Customer) error {
		kind, name := "B", c.Business
		if name == "" {
			kind, name = "P", fmt.Sprintf("%-18s%s", c.Last, c.First)
		}
		got := fmt.Sprintf("%s %s %-30s %11s %9s %4d%7d%7d%7d%7d",
			c.Account, kind, name, Dollars(c.Balance),
			Dollars(c.LastPayment), c.Meters, c.QuarterUse[0],
			c.QuarterUse[1], c.QuarterUse[2], c.QuarterUse[3])
		if got != want[n] {
			t.Errorf("record %d:\n got %s\nwant %s", n+1, got, want[n])
		}
		n++
		return nil
	})
	if err != nil || n != 2000 || len(want) != 2000 {
		t.Errorf("%d of %d records, %v", n, len(want), err)
	}
}

// If we've understood every byte, we can put every byte back.
func TestRoundTrip(t *testing.T) {
	var again []byte
	data := master(t)
	err := Each(bytes.NewReader(data), page, func(c Customer) error {
		b, err := Encode(c, page)
		again = append(again, b...)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, data) {
		t.Error("the file came back different")
	}
}

func TestToCSV(t *testing.T) {
	var out bytes.Buffer
	totals, err := ToCSV(bytes.NewReader(master(t)), page, &out)
	if err != nil {
		t.Fatal(err)
	}
	// The same as adding up the balances in custlist.txt.
	if want := (Totals{2000, 280_434_78, 299}); totals != want {
		t.Errorf("got %+v, want %+v", totals, want)
	}
	rows, err := csv.NewReader(&out).ReadAll()
	if err != nil || len(rows) != 2001 {
		t.Fatalf("%d rows, %v", len(rows), err)
	}
	if got := strings.Join(rows[1], "|"); got !=
		"0040001|ANDERSON-WRIGHT|RENÉ||19.19|31.71|2" {
		t.Error(got)
	}
}

func TestBadRecords(t *testing.T) {
	for _, tt := range []struct {
		name   string
		damage func([]byte) []byte
		want   string
	}{
		{"spaces in a number", func(b []byte) []byte {
			copy(b[64+38:], "\x40\x40\x40\x40\x40")
			return b
		}, "record 2: CM-BALANCE at byte 39:" +
			" 40 40 40 40 40 has no sign"},
		{"unknown type", func(b []byte) []byte {
			b[64+7] = 0xE7
			return b
		}, `record 2: unknown CM-TYPE "X"`},
		{"one byte lost", func(b []byte) []byte {
			return append(b[:20], b[21:]...)
		}, "record 1: CM-FIRST at byte 27: 00 isn't text"},
		{"cut short", func(b []byte) []byte {
			return b[:100]
		}, "record 2: only 36 bytes"},
	} {
		data := tt.damage(master(t))
		err := Each(bytes.NewReader(data), page,
			func(Customer) error { return nil })
		if err == nil || err.Error() != tt.want {
			t.Errorf("%s: got %v, want %s", tt.name, err, tt.want)
		}
	}
}

// What happens if somebody converts the whole file to text first?
func TestConvertingTheWholeFile(t *testing.T) {
	data := master(t)
	text := mainframe.ToText(data, page)

	// The names are perfect, so at first glance it looks fine.
	if got := text[8:23]; got != "ANDERSON-WRIGHT" {
		t.Errorf("got %q", got)
	}
	if len(data) != 128_000 || len(text) != 141_862 {
		t.Errorf("%d bytes became %d", len(data), len(text))
	}
	if n := strings.Count(text, "\n"); n != 456 {
		t.Errorf("%d line feeds", n)
	}

	// Latin-1 has one byte for each character, so at least the records
	// still line up. What's in the packed fields now?
	runes := []rune(text)
	ok, wrong, refused := 0, 0, 0
	var examples []string
	for i := 0; i < len(data); i += recordSize {
		var b []byte
		for _, c := range runes[i+38 : i+43] {
			b = append(b, byte(c))
		}
		before := mainframe.NewRecord(data[i+38:i+43], page).
			Packed("B", 9)
		r := mainframe.NewRecord(b, page)
		after := r.Packed("B", 9)
		switch {
		case r.End() != nil:
			refused++
		case after != before:
			wrong++
			examples = append(examples, fmt.Sprintf(
				"%s: % X (%s) became % X (%s)",
				string(runes[i:i+7]), data[i+38:i+43],
				Dollars(before), b, Dollars(after)))
		default:
			ok++
		}
	}
	if ok != 14 || wrong != 302 || refused != 1684 {
		t.Errorf("balances: %d right, %d wrong, %d refused",
			ok, wrong, refused)
	}
	if examples[0] != "0040010: 00 00 33 18 1C (331.81)"+
		" became 00 00 93 18 1C (931.81)" {
		t.Error(examples[0])
	}
}
