package mainframe

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// codepages.txt was made with iconv, so it's independent of our
// tables.
func TestCodePagesMatchIconv(t *testing.T) {
	data, err := os.ReadFile("../legacy/codepages.txt")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")[1:]
	if len(lines) != 256 {
		t.Fatalf("%d lines", len(lines))
	}
	for i, line := range lines {
		got := fmt.Sprintf("%02X %04X %04X %04X %04X", i,
			CP037.runes[i], CP500.runes[i],
			CP1047.runes[i], CP1140.runes[i])
		if got != line {
			t.Errorf("got %s, want %s", got, line)
		}
	}
}

func TestNumbers(t *testing.T) {
	packed := func(d int) func(*Record) int64 {
		return func(r *Record) int64 { return r.Packed("N", d) }
	}
	zoned := func(r *Record) int64 { return r.Zoned("N", 5) }
	binary := func(d int) func(*Record) int64 {
		return func(r *Record) int64 { return r.Binary("N", d) }
	}
	for _, tt := range []struct {
		name string
		in   string
		read func(*Record) int64
		want int64
		err  string
	}{
		{"packed", "\x12\x34\x5C", packed(5), 12345, ""},
		{"packed negative", "\x12\x34\x5D", packed(5), -12345, ""},
		{"packed unsigned", "\x12\x34\x5F", packed(5), 12345, ""},
		{"packed even", "\x01\x23\x4C", packed(4), 1234, ""},
		{"packed too big", "\x91\x23\x4C", packed(4), 0,
			"N at byte 1: 91 23 4C isn't a packed number"},
		{"packed spaces", "\x40\x40\x40", packed(5), 0,
			"N at byte 1: 40 40 40 has no sign"},
		{"packed zeros", "\x00\x00\x00", packed(5), 0,
			"N at byte 1: 00 00 00 has no sign"},
		{"packed letters", "\xC1\xC2\xC3", packed(5), 0,
			"N at byte 1: C1 C2 C3 isn't a packed number"},
		{"zoned", "\xF1\xF2\xF3\xF4\xC5", zoned, 12345, ""},
		{"zoned negative", "\xF1\xF2\xF3\xF4\xD5", zoned, -12345, ""},
		{"zoned unsigned", "\xF1\xF2\xF3\xF4\xF5", zoned, 12345, ""},
		{"zoned ASCII", "12345", zoned, 0,
			"N at byte 1: 31 32 33 34 35 isn't a number"},
		{"binary", "\x01\x00", binary(4), 256, ""},
		{"binary negative", "\xFF\xFE", binary(4), -2, ""},
		{"binary long", "\x00\x01\x00\x00", binary(9), 65536, ""},
		{"too short", "\x12", packed(5), 0,
			"N at byte 1: the record is too short"},
		{"too long", "\x01\x00\x00", binary(4), 256,
			"1 bytes left over"},
	} {
		r := NewRecord([]byte(tt.in), CP037)
		got := tt.read(r)
		msg := ""
		if err := r.End(); err != nil {
			msg = err.Error()
		}
		if got != tt.want || msg != tt.err {
			t.Errorf("%s: got %d, %q", tt.name, got, msg)
		}
	}
}

func TestBuilder(t *testing.T) {
	for n, want := range map[int64]string{
		256: "00 25 6C F0 F0 F2 F5 C6 01 00",
		-2:  "00 00 2D F0 F0 F0 F0 D2 FF FE",
	} {
		b := NewBuilder(CP037)
		b.Packed("P", 5, n)
		b.Zoned("Z", 5, n)
		b.Binary("B", 4, n)
		data, err := b.Bytes()
		if got := fmt.Sprintf("% X", data); got != want || err != nil {
			t.Errorf("%d: got %s, %v", n, got, err)
		}
	}
}

// The letters and digits are the same in all four pages, so a test
// with a plain name can't tell you whether you've got the right one.
func TestWrongCodePage(t *testing.T) {
	b := NewBuilder(CP037)
	b.Text("NAME", 17, "WASH NOW! LAUNDRY")
	data, err := b.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	for page, want := range map[*CodePage]string{
		CP037:  "WASH NOW! LAUNDRY",
		CP1140: "WASH NOW! LAUNDRY",
		CP1047: "WASH NOW! LAUNDRY",
		CP500:  "WASH NOW] LAUNDRY",
	} {
		if got := NewRecord(data, page).Text("NAME", 17); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	const plain = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 .,'&-"
	for _, c := range plain {
		for _, p := range []*CodePage{CP500, CP1047, CP1140} {
			if p.bytes[c] != CP037.bytes[c] {
				t.Errorf("%q differs", c)
			}
		}
	}
}

func TestBuilderRefuses(t *testing.T) {
	for _, tt := range []struct {
		put  func(*Builder)
		want string
	}{
		{func(b *Builder) { b.Text("NAME", 3, "RENÉE") },
			`NAME: "RENÉE" is longer than 3`},
		{func(b *Builder) { b.Text("NAME", 9, "ŁUKASZ") },
			"NAME: 'Ł' isn't in this code page"},
		{func(b *Builder) { b.Packed("N", 3, 1000) },
			"N: 1000 has more than 3 digits"},
		{func(b *Builder) { b.Zoned("N", 3, -1000) },
			"N: -1000 has more than 3 digits"},
		{func(b *Builder) { b.Binary("N", 4, 10000) },
			"N: 10000 has more than 4 digits"},
	} {
		b := NewBuilder(CP037)
		tt.put(b)
		b.Text("AFTER", 1, "X")
		if _, err := b.Bytes(); err == nil || err.Error() != tt.want {
			t.Errorf("got %v, want %s", err, tt.want)
		}
	}
}

// Whatever the bytes are, reading them mustn't crash, and a number that
// we accept must survive being written and read again.
func FuzzNumbers(f *testing.F) {
	f.Add([]byte("\x12\x34\x5C\xF1\xF2\xD3\x00\x01"))
	f.Fuzz(func(t *testing.T, data []byte) {
		r := NewRecord(data, CP037)
		p, z := r.Packed("P", 5), r.Zoned("Z", 3)
		if r.End() != nil {
			return
		}
		b := NewBuilder(CP037)
		b.Packed("P", 5, p)
		b.Zoned("Z", 3, z)
		again, err := b.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		r = NewRecord(again, CP037)
		if r.Packed("P", 5) != p || r.Zoned("Z", 3) != z {
			t.Errorf("% X became % X", data, again)
		}
	})
}
