// Package speed prints a night of bills in three ways. All three give
// the same result, and they take very different amounts of time.
package speed

import (
	"bufio"
	"errors"
	"fmt"
	"io"

	"github.com/djersoft/rewrite-without-ruin/ch03/billcalc"
	"github.com/djersoft/rewrite-without-ruin/ch04/billing"
)

// Customer is one line of the customer file, which is sorted by
// account, like the readings.
type Customer struct {
	Account int64
	Name    string
}

// Night puts the customer's name on each bill.
type Night func(readings, customers io.Reader, out io.Writer) error

var errNoCustomer = errors.New("no such customer")

// Scan looks through the list of customers for each bill.
func Scan(readings, customers io.Reader, out io.Writer) error {
	var all []Customer
	err := eachCustomer(customers, func(c Customer) error {
		all = append(all, c)
		return nil
	})
	if err != nil {
		return err
	}
	return bills(readings, out, func(account int64) (string, error) {
		for _, c := range all {
			if c.Account == account {
				return c.Name, nil
			}
		}
		return "", errNoCustomer
	})
}

// Map does the same with a map.
func Map(readings, customers io.Reader, out io.Writer) error {
	all := map[int64]string{}
	err := eachCustomer(customers, func(c Customer) error {
		all[c.Account] = c.Name
		return nil
	})
	if err != nil {
		return err
	}
	return bills(readings, out, func(account int64) (string, error) {
		name, ok := all[account]
		if !ok {
			return "", errNoCustomer
		}
		return name, nil
	})
}

// Merge reads both files side by side, like the old program. It only
// ever has one customer in memory.
func Merge(readings, customers io.Reader, out io.Writer) error {
	in := bufio.NewScanner(customers)
	var c Customer
	return bills(readings, out, func(account int64) (string, error) {
		for c.Account < account && in.Scan() {
			next, err := parseCustomer(in.Text())
			if err != nil {
				return "", err
			}
			if next.Account <= c.Account {
				return "", fmt.Errorf("customer %07d is out of order",
					next.Account)
			}
			c = next
		}
		if err := in.Err(); err != nil {
			return "", err
		}
		if c.Account != account {
			return "", errNoCustomer // or the readings aren't sorted
		}
		return c.Name, nil
	})
}

// bills writes a line for each reading.
func bills(readings io.Reader, out io.Writer,
	name func(int64) (string, error)) error {
	rates := billing.Current()
	in := bufio.NewScanner(readings)
	for in.Scan() {
		r, err := billcalc.ParseReading(in.Text())
		if err != nil {
			return err
		}
		who, err := name(r.Account)
		if err != nil {
			return fmt.Errorf("account %07d: %w", r.Account, err)
		}
		cents := rates.Amount(r)
		_, err = fmt.Fprintf(out, "%07d %-30s %7d.%02d\n", r.Account,
			who, cents/100, cents%100)
		if err != nil {
			return err
		}
	}
	return in.Err()
}

// Buffered collects the output, and writes it in bigger pieces.
func Buffered(n Night) Night {
	return func(readings, customers io.Reader, out io.Writer) error {
		w := bufio.NewWriterSize(out, 64*1024)
		if err := n(readings, customers, w); err != nil {
			return err
		}
		return w.Flush() // without this, the last bills are missing
	}
}

func eachCustomer(in io.Reader, do func(Customer) error) error {
	s := bufio.NewScanner(in)
	for s.Scan() {
		c, err := parseCustomer(s.Text())
		if err != nil {
			return err
		}
		if err := do(c); err != nil {
			return err
		}
	}
	return s.Err()
}

func parseCustomer(line string) (Customer, error) {
	if len(line) < 9 {
		return Customer{}, fmt.Errorf("short customer line %q", line)
	}
	var c Customer
	for _, d := range []byte(line[:7]) {
		if d < '0' || d > '9' {
			return Customer{}, fmt.Errorf("bad account in %q", line)
		}
		c.Account = c.Account*10 + int64(d-'0')
	}
	c.Name = line[8:]
	return c, nil
}
