package cutover

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// evening is Tallow Creek's plan, with a clock that we can move.
type evening struct {
	now   time.Time
	said  []string
	plan  *Plan
	extra map[string]time.Duration // steps that take longer
	fail  map[string]error         // checks that go wrong
	stuck map[string]error         // steps that can't be undone
	open  map[string]bool          // which system takes changes
}

func newEvening() *evening {
	e := &evening{
		now:   time.Date(2027, 3, 13, 22, 0, 0, 0, time.UTC),
		extra: map[string]time.Duration{},
		fail:  map[string]error{},
		stuck: map[string]error{},
		open:  map[string]bool{"old": true},
	}
	step := func(name, who string, takes, undoing int,
		do, undo func()) Step {
		return Step{
			Name: name, Who: who,
			Takes:   time.Duration(takes) * time.Minute,
			Undoing: time.Duration(undoing) * time.Minute,
			Do: func(context.Context) error {
				e.now = e.now.Add(time.Duration(takes)*time.Minute +
					e.extra[name])
				do()
				return nil
			},
			Check: func(context.Context) error { return e.fail[name] },
			Undo: func(ctx context.Context) error {
				if err := errors.Join(ctx.Err(),
					e.stuck[name]); err != nil {
					return err
				}
				e.now = e.now.Add(time.Duration(undoing) * time.Minute)
				undo()
				return nil
			},
		}
	}
	nothing := func() {}
	open := func(which string, is bool) func() {
		return func() { e.open[which] = is }
	}
	e.plan = &Plan{
		OpenBy: time.Date(2027, 3, 14, 6, 0, 0, 0, time.UTC),
		Now:    func() time.Time { return e.now },
		Say:    func(s string) { e.said = append(e.said, s) },
		Steps: []Step{
			step("close the old system", "Operations", 10, 10,
				open("old", false), open("old", true)),
			step("copy the last changes", "Database", 45, 0,
				nothing, nothing),
			step("compare all accounts", "Developers", 60, 0,
				nothing, nothing),
			step("send staff to the new one", "Network", 10, 10,
				nothing, nothing),
			step("try the ten things", "Office", 45, 0,
				nothing, nothing),
			step("let the customers in", "Network", 10, 0,
				open("new", true), nil),
		},
	}
	e.plan.Steps[5].NoWay = true
	e.plan.Steps[5].Undo = nil
	return e
}

func (e *evening) want(t *testing.T, err, target error, open string) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Errorf("got %v, want %v", err, target)
	}
	for _, name := range []string{"old", "new"} {
		if e.open[name] != (name == open) {
			t.Errorf("%s is open: %v", name, e.open[name])
		}
	}
	if t.Failed() {
		t.Log(strings.Join(e.said, "\n"))
	}
}

func TestTimetable(t *testing.T) {
	e := newEvening()
	if err := e.plan.Ready(e.now); err != nil {
		t.Error(err)
	}
	want := `Start  Step                           Who        Done by
22:00  close the old system           Operations 05:50
22:10  copy the last changes          Database   05:50
22:55  compare all accounts           Developers 05:50
23:55  send staff to the new one      Network    05:40
00:05  try the ten things             Office     05:40
00:50  let the customers in           Network    no way back
`
	if got := e.plan.Timetable(e.now); got != want {
		t.Error(got)
	}
	late := e.now.Add(5*time.Hour + 30*time.Minute)
	err := e.plan.Ready(late)
	if err == nil || !strings.Contains(err.Error(),
		"try the ten things: if it fails, there's no time left") {
		t.Error(err)
	}
	e.plan.Steps[2].Undo = nil
	if e.plan.Ready(e.now) == nil {
		t.Error("a step without a way back should be noticed")
	}
}

// From ten in the evening until six is eight hours, but not on the
// night when the clocks go forward.
func TestShortNight(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	begin := time.Date(2027, 3, 13, 22, 0, 0, 0, chicago)
	open := time.Date(2027, 3, 14, 6, 0, 0, 0, chicago)
	if open.Sub(begin) != 7*time.Hour {
		t.Error(open.Sub(begin))
	}
}

func TestGoodNight(t *testing.T) {
	e := newEvening()
	e.want(t, e.plan.Run(context.Background()), nil, "new")
}

func TestComparisonFails(t *testing.T) {
	e := newEvening()
	e.fail["compare all accounts"] = errors.New("312 are different")
	e.want(t, e.plan.Run(context.Background()), ErrBack, "old")
	want := `22:00 close the old system: Operations begins
22:10 close the old system: done
22:10 copy the last changes: Database begins
22:55 copy the last changes: done
22:55 compare all accounts: Developers begins
23:55 compare all accounts: 312 are different
23:55 compare all accounts: undone
23:55 copy the last changes: undone
00:05 close the old system: undone
00:05 the old system is open`
	if got := strings.Join(e.said, "\n"); got != want {
		t.Error(got)
	}
}

// Nothing fails, but the copying takes much longer than it should.
func TestTooSlow(t *testing.T) {
	e := newEvening()
	e.extra["copy the last changes"] = 6*time.Hour + 30*time.Minute
	e.want(t, e.plan.Run(context.Background()), ErrBack, "old")
	if e.now.After(e.plan.OpenBy) {
		t.Error("we went back too late", e.now)
	}
	want := `05:25 copy the last changes: done
05:25 compare all accounts: too late to begin
05:25 copy the last changes: undone
05:35 close the old system: undone
05:35 the old system is open`
	if s := strings.Join(e.said, "\n"); !strings.HasSuffix(s, want) {
		t.Error(s)
	}

	// Even just before the last step, it can be too late.
	e = newEvening()
	e.extra["try the ten things"] = 5*time.Hour + 5*time.Minute
	e.want(t, e.plan.Run(context.Background()), ErrBack, "old")
}

func TestNoWayBack(t *testing.T) {
	e := newEvening()
	e.fail["let the customers in"] = errors.New("the page is slow")
	e.want(t, e.plan.Run(context.Background()), ErrStuck, "new")
	if s := strings.Join(e.said, "\n"); strings.Contains(s, "undone") {
		t.Error(s)
	}
}

func TestCannotUndo(t *testing.T) {
	e := newEvening()
	e.fail["try the ten things"] = errors.New("no bills")
	e.stuck["send staff to the new one"] = errors.New("no password")
	e.want(t, e.plan.Run(context.Background()), ErrStuck, "")
}

// Somebody presses Ctrl-C. It still has to go back properly.
func TestStopped(t *testing.T) {
	e := newEvening()
	ctx, cancel := context.WithCancel(context.Background())
	e.plan.Steps[1].Do = func(ctx context.Context) error {
		cancel()
		return ctx.Err()
	}
	e.want(t, e.plan.Run(ctx), ErrBack, "old")
}
