package watch

import (
	"fmt"
	"regexp"
	"sync"
	"time"
)

// Meter counts what happened in the last while, for each page and side.
type Meter struct {
	Window time.Duration
	Slow   time.Duration // slower than this is slow

	mu      sync.Mutex
	minutes map[int64]map[[2]string]Tally
}

// Tally is how many there were, and how many went wrong.
type Tally struct{ All, Failed, Slow int }

const maxPages = 1000 // for one minute

var digits = regexp.MustCompile(`[0-9]+`)

// Page is the name that we count under: /bill/1001 becomes /bill/#.
func Page(method, path string) string {
	return method + " " + digits.ReplaceAllString(path, "#")
}

func (m *Meter) Add(at time.Time, page, side string, failed bool,
	took time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.minutes == nil {
		m.minutes = map[int64]map[[2]string]Tally{}
	}
	now := at.Unix() / 60
	if m.minutes[now] == nil {
		m.minutes[now] = map[[2]string]Tally{}
		for old := range m.minutes {
			if old < now-int64(m.Window/time.Minute) {
				delete(m.minutes, old)
			}
		}
	}
	key := [2]string{page, side}
	t, seen := m.minutes[now][key]
	if !seen && len(m.minutes[now]) >= maxPages {
		key[0] = "(other)"
		t = m.minutes[now][key]
	}
	t.All++
	if failed {
		t.Failed++
	}
	if took > m.Slow {
		t.Slow++
	}
	m.minutes[now][key] = t
}

// Last adds up the window that ends now.
func (m *Meter) Last(now time.Time, page, side string) Tally {
	m.mu.Lock()
	defer m.mu.Unlock()
	var sum Tally
	for minute, pages := range m.minutes {
		if minute > now.Add(-m.Window).Unix()/60 {
			t := pages[[2]string{page, side}]
			sum.All += t.All
			sum.Failed += t.Failed
			sum.Slow += t.Slow
		}
	}
	return sum
}

// Compare says whether the new side is doing as well as the old one.
func (m *Meter) Compare(now time.Time, page string,
	atLeast int) string {
	o, n := m.Last(now, page, "old"), m.Last(now, page, "new")
	verdict := "ok"
	switch {
	case o.All == 0 && n.All == 0:
		verdict = "NOBODY'S THERE"
	case o.All < atLeast || n.All < atLeast:
		verdict = "too few to say"
	case n.share(n.Failed) > o.share(o.Failed)+1:
		verdict = "NEW FAILS MORE"
	case n.share(n.Slow) > o.share(o.Slow)+1:
		verdict = "NEW IS SLOWER"
	}
	return fmt.Sprintf("%s\n  old %s\n  new %s\n  %s\n", page, o, n,
		verdict)
}

func (t Tally) share(n int) float64 {
	return 100 * float64(n) / float64(max(t.All, 1))
}

func (t Tally) String() string {
	return fmt.Sprintf("%6d requests, %5.1f%% failed, %5.1f%% slow",
		t.All, t.share(t.Failed), t.share(t.Slow))
}
