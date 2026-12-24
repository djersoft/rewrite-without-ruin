package quirks

import (
	"strconv"
	"sync"
)

// OldWay is a mistake of the old system that other programs have
// learned to live with. Each of them gets it until it has been updated.
type OldWay struct {
	Name string
	Why  string // who needs it, and who decided

	mu    sync.Mutex
	ready map[string]bool
	times map[string]int
}

// Ready says that a client can take the right answer from now on. Call
// it with false to go back.
func (w *OldWay) Ready(client string, yes bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.ready == nil {
		w.ready = map[string]bool{}
	}
	w.ready[client] = yes
}

// Choose returns the old answer, unless the client is ready for the
// right one. A client that we don't know gets the old one.
func (w *OldWay) Choose(client, old, right string) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.ready[client] {
		return right
	}
	if old != right {
		if w.times == nil {
			w.times = map[string]int{}
		}
		w.times[client]++
	}
	return old
}

// StillUsed counts how often each client got a wrong answer on purpose
// since the last time that you asked.
func (w *OldWay) StillUsed() map[string]int {
	w.mu.Lock()
	defer w.mu.Unlock()
	times := w.times
	w.times = nil
	return times
}

// NoMinus is about customers who have paid too much.
var NoMinus = &OldWay{
	Name: "balance without a minus sign",
	Why: "The website and the phone line work around it. " +
		"Billing manager: keep it until both have been updated.",
}

// Balance is what we tell other programs about a balance in cents. The
// old system's field has no room for a sign, so -500 goes out as 500.
func Balance(client string, cents int64) string {
	right := strconv.FormatInt(cents, 10)
	old := strconv.FormatInt(max(cents, -cents), 10)
	return NoMinus.Choose(client, old, right)
}
