package mainframe

import (
	"fmt"
	"strings"
	"unicode"
)

// Record reads the fields of one record from left to right. Each field
// is described the way the copybook describes it, so nobody has to work
// out positions. After the first problem, every read returns nothing,
// and End says what the problem was.
type Record struct {
	page *CodePage
	data []byte
	pos  int
	err  error
}

func NewRecord(data []byte, page *CodePage) *Record {
	return &Record{page: page, data: data}
}

// End reports the first problem. It's also a problem if there are bytes
// left over, because then the layout must be wrong.
func (r *Record) End() error {
	if left := len(r.data) - r.pos; r.err == nil && left > 0 {
		return fmt.Errorf("%d bytes left over", left)
	}
	return r.err
}

func (r *Record) fail(name string, at int, format string, a ...any) {
	if r.err == nil {
		r.err = fmt.Errorf("%s at byte %d: %s",
			name, at+1, fmt.Sprintf(format, a...))
	}
}

// take returns the next n bytes, or nil if something has gone wrong.
func (r *Record) take(name string, n int) []byte {
	if r.err == nil && r.pos+n > len(r.data) {
		r.fail(name, r.pos, "the record is too short")
	}
	if r.err != nil {
		return nil
	}
	r.pos += n
	return r.data[r.pos-n : r.pos]
}

// Text reads PIC X(n). It drops the spaces at the end. A control
// character means that we're probably looking at the wrong bytes.
func (r *Record) Text(name string, n int) string {
	at := r.pos
	var s strings.Builder
	for i, b := range r.take(name, n) {
		c := r.page.runes[b]
		if unicode.IsControl(c) {
			r.fail(name, at, "% X isn't text", r.data[at+i:at+i+1])
			return ""
		}
		s.WriteRune(c)
	}
	return strings.TrimRight(s.String(), " ")
}

// Packed reads PIC S9(digits) COMP-3: two digits in each byte, and the
// sign in the last half byte.
func (r *Record) Packed(name string, digits int) int64 {
	at := r.pos
	b := r.take(name, digits/2+1)
	if b == nil {
		return 0
	}
	var n int64
	last := len(b)*2 - 1
	for i := 0; i < last; i++ {
		d := b[i/2] >> 4
		if i%2 == 1 {
			d = b[i/2] & 0xF
		}
		if d > 9 || (i == 0 && digits%2 == 0 && d != 0) {
			r.fail(name, at, "% X isn't a packed number", b)
			return 0
		}
		n = n*10 + int64(d)
	}
	switch b[last/2] & 0xF {
	case 0xC, 0xF:
		return n
	case 0xD:
		return -n
	}
	r.fail(name, at, "% X has no sign", b)
	return 0
}

// Zoned reads PIC S9(digits): one digit in each byte, and the sign in
// the top half of the last one.
func (r *Record) Zoned(name string, digits int) int64 {
	at := r.pos
	b := r.take(name, digits)
	var n int64
	negative := false
	for i, c := range b {
		zone, d := c>>4, c&0xF
		last := i == len(b)-1
		signed := last && (zone == 0xC || zone == 0xD)
		if d > 9 || (zone != 0xF && !signed) {
			r.fail(name, at, "% X isn't a number", b)
			return 0
		}
		n = n*10 + int64(d)
		negative = zone == 0xD
	}
	if negative {
		return -n
	}
	return n
}

// Binary reads PIC S9(digits) COMP, with the biggest byte first.
func (r *Record) Binary(name string, digits int) int64 {
	b := r.take(name, binarySize(digits))
	if b == nil {
		return 0
	}
	n := int64(int8(b[0])) // the sign is in the first byte
	for _, c := range b[1:] {
		n = n<<8 | int64(c)
	}
	return n
}

func binarySize(digits int) int {
	switch {
	case digits <= 4:
		return 2
	case digits <= 9:
		return 4
	}
	return 8
}
