// Package decimal does arithmetic the way the old system does: exactly,
// until the result is stored in a field.
package decimal

import (
	"fmt"
	"math/big"
)

// Rounding says what happens to the digits that don't fit.
type Rounding int

const (
	Drop     Rounding = iota // what COBOL does unless it's told not to
	HalfUp                   // a half goes away from zero: ROUNDED
	HalfEven                 // a half goes to the even neighbor
)

// Field is a place to store a number, such as PIC S9(5)V99.
type Field struct {
	Digits   int // all of them, so 7 for S9(5)V99
	Decimals int
	Signed   bool
	Rounding Rounding
}

// Store returns what's in the field afterward, in its smallest unit: a
// field with two decimals gives you cents. It also says whether the
// number was too large, or lost its minus sign.
func (f Field) Store(x *big.Rat) (n int64, damaged bool) {
	unit := new(big.Rat).SetInt(pow10(f.Decimals))
	whole := round(Mul(x, unit), f.Rounding)
	if whole.Sign() < 0 && !f.Signed {
		whole.Neg(whole)
		damaged = true
	}
	// What doesn't fit on the left is cut off, like the hundreds here:
	// 123.45 in PIC 99V99 is 23.45.
	limit := pow10(f.Digits)
	if whole.CmpAbs(limit) >= 0 {
		whole.Rem(whole, limit)
		damaged = true
	}
	return whole.Int64(), damaged
}

// round turns x into a whole number.
func round(x *big.Rat, r Rounding) *big.Int {
	// Quo and Rem go toward zero, so this drops the fraction.
	whole, rest := new(big.Int).QuoRem(x.Num(), x.Denom(),
		new(big.Int))
	if r == Drop {
		return whole
	}
	twice := new(big.Int).Abs(rest)
	twice.Lsh(twice, 1)
	c := twice.Cmp(x.Denom())
	if c > 0 || c == 0 && (r == HalfUp || whole.Bit(0) == 1) {
		whole.Add(whole, big.NewInt(int64(x.Sign())))
	}
	return whole
}

func pow10(n int) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}

// Exact turns a number from the source code, such as "0.0042", into an
// exact value.
func Exact(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		panic(fmt.Sprintf("decimal: %q isn't a number", s))
	}
	return r
}

// Cents is an exact amount of money.
func Cents(n int64) *big.Rat { return big.NewRat(n, 100) }

// Mul, Add and Div don't change their arguments, unlike the methods in
// math/big.
func Mul(a, b *big.Rat) *big.Rat { return new(big.Rat).Mul(a, b) }
func Add(a, b *big.Rat) *big.Rat { return new(big.Rat).Add(a, b) }
func Div(a, b *big.Rat) *big.Rat { return new(big.Rat).Quo(a, b) }
