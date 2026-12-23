// Package farewell helps with turning off an old system: who still uses
// it, what has to be kept, and what became of the disks.
package farewell

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/djersoft/rewrite-without-ruin/ch06/customers"
	"github.com/djersoft/rewrite-without-ruin/ch06/mainframe"
)

// Proof is what we write down about the old file before it goes.
type Proof struct {
	Records int
	SHA256  string // of the old file, exactly as it was
}

// Archive writes the old customer file as text, one customer on each
// line, so that people can read it without the old system.
func Archive(old io.Reader, page *mainframe.CodePage,
	out io.Writer) (Proof, error) {
	var p Proof
	sum := sha256.New()
	enc := json.NewEncoder(out)
	err := customers.Each(io.TeeReader(old, sum), page,
		func(c customers.Customer) error {
			p.Records++
			return enc.Encode(c)
		})
	p.SHA256 = fmt.Sprintf("%x", sum.Sum(nil))
	return p, err
}

// Check builds the old file again, from nothing but the archive. If
// it's the same, down to the last byte, then nothing got lost.
func Check(archive io.Reader, page *mainframe.CodePage, p Proof) error {
	n := 0
	sum := sha256.New()
	err := each(archive, func(c customers.Customer) error {
		n++
		record, err := customers.Encode(c, page)
		if err != nil {
			return fmt.Errorf("customer %s: %w", c.Account, err)
		}
		_, err = sum.Write(record)
		return err
	})
	if err != nil {
		return err
	}
	if n != p.Records {
		return fmt.Errorf("%d customers, and there were %d", n,
			p.Records)
	}
	if fmt.Sprintf("%x", sum.Sum(nil)) != p.SHA256 {
		return errors.New("the archive isn't the same as the old file")
	}
	return nil
}

// ErrNotFound means that the archive doesn't have this account.
var ErrNotFound = errors.New("no such account")

// Find is for the day when somebody asks about an old customer.
func Find(archive io.Reader, account string) (customers.Customer,
	error) {
	var found customers.Customer
	stop := errors.New("found it")
	err := each(archive, func(c customers.Customer) error {
		if c.Account == account {
			found = c
			return stop
		}
		return nil
	})
	switch {
	case errors.Is(err, stop):
		return found, nil
	case err != nil:
		return found, err
	}
	return found, ErrNotFound
}

func each(archive io.Reader, do func(customers.Customer) error) error {
	dec := json.NewDecoder(archive)
	dec.DisallowUnknownFields()
	for {
		var c customers.Customer
		err := dec.Decode(&c)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := do(c); err != nil {
			return err
		}
	}
}
