package speed

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Make writes a night for n customers, with the usage from a night that
// we already have. That way there's the usual mix of customers in it.
func Make(night string, n int, readings, customers io.Writer) error {
	lines := strings.Fields(night)
	r, c := bufio.NewWriter(readings), bufio.NewWriter(customers)
	for i := range n {
		account := 1_000_000 + i
		fmt.Fprintf(r, "%07d%s\n", account, lines[i%len(lines)][7:])
		fmt.Fprintf(c, "%07d CUSTOMER NUMBER %d\n", account, i)
	}
	if err := r.Flush(); err != nil {
		return err
	}
	return c.Flush()
}
