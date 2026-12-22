package fees

import (
	"context"
	"fmt"
	"os"
)

// New does the same as FEECALC, in Go.
type New struct {
	Log string // the path of FEELOG
}

func (c New) Quote(_ context.Context, o Overdue) (Cents, error) {
	return fee(o)
}

func (c New) Charge(_ context.Context, o Overdue) (Cents, error) {
	f, err := fee(o)
	if err != nil {
		return 0, err
	}
	return f, c.record(o.Account, f)
}

func fee(o Overdue) (Cents, error) {
	if o.Class != "R" && o.Class != "C" && o.Class != "S" {
		return 0, ErrUnknownClass
	}
	if o.Days <= 15 || o.Balance < 5_00 {
		return 0, nil
	}
	rate := Cents(15)
	if o.Days > 60 {
		rate = 25
	}
	f := o.Balance * rate / 1000 // drops the rest, as the old one does
	f = min(max(f, 1_00), 250_00)
	if o.Class == "S" {
		f /= 2 // after the minimum, so a senior can pay 50 cents
	}
	return f, nil
}

// record adds a line to FEELOG, which accounting reads every night.
func (c New) record(account int, f Cents) error {
	file, err := os.OpenFile(c.Log,
		os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(file, "%07d%07d\n", account, f)
	if err2 := file.Close(); err == nil {
		err = err2
	}
	return err
}
