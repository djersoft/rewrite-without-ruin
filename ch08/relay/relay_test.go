package relay

import (
	"errors"
	"fmt"
	"strconv"
	"testing"
	"time"
)

var start = time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC)

// morning is 1,000 meter readings, sent ten seconds apart, for 200
// accounts. Somebody typed the letter O for a zero in number 300.
func morning() []Message {
	var ms []Message
	for i := 1; i <= 1000; i++ {
		body := fmt.Sprintf("%06d", 100_000+i)
		if i == 300 {
			body = "1OO300"
		}
		ms = append(ms, Message{
			ID:      int64(i),
			Account: fmt.Sprintf("%07d", 40_000+i%200),
			Sent:    start.Add(time.Duration(i) * 10 * time.Second),
			Body:    body,
		})
	}
	return ms
}

// meters is the system on the other side.
type meters struct {
	reading map[string]int
	count   int
}

func (o *meters) deliver(m Message) error {
	n, err := strconv.Atoi(m.Body)
	if err != nil {
		return fmt.Errorf("%q isn't a meter reading", m.Body)
	}
	o.reading[m.Account] = n
	o.count++
	return nil
}

func newMeters() *meters { return &meters{reading: map[string]int{}} }

// inOrder is the obvious way to do it: stop at the first problem, and
// start from the same place next time.
func inOrder(ms []Message, deliver func(Message) error) (int, error) {
	for i, m := range ms {
		if err := deliver(m); err != nil {
			return i, err
		}
	}
	return len(ms), nil
}

func TestTheObviousWayGetsStuck(t *testing.T) {
	old := newMeters()
	next := 0
	for restart := 0; restart < 5; restart++ {
		n, _ := inOrder(morning()[next:], old.deliver)
		next += n
	}
	if next != 299 || old.count != 299 {
		t.Errorf("%d delivered", old.count)
	}
}

func TestOneBadMessage(t *testing.T) {
	old := newMeters()
	r := Relay{Deliver: old.deliver, MaxFailed: 5}
	if err := r.Run(morning()); err != nil {
		t.Fatal(err)
	}
	if old.count != 996 {
		t.Errorf("%d delivered", old.count)
	}
	var got string
	for _, p := range r.Parked {
		got += fmt.Sprintf("%d %s: %s\n", p.ID, p.Account, p.Reason)
	}
	want := `300 0040100: "1OO300" isn't a meter reading
500 0040100: waiting for message 300
700 0040100: waiting for message 300
900 0040100: waiting for message 300
`
	if got != want {
		t.Errorf("got\n%s", got)
	}
	n, oldest := r.Backlog(start.Add(26 * time.Hour))
	if n != 4 || oldest != 25*time.Hour+10*time.Minute {
		t.Errorf("%d waiting, the oldest for %v", n, oldest)
	}

	// Sending everything again does no harm.
	if err := r.Run(morning()); err != nil || old.count != 996 {
		t.Errorf("%d delivered, %v", old.count, err)
	}

	// Somebody corrects the reading.
	r.Parked[0].Body = "100300"
	if err := r.Retry("0040100"); err != nil {
		t.Error(err)
	}
	if old.count != 1000 || len(r.Parked) != 0 ||
		old.reading["0040100"] != 100_900 {
		t.Errorf("%d delivered, reading %d", old.count,
			old.reading["0040100"])
	}
}

// If the other side goes away during a retry, nothing is lost.
func TestRetryIsInterrupted(t *testing.T) {
	old := newMeters()
	r := Relay{Deliver: old.deliver, MaxFailed: 5}
	if err := r.Run(morning()); err != nil {
		t.Fatal(err)
	}
	r.Parked[0].Body = "100300"
	r.Deliver = func(m Message) error {
		if m.ID == 700 {
			return ErrUnavailable
		}
		return old.deliver(m)
	}
	if err := r.Retry("0040100"); !errors.Is(err, ErrUnavailable) {
		t.Error(err)
	}
	if old.count != 998 || len(r.Parked) != 2 {
		t.Errorf("%d delivered, %d parked", old.count, len(r.Parked))
	}
	r.Deliver = old.deliver
	if err := r.Retry("0040100"); err != nil {
		t.Error(err)
	}
	if old.count != 1000 || len(r.Parked) != 0 {
		t.Errorf("%d delivered, %d parked", old.count, len(r.Parked))
	}
}

// If everything fails, the messages aren't the problem.
func TestTheOtherSideIsBroken(t *testing.T) {
	calls := 0
	r := Relay{MaxFailed: 5, Deliver: func(Message) error {
		calls++
		return errors.New("unknown column: reading")
	}}
	err := r.Run(morning())
	if !errors.Is(err, ErrTooMany) || err.Error() != "too many"+
		" messages have failed; the last one: unknown column: reading" {
		t.Errorf("got %v", err)
	}
	if calls != 6 || len(r.Parked) != 6 {
		t.Errorf("%d calls, %d parked", calls, len(r.Parked))
	}
}

func TestTheOtherSideIsAway(t *testing.T) {
	old := newMeters()
	away := true
	r := Relay{MaxFailed: 5, Deliver: func(m Message) error {
		if away && m.ID == 50 {
			return ErrUnavailable
		}
		return old.deliver(m)
	}}
	err := r.Run(morning())
	if err == nil || err.Error() != "message 50: unavailable" ||
		old.count != 49 || len(r.Parked) != 0 {
		t.Errorf("%v, %d delivered", err, old.count)
	}
	away = false
	if err := r.Run(morning()); err != nil || old.count != 996 {
		t.Errorf("%v, %d delivered", err, old.count)
	}
}

func TestACrashIsJustABadMessage(t *testing.T) {
	r := Relay{MaxFailed: 5, Deliver: func(m Message) error {
		_ = m.Body[6] // every body has six characters
		return nil
	}}
	if err := r.Run(morning()[:1]); err != nil {
		t.Error(err)
	}
	want := "crashed: runtime error: index out of range [6]" +
		" with length 6"
	if len(r.Parked) != 1 || r.Parked[0].Reason != want {
		t.Errorf("got %+v", r.Parked)
	}
}
