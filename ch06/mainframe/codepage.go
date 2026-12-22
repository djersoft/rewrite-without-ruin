// Package mainframe reads and writes the kinds of field that COBOL
// programs put in mainframe files.
package mainframe

// CodePage says which character each byte stands for.
type CodePage struct {
	runes [256]rune
	bytes map[rune]byte
}

func newCodePage(base [256]rune, changes map[byte]rune) *CodePage {
	for b, r := range changes {
		base[b] = r
	}
	p := &CodePage{runes: base, bytes: map[rune]byte{}}
	for b, r := range p.runes {
		p.bytes[r] = byte(b)
	}
	return p
}

// The code pages differ from 037 in only a few places.
var (
	CP037  = newCodePage(cp037, nil)
	CP1140 = newCodePage(cp037, map[byte]rune{0x9F: '€'})
	CP500  = newCodePage(cp037, map[byte]rune{
		0x4A: '[', 0x4F: '!', 0x5A: ']', 0x5F: '^',
		0xB0: '¢', 0xBA: '¬', 0xBB: '|',
	})
	CP1047 = newCodePage(cp037, map[byte]rune{
		0x5F: '^', 0xAD: '[', 0xB0: '¬', 0xBA: 'Ý',
		0xBB: '¨', 0xBD: ']',
	})
)

// ToText converts every byte, whatever it's for. It's here to show what
// goes wrong when the bytes aren't all text.
func ToText(data []byte, page *CodePage) string {
	runes := make([]rune, len(data))
	for i, b := range data {
		runes[i] = page.runes[b]
	}
	return string(runes)
}
