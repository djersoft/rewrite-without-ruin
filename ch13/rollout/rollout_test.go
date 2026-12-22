package rollout

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/djersoft/rewrite-without-ruin/ch10/fees"
)

const customers = 300_000

func account(i int) string { return fmt.Sprintf("%07d", i) }

func count(p *Plan) int {
	n := 0
	for i := 1; i <= customers; i++ {
		if p.New(account(i)) {
			n++
		}
	}
	return n
}

// Raising the percentage only adds people.
func TestPercent(t *testing.T) {
	small := &Plan{Name: "late-fee", Percent: 1}
	large := &Plan{Name: "late-fee", Percent: 10}
	for i := 1; i <= customers; i++ {
		if small.New(account(i)) && !large.New(account(i)) {
			t.Fatalf("%d had it at 1%%, and lost it at 10%%", i)
		}
	}
	got := []int{count(&Plan{Name: "late-fee"}), count(small),
		count(large), count(&Plan{Name: "late-fee", Percent: 100})}
	want := []int{0, 2980, 30_237, customers}
	if !slices.Equal(got, want) {
		t.Errorf("got %d", got)
	}
}

// Throwing the dice for every request, instead of for every customer.
func TestDice(t *testing.T) {
	r := rand.New(rand.NewSource(13))
	both := 0
	for i := 0; i < 10_000; i++ {
		isNew := 0
		for visit := 0; visit < 10; visit++ {
			if r.Intn(100) < 10 {
				isNew++
			}
		}
		if isNew > 0 && isNew < 10 {
			both++
		}
	}
	if both != 6431 {
		t.Errorf("%d of 10,000 saw both versions", both)
	}
}

// Two flags at 10%: with the name in it, few customers get both.
func TestTwoFlags(t *testing.T) {
	a := &Plan{Name: "late-fee", Percent: 10}
	b := &Plan{Name: "new-bill", Percent: 10}
	n := 0
	for i := 1; i <= customers; i++ {
		if a.New(account(i)) && b.New(account(i)) {
			n++
		}
	}
	if n != 3072 {
		t.Errorf("%d customers get both", n)
	}
}

func TestLists(t *testing.T) {
	p := &Plan{Name: "late-fee", Percent: 100, Never: []string{"1"}}
	if p.New("1") || !p.New("2") {
		t.Error("Never doesn't work")
	}
	p = &Plan{Name: "late-fee", First: []string{"1"}}
	if !p.New("1") || p.New("2") {
		t.Error("First doesn't work")
	}
}

func TestLoad(t *testing.T) {
	f := NewFlag("late-fee")
	if f.New("0040001") {
		t.Error("new without a plan")
	}
	load := func(s string) error { return f.Load(strings.NewReader(s)) }
	if err := load(`{"Name": "late-fee", "Percent": 100}`); err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		`{"Name": "late-fee"}`:                  "no percentage",
		`{"Name": "late-fee", "Percent": null}`: "no percentage",
		`{"Name": "", "Percent": 5}`:            "no name",
		`{"Name": "late-fee", "Percent": 500}`:  "isn't a percentage",
		`{"Name": "late-fee", "Procent": 5}`:    "unknown field",
		`{"Name": "new-bill", "Percent": 5}`:    "this one is for",
		``:                                      "EOF",
	} {
		err := load(in)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", in, err)
		}
		if !f.New("0040001") {
			t.Errorf("%s: changed the plan", in)
		}
	}
	f.Stop()
	if f.New("0040001") {
		t.Error("still new after Stop")
	}
	f.Resume()
	if !f.New("0040001") {
		t.Error("still old after Resume")
	}
}

// fixed always charges the same.
type fixed struct {
	fees.Calculator
	fee fees.Cents
	err error
}

func (f fixed) Quote(context.Context, fees.Overdue) (fees.Cents,
	error) {
	return f.fee, f.err
}

func (f fixed) Charge(context.Context, fees.Overdue) (fees.Cents,
	error) {
	return f.fee, f.err
}

// The new version is broken. How many people notice?
func TestStopsByItself(t *testing.T) {
	flag := NewFlag("late-fee")
	flag.plan.Store(&Plan{Name: "late-fee", Percent: 10})
	f := Fees{Old: fixed{fee: 50}, Flag: flag,
		New: fixed{err: errors.New("no such table")}}
	noticed, last := 0, 0
	for i := 1; i <= 10_000; i++ {
		c, isNew := f.For(i)
		_, err := c.Quote(context.Background(), fees.Overdue{})
		if isNew {
			flag.Result(err)
		}
		if err != nil {
			noticed++
			last = i
		}
	}
	if noticed != 6 || last != 57 {
		t.Errorf("%d people noticed, the last was %d", noticed, last)
	}
}

// The plan changes between the quote and the charge.
func TestDecideOnce(t *testing.T) {
	flag := NewFlag("late-fee")
	f := Fees{Old: fixed{fee: 50}, New: fixed{fee: 100}, Flag: flag}
	ctx := context.Background()
	run := func(once bool) (quote, charge fees.Cents) {
		flag.plan.Store(nil)
		c, _ := f.For(40024)
		quote, _ = c.Quote(ctx, fees.Overdue{})
		flag.plan.Store(&Plan{Name: "late-fee", Percent: 100})
		if !once {
			c, _ = f.For(40024)
		}
		charge, _ = c.Charge(ctx, fees.Overdue{})
		return quote, charge
	}
	if q, c := run(false); q != 50 || c != 100 {
		t.Errorf("asking twice: %d and %d", q, c)
	}
	if q, c := run(true); q != 50 || c != 50 {
		t.Errorf("asking once: %d and %d", q, c)
	}
}
