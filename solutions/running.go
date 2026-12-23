package solutions

import (
	"context"
	"crypto/sha256"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/djersoft/rewrite-without-ruin/ch13/rollout"
)

// Recent is Chapter 8, exercise 3: how many failures there have been in
// the last hour.
type Recent struct{ times []time.Time }

func (r *Recent) Add(now time.Time) int {
	r.times = append(r.times, now)
	for now.Sub(r.times[0]) > time.Hour {
		r.times = r.times[1:]
	}
	return len(r.times)
}

// Remember is Chapter 9, exercise 3. It keeps each answer from the old
// login for a few seconds.
type Remember struct {
	Ask  func(*http.Request) (string, error) // Login.Who
	Keep time.Duration
	Now  func() time.Time

	mu    sync.Mutex
	known map[[32]byte]answer
}

type answer struct {
	name  string
	until time.Time
}

func (m *Remember) Who(r *http.Request) (string, error) {
	cookies := strings.Join(r.Header["Cookie"], "; ")
	key := sha256.Sum256([]byte(cookies))
	now := m.Now()
	m.mu.Lock()
	a, ok := m.known[key]
	m.mu.Unlock()
	if ok && now.Before(a.until) {
		return a.name, nil
	}
	name, err := m.Ask(r)
	if err != nil {
		return "", err // don't remember a failure
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.known == nil {
		m.known = map[[32]byte]answer{}
	}
	for k, a := range m.known {
		if !now.Before(a.until) {
			delete(m.known, k)
		}
	}
	m.known[key] = answer{name, now.Add(m.Keep)}
	return name, nil
}

// Calls is Chapter 10, exercise 2: how often some Go code calls a
// function. A comment or a text with the same name doesn't count.
func Calls(code, name string) (int, error) {
	file, err := parser.ParseFile(token.NewFileSet(), "", code, 0)
	if err != nil {
		return 0, err
	}
	n := 0
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch f := call.Fun.(type) {
		case *ast.Ident: // oldFee(...)
			if f.Name == name {
				n++
			}
		case *ast.SelectorExpr: // legacy.oldFee(...)
			if f.Sel.Name == name {
				n++
			}
		}
		return true
	})
	return n, nil
}

var errSlow = errors.New("it took too long")

// Result is Chapter 13, exercise 2: a slow answer is a failure, too.
func Result(f *rollout.Flag, took time.Duration, err error) {
	if err == nil && took > 2*time.Second {
		err = errSlow
	}
	f.Result(err)
}

// Together is Chapter 13, exercise 3. Everybody in a family follows the
// same account, so they always move together.
func Together(p *rollout.Plan,
	family map[string]string) func(account string) bool {
	return func(account string) bool {
		if head, ok := family[account]; ok {
			account = head
		}
		return p.New(account)
	}
}

// GoNoGo is Chapter 21, exercise 3. Use it for the Do of a step that
// comes right before the one with no way back.
func GoNoGo(answers <-chan bool,
	wait time.Duration) func(context.Context) error {
	return func(ctx context.Context) error {
		select {
		case yes := <-answers:
			if yes {
				return nil
			}
			return errors.New("somebody said no")
		case <-time.After(wait):
			return errors.New("nobody answered")
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
