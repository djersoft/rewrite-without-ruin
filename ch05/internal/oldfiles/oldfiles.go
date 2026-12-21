// Package oldfiles reads and writes the old billing system's files. It
// is the only package that knows what those files look like.
package oldfiles

import (
	"bufio"
	"fmt"
	"io"
	"strconv"

	"github.com/djersoft/rewrite-without-ruin/ch05/internal/billing"
)

// ReadReadings reads the READINGS file. It stops at the first record
// it doesn't understand, and says which line that was.
func ReadReadings(r io.Reader) ([]billing.Reading, error) {
	var out []billing.Reading
	lines := bufio.NewScanner(r)
	for n := 1; lines.Scan(); n++ {
		reading, err := parseReading(lines.Text())
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		out = append(out, reading)
	}
	return out, lines.Err()
}

var classes = map[byte]billing.Class{
	'R': billing.Residential,
	'S': billing.Senior,
	'C': billing.Commercial,
	'F': billing.Hydrant,
}

func parseReading(line string) (billing.Reading, error) {
	var none billing.Reading
	if len(line) != 21 {
		return none, fmt.Errorf("%d characters, want 21", len(line))
	}
	account := line[0:7]
	if _, err := digits(account); err != nil {
		return none, fmt.Errorf("account: %w", err)
	}
	class, ok := classes[line[7]]
	if !ok {
		return none, fmt.Errorf("unknown rate code %q", line[7])
	}
	previous, err := digits(line[8:14])
	if err != nil {
		return none, fmt.Errorf("previous reading: %w", err)
	}
	current, err := digits(line[14:20])
	if err != nil {
		return none, fmt.Errorf("current reading: %w", err)
	}
	source := line[20]
	if source != 'A' && source != 'E' {
		return none, fmt.Errorf("unknown source %q", source)
	}
	if current < previous {
		current += 1_000_000 // the meter has gone round
	}
	return billing.Reading{
		Account:   account,
		Class:     class,
		Used:      billing.Gallons(current - previous),
		Estimated: source == 'E',
	}, nil
}

func digits(s string) (int64, error) {
	n, err := strconv.ParseUint(s, 10, 63)
	return int64(n), err
}

// WriteBills writes the BILLS file. It refuses a bill that's too big
// for its field.
func WriteBills(w io.Writer, bills []billing.Bill) error {
	out := bufio.NewWriter(w)
	for _, b := range bills {
		line := fmt.Sprintf("%s%06d%09d", b.Account, b.Used, b.Amount)
		if len(line) != 22 {
			return fmt.Errorf("account %s: bill doesn't fit: %q",
				b.Account, line)
		}
		fmt.Fprintln(out, line)
	}
	return out.Flush()
}
