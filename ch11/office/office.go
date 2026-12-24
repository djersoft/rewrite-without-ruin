// Package office is a small pretend billing office, so that there's
// something to capture. It keeps its database in memory.
package office

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"sync"
	"time"

	"github.com/djersoft/rewrite-without-ruin/ch11/capture"
)

type account struct {
	balance  int // cents
	address  string
	notice   bool // the water will be shut off
	payments []payment
}

type payment struct {
	id     int
	amount int
	at     time.Time
}

// Office answers requests and changes its database.
type Office struct {
	// ForgetNotice leaves the shutoff notice on after a customer has
	// paid. It's the mistake that we're looking for.
	ForgetNotice bool

	mu       sync.Mutex
	accounts map[string]*account
	nextID   int
}

// Open makes an office with 500 accounts. Every tenth one has a shutoff
// notice. Payments are numbered from firstID.
func Open(firstID int) *Office {
	o := &Office{accounts: map[string]*account{}, nextID: firstID}
	for i := 0; i < 500; i++ {
		o.accounts[name(i)] = &account{balance: 40_00 + i*10,
			address: fmt.Sprintf("%d Mill Road", i+1),
			notice:  i%10 == 0}
	}
	return o
}

func name(i int) string { return strconv.Itoa(40000 + i) }

// System is how the recorder sees the office.
func (o *Office) System() capture.System {
	return capture.System{Call: o.call, Look: o.look}
}

func (o *Office) call(_ context.Context, q capture.Request) (
	capture.Fields, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	a := o.accounts[q.Account]
	if a == nil {
		return nil, fmt.Errorf("no account %s", q.Account)
	}
	switch q.Kind {
	case "balance":
	case "address":
		a.address = q.Fields["address"]
	case "pay":
		cents, err := strconv.Atoi(q.Fields["cents"])
		if err != nil || cents <= 0 {
			return nil, fmt.Errorf("bad amount")
		}
		a.balance -= cents
		a.payments = append(a.payments,
			payment{o.nextID, cents, time.Now()})
		o.nextID++
		if a.balance <= 0 && !o.ForgetNotice {
			a.notice = false
		}
	default:
		return nil, fmt.Errorf("can't do %q", q.Kind)
	}
	return capture.Fields{"balance": strconv.Itoa(a.balance)}, nil
}

func (o *Office) look(_ context.Context, number string) (
	map[string]capture.Fields, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	rows := map[string]capture.Fields{}
	a := o.accounts[number]
	if a == nil {
		return rows, nil
	}
	rows["account"] = capture.Fields{
		"balance": strconv.Itoa(a.balance),
		"address": a.address,
		"notice":  strconv.FormatBool(a.notice),
	}
	for i, p := range a.payments {
		rows[fmt.Sprintf("payment %d", i+1)] = capture.Fields{
			"id":    strconv.Itoa(p.id),
			"cents": strconv.Itoa(p.amount),
			"at":    p.at.Format(time.RFC3339Nano),
		}
	}
	return rows, nil
}

// Day is 2,000 requests: people look at their balance, pay part or all
// of what they owe, and move.
func Day() []capture.Request {
	r := rand.New(rand.NewSource(11))
	owed := map[int]int{}
	for i := 0; i < 500; i++ {
		owed[i] = 40_00 + i*10
	}
	var out []capture.Request
	for len(out) < 2000 {
		i := r.Intn(500)
		q := capture.Request{Account: name(i), Kind: "balance"}
		switch n := r.Intn(100); {
		case n < 5:
			q.Kind = "address"
			q.Fields = capture.Fields{"address": fmt.Sprintf(
				"%d Canal Street", 1+r.Intn(90))}
		case n < 40 && owed[i] > 0:
			cents := owed[i]
			if r.Intn(4) == 0 && cents > 10_00 {
				cents = 10_00
			}
			owed[i] -= cents
			q.Kind = "pay"
			q.Fields = capture.Fields{
				"cents": strconv.Itoa(cents)}
		}
		out = append(out, q)
	}
	return out
}
