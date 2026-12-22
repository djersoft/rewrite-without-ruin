package mainframe

import (
	"fmt"
	"unicode/utf8"
)

// Builder writes the fields of one record. It's the opposite of Record,
// and it refuses anything that doesn't fit.
type Builder struct {
	page *CodePage
	data []byte
	err  error
}

func NewBuilder(page *CodePage) *Builder {
	return &Builder{page: page}
}

func (w *Builder) Bytes() ([]byte, error) { return w.data, w.err }

func (w *Builder) fail(name, format string, a ...any) {
	if w.err == nil {
		w.err = fmt.Errorf("%s: %s", name, fmt.Sprintf(format, a...))
	}
}

// Text writes PIC X(n), with spaces at the end.
func (w *Builder) Text(name string, n int, s string) {
	if utf8.RuneCountInString(s) > n {
		w.fail(name, "%q is longer than %d", s, n)
		return
	}
	for _, c := range s {
		b, ok := w.page.bytes[c]
		if !ok {
			w.fail(name, "%q isn't in this code page", c)
			return
		}
		w.data = append(w.data, b)
		n--
	}
	for ; n > 0; n-- {
		w.data = append(w.data, w.page.bytes[' '])
	}
}

// digits returns the digits of n, and whether it's negative.
func (w *Builder) digits(name string, size int,
	n int64) (string, bool) {
	s := fmt.Sprintf("%+0*d", size+1, n)
	if len(s) != size+1 {
		w.fail(name, "%d has more than %d digits", n, size)
		return "", false
	}
	return s[1:], s[0] == '-'
}

// Packed writes PIC S9(digits) COMP-3.
func (w *Builder) Packed(name string, digits int, n int64) {
	s, negative := w.digits(name, digits, n)
	if s == "" {
		return
	}
	if digits%2 == 0 {
		s = "0" + s
	}
	sign := byte(0xC)
	if negative {
		sign = 0xD
	}
	for i := 0; i+1 < len(s); i += 2 {
		w.data = append(w.data, (s[i]-'0')<<4|(s[i+1]-'0'))
	}
	w.data = append(w.data, (s[len(s)-1]-'0')<<4|sign)
}

// Zoned writes PIC S9(digits).
func (w *Builder) Zoned(name string, digits int, n int64) {
	s, negative := w.digits(name, digits, n)
	if s == "" {
		return
	}
	for i := 0; i < len(s); i++ {
		w.data = append(w.data, 0xF0|(s[i]-'0'))
	}
	sign := byte(0xC0)
	if negative {
		sign = 0xD0
	}
	w.data[len(w.data)-1] = sign | (s[len(s)-1] - '0')
}

// Binary writes PIC S9(digits) COMP.
func (w *Builder) Binary(name string, digits int, n int64) {
	if s, _ := w.digits(name, digits, n); s == "" {
		return
	}
	for i := binarySize(digits) - 1; i >= 0; i-- {
		w.data = append(w.data, byte(n>>(8*i)))
	}
}
