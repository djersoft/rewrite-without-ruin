// Package customers reads the customer master file, CUSTMAST.
package customers

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"

	"github.com/djersoft/rewrite-without-ruin/ch06/mainframe"
)

const recordSize = 64

// Customer is one account. A person has a last and a first name, and a
// business has only a Business name.
type Customer struct {
	Account     string
	Last, First string
	Business    string
	Balance     int64 // cents; below zero if we owe the customer
	LastPayment int64 // cents
	Meters      int64
	QuarterUse  [4]int64 // gallons
}

// Decode follows the copybook, CUSTMAST.cpy, line by line.
func Decode(data []byte, page *mainframe.CodePage) (Customer, error) {
	var c Customer
	r := mainframe.NewRecord(data, page)
	c.Account = r.Text("CM-ACCOUNT", 7)
	kind := r.Text("CM-TYPE", 1)
	switch kind {
	case "P":
		c.Last = r.Text("CM-LAST", 18)
		c.First = r.Text("CM-FIRST", 12)
	case "B":
		c.Business = r.Text("CM-NAME", 30)
	default:
		return c, fmt.Errorf("unknown CM-TYPE %q", kind)
	}
	c.Balance = r.Packed("CM-BALANCE", 9)
	c.LastPayment = r.Zoned("CM-LAST-PAYMENT", 7)
	c.Meters = r.Binary("CM-METERS", 4)
	for i := range c.QuarterUse {
		c.QuarterUse[i] = r.Packed("CM-QUARTER-USE", 5)
	}
	return c, r.End()
}

// Encode is the opposite of Decode.
func Encode(c Customer, page *mainframe.CodePage) ([]byte, error) {
	w := mainframe.NewBuilder(page)
	w.Text("CM-ACCOUNT", 7, c.Account)
	if c.Business != "" {
		w.Text("CM-TYPE", 1, "B")
		w.Text("CM-NAME", 30, c.Business)
	} else {
		w.Text("CM-TYPE", 1, "P")
		w.Text("CM-LAST", 18, c.Last)
		w.Text("CM-FIRST", 12, c.First)
	}
	w.Packed("CM-BALANCE", 9, c.Balance)
	w.Zoned("CM-LAST-PAYMENT", 7, c.LastPayment)
	w.Binary("CM-METERS", 4, c.Meters)
	for _, use := range c.QuarterUse {
		w.Packed("CM-QUARTER-USE", 5, use)
	}
	return w.Bytes()
}

// Each calls fn for every customer in the file. There are no line
// endings in it, so the only way to find a record is to count bytes.
func Each(in io.Reader, page *mainframe.CodePage,
	fn func(Customer) error) error {
	buf := make([]byte, recordSize)
	for n := 1; ; n++ {
		got, err := io.ReadFull(in, buf)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if errors.Is(err, io.ErrUnexpectedEOF) {
			return fmt.Errorf("record %d: only %d bytes", n, got)
		}
		if err != nil {
			return err
		}
		c, err := Decode(buf, page)
		if err != nil {
			return fmt.Errorf("record %d: %w", n, err)
		}
		if err := fn(c); err != nil {
			return err
		}
	}
}

// Totals are for checking against the old system's own figures.
type Totals struct {
	Customers int
	Balance   int64
	InCredit  int
}

// ToCSV turns the whole file into something other programs can read.
func ToCSV(in io.Reader, page *mainframe.CodePage,
	out io.Writer) (Totals, error) {
	var t Totals
	w := csv.NewWriter(out)
	w.Write([]string{"account", "last", "first", "business",
		"balance", "last_payment", "meters"})
	err := Each(in, page, func(c Customer) error {
		t.Customers++
		t.Balance += c.Balance
		if c.Balance < 0 {
			t.InCredit++
		}
		return w.Write([]string{c.Account, c.Last, c.First,
			c.Business, Dollars(c.Balance), Dollars(c.LastPayment),
			fmt.Sprint(c.Meters)})
	})
	if err != nil {
		return t, err
	}
	w.Flush()
	return t, w.Error()
}

// Dollars writes cents as dollars: -5 is "-0.05".
func Dollars(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}
