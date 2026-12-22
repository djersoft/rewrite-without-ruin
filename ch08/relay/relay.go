// Package relay passes messages from one system to another, and doesn't
// let one bad message hold up the rest.
package relay

import (
	"errors"
	"fmt"
	"time"
)

type Message struct {
	ID      int64
	Account string
	Sent    time.Time
	Body    string
}

// ErrUnavailable means that the other system can't be reached at the
// moment. There's nothing wrong with the message.
var ErrUnavailable = errors.New("unavailable")

// ErrTooMany means that so many messages have failed that the messages
// probably aren't the problem.
var ErrTooMany = errors.New("too many messages have failed")

// Parked is a message that we've set aside, and why.
type Parked struct {
	Message
	Reason string
}

// Relay keeps its lists in memory. A real one would keep them in a
// database.
type Relay struct {
	Deliver   func(Message) error
	MaxFailed int // stop when more accounts than this have a failure

	Parked []Parked
	failed map[string]int64 // account: the message that failed
	done   map[int64]bool
}

// Run delivers the messages in order. If one can't be delivered, it's
// set aside, along with any later ones for the same account.
func (r *Relay) Run(messages []Message) error {
	if r.done == nil {
		r.done = map[int64]bool{}
		r.failed = map[string]int64{}
	}
	for _, m := range messages {
		if r.done[m.ID] {
			continue // we've had this one before
		}
		if id, ok := r.failed[m.Account]; ok {
			r.park(m, fmt.Sprintf("waiting for message %d", id))
			continue
		}
		err := r.deliver(m)
		if errors.Is(err, ErrUnavailable) {
			return fmt.Errorf("message %d: %w", m.ID, err)
		}
		if err != nil {
			r.failed[m.Account] = m.ID
			r.park(m, err.Error())
			if len(r.failed) > r.MaxFailed {
				return fmt.Errorf("%w; the last one: %v",
					ErrTooMany, err)
			}
			continue
		}
		r.done[m.ID] = true
	}
	return nil
}

func (r *Relay) park(m Message, reason string) {
	r.done[m.ID] = true // it's on our list now
	r.Parked = append(r.Parked, Parked{m, reason})
}

// deliver turns a crash into an ordinary error, so that a message can't
// take the whole program down with it.
func (r *Relay) deliver(m Message) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("crashed: %v", p)
		}
	}()
	return r.Deliver(m)
}

// Retry tries everything that's been set aside for an account again, in
// the original order. Call it when the cause has been fixed.
func (r *Relay) Retry(account string) error {
	var again []Message
	var keep []Parked
	for _, p := range r.Parked {
		if p.Account == account {
			again = append(again, p.Message)
			delete(r.done, p.ID)
		} else {
			keep = append(keep, p)
		}
	}
	r.Parked = keep
	delete(r.failed, account)
	err := r.Run(again)
	if errors.Is(err, ErrUnavailable) {
		// We didn't get to the end, so put the rest back.
		for _, m := range again {
			if r.done[m.ID] {
				continue
			}
			if _, ok := r.failed[account]; !ok {
				r.failed[account] = m.ID
			}
			r.park(m, "not tried again yet")
		}
	}
	return err
}

// Backlog says how many messages have been set aside, and how long the
// oldest one has been waiting.
func (r *Relay) Backlog(now time.Time) (int, time.Duration) {
	var oldest time.Duration
	for _, p := range r.Parked {
		oldest = max(oldest, now.Sub(p.Sent))
	}
	return len(r.Parked), oldest
}
