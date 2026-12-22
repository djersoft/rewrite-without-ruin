// Package fees works out late fees. It holds the old way of doing it,
// the new way, and what they have in common.
package fees

import (
	"context"
	"errors"
	"sync/atomic"
)

type Cents int64

// Overdue is what you need to know to work out a late fee.
type Overdue struct {
	Account int    // up to seven digits
	Class   string // R, C or S
	Days    int
	Balance Cents
}

// Calculator is what the rest of the program knows about late fees.
type Calculator interface {
	// Quote says what the fee would be.
	Quote(ctx context.Context, o Overdue) (Cents, error)
	// Charge works out the fee and records it for accounting.
	Charge(ctx context.Context, o Overdue) (Cents, error)
}

// ErrUnknownClass means that there's no fee for this class of customer.
var ErrUnknownClass = errors.New("unknown customer class")

// Switch is a Calculator that passes each call to the old one or the
// new one.
type Switch struct {
	Old, New Calculator
	useNew   atomic.Bool
}

func (s *Switch) UseNew(yes bool) { s.useNew.Store(yes) }

func (s *Switch) pick() Calculator {
	if s.useNew.Load() {
		return s.New
	}
	return s.Old
}

func (s *Switch) Quote(ctx context.Context, o Overdue) (Cents, error) {
	return s.pick().Quote(ctx, o)
}

func (s *Switch) Charge(ctx context.Context, o Overdue) (Cents, error) {
	return s.pick().Charge(ctx, o)
}
