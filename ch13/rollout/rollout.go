// Package rollout decides who gets the new version, a few customers at
// a time.
package rollout

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"
	"sync/atomic"
)

// Plan says who gets the new version.
type Plan struct {
	Name    string // of the flag, such as "late-fee"
	Percent float64
	First   []string // these accounts always get the new version
	Never   []string // and these don't, whatever the percentage is
}

// New reports whether this account gets the new version. The answer is
// the same every time, until the plan changes.
func (p *Plan) New(account string) bool {
	switch {
	case p == nil || slices.Contains(p.Never, account):
		return false
	case slices.Contains(p.First, account):
		return true
	}
	return float64(bucket(p.Name, account)) < p.Percent*100
}

// bucket gives each account a fixed number from 0 to 9999. The name is
// part of it, so that each flag starts with different customers.
func bucket(name, account string) uint64 {
	sum := sha256.Sum256([]byte(name + "/" + account))
	return binary.BigEndian.Uint64(sum[:8]) % 10000
}

// Read reads a plan, and refuses anything that isn't complete.
func Read(in io.Reader) (*Plan, error) {
	var file struct {
		Name    string
		Percent *float64 // a pointer, to tell 0 from missing
		First   []string
		Never   []string
	}
	d := json.NewDecoder(in)
	d.DisallowUnknownFields()
	if err := d.Decode(&file); err != nil {
		return nil, err
	}
	switch {
	case file.Name == "":
		return nil, errors.New("the plan has no name")
	case file.Percent == nil:
		return nil, errors.New("the plan has no percentage")
	case *file.Percent < 0 || *file.Percent > 100:
		return nil, fmt.Errorf("%v isn't a percentage", *file.Percent)
	}
	return &Plan{file.Name, *file.Percent, file.First,
		file.Never}, nil
}

// Flag holds the plan that's in use. Without one, everybody gets the
// old version.
type Flag struct {
	name    string
	plan    atomic.Pointer[Plan]
	stopped atomic.Bool

	mu            sync.Mutex
	calls, failed int
}

func NewFlag(name string) *Flag { return &Flag{name: name} }

// Load changes the plan. If there's anything wrong with the new one, it
// keeps the one that it has.
func (f *Flag) Load(in io.Reader) error {
	p, err := Read(in)
	if err != nil {
		return fmt.Errorf("keeping the old plan: %w", err)
	}
	if p.Name != f.name {
		return fmt.Errorf("keeping the old plan: this one is for %q",
			p.Name)
	}
	f.plan.Store(p)
	return nil
}

func (f *Flag) New(account string) bool {
	return !f.stopped.Load() && f.plan.Load().New(account)
}

// Stop sends everybody to the old version, until somebody calls Resume.
func (f *Flag) Stop()   { f.stopped.Store(true) }
func (f *Flag) Resume() { f.stopped.Store(false) }

// Result is told how each call to the new version went. If more than 5
// in a hundred fail, it stops the rollout without waiting for a person.
func (f *Flag) Result(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if err != nil {
		f.failed++
	}
	if f.failed > 5 {
		f.Stop()
	}
	if f.calls == 100 || f.failed > 5 {
		f.calls, f.failed = 0, 0
	}
}
