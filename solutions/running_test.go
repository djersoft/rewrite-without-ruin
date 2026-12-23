package solutions

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/djersoft/rewrite-without-ruin/ch09/front"
	"github.com/djersoft/rewrite-without-ruin/ch11/trial"
	"github.com/djersoft/rewrite-without-ruin/ch13/rollout"
	"github.com/djersoft/rewrite-without-ruin/ch21/cutover"
)

var ctx = context.Background()

func TestRecent(t *testing.T) {
	var r Recent
	start := time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC)
	var got []int
	for _, minutes := range []int{0, 30, 60, 61, 200} {
		got = append(got, r.Add(start.Add(
			time.Duration(minutes)*time.Minute)))
	}
	same(t, "8.3", got, "[1 2 3 3 1]")
}

func TestRemember(t *testing.T) {
	now := time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC)
	asked := 0
	old := map[string]string{"session=1": "ruth", "session=2": "sam"}
	m := &Remember{Keep: 5 * time.Second, Now: func() time.Time {
		return now
	}}
	m.Ask = front.Login{}.Who // it has the right shape
	m.Ask = func(r *http.Request) (string, error) {
		asked++
		if name, ok := old[r.Header.Get("Cookie")]; ok {
			return name, nil
		}
		return "", front.ErrNotLoggedIn
	}
	who := func(cookie, want string) {
		t.Helper()
		r := httptest.NewRequest("GET", "/account", nil)
		r.Header.Set("Cookie", cookie)
		if got, _ := m.Who(r); got != want {
			t.Errorf("%s: got %q, want %q", cookie, got, want)
		}
	}
	who("session=1", "ruth")
	who("session=1", "ruth")
	who("session=2", "sam")
	who("session=3", "")
	who("session=3", "")
	same(t, "asked", asked, 4)
	delete(old, "session=1") // she logs out
	now = now.Add(4 * time.Second)
	who("session=1", "ruth")
	now = now.Add(time.Second)
	who("session=1", "")
	who("session=2", "sam")
	same(t, "kept", len(m.known), 1)
}

func TestCalls(t *testing.T) {
	const code = `package p
// oldFee(1) isn't a call here.
var s = "oldFee(1)"
func f() int { return oldFee(oldFee(1)) + legacy.oldFee(2) }
func oldFee(n int) int { return n }`
	n, err := Calls(code, "oldFee")
	if err != nil {
		t.Fatal(err)
	}
	same(t, "10.2", []int{n, strings.Count(code, "oldFee(")}, "[3 6]")
}

// Chapter 11, exercise 1: put the new one where the old one was.
func TestReversedTrial(t *testing.T) {
	answers := func(n int64) func(context.Context, int) (int64, error) {
		return func(context.Context, int) (int64, error) {
			return n, nil
		}
	}
	tr := trial.Trial[int, int64]{Old: answers(2), New: answers(1),
		Kind: func(int) string { return "fee" }, Timeout: time.Second,
		Board: &trial.Board{}}
	tr.Start(1)
	got, err := tr.Ask(ctx, 7)
	tr.Wait()
	if got != 2 || err != nil ||
		tr.Board.Count("fee", trial.Different) != 1 {
		t.Error(got, err, tr.Board.Examples("fee"))
	}
}

func TestResult(t *testing.T) {
	plan := `{"Name": "late-fee", "Percent": 100}`
	for _, c := range []struct {
		took time.Duration
		on   bool
	}{{2 * time.Second, true}, {3 * time.Second, false}} {
		f := rollout.NewFlag("late-fee")
		if err := f.Load(strings.NewReader(plan)); err != nil {
			t.Fatal(err)
		}
		for range 6 {
			Result(f, c.took, nil)
		}
		same(t, "13.2", f.New("0040001"), c.on)
	}
}

func TestTogether(t *testing.T) {
	p := &rollout.Plan{Name: "late-fee", Percent: 50}
	// Two accounts that would be on different sides.
	if p.New("0040001") == p.New("0040003") {
		t.Fatal("choose two other accounts")
	}
	isNew := Together(p, map[string]string{"0040003": "0040001"})
	same(t, "13.3", isNew("0040003"), p.New("0040001"))
	same(t, "13.3", isNew("0040001"), p.New("0040001"))
	same(t, "13.3", isNew("0040005"), p.New("0040005"))
}

func TestGoNoGo(t *testing.T) {
	yes, no := make(chan bool, 1), make(chan bool, 1)
	yes <- true
	no <- false
	fine := func(context.Context) error { return nil }
	for name, c := range map[string]struct {
		answers chan bool
		want    error
	}{"yes": {yes, nil}, "no": {no, cutover.ErrBack},
		"silence": {make(chan bool), cutover.ErrBack}} {
		opened := false
		p := &cutover.Plan{
			Steps: []cutover.Step{
				{Name: "copy", Do: fine, Check: fine, Undo: fine},
				{Name: "go or no go", Undo: fine, Check: fine,
					Do: GoNoGo(c.answers, 20*time.Millisecond)},
				{Name: "open", NoWay: true, Check: fine,
					Do: func(context.Context) error {
						opened = true
						return nil
					}},
			},
			OpenBy: time.Now().Add(time.Hour), Now: time.Now,
			Say: func(string) {},
		}
		if err := p.Run(ctx); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
		same(t, name, opened, c.want == nil)
	}
}
