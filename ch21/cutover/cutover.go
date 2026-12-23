// Package cutover runs the plan for the day when the new system takes
// over. If something goes wrong, it goes back while there's still time.
package cutover

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Step is one line of the plan. The work can be a program, or a person
// who presses a button and says that it's done.
type Step struct {
	Name    string
	Who     string
	Takes   time.Duration // measured in the rehearsal
	Do      func(context.Context) error
	Check   func(context.Context) error // did it really work?
	Undo    func(context.Context) error
	Undoing time.Duration // how long that takes
	NoWay   bool          // once this has begun, there's no way back
}

// Plan is the whole evening.
type Plan struct {
	Steps  []Step
	OpenBy time.Time // one of the systems has to be open by then
	Now    func() time.Time
	Say    func(string) // tells everybody what's happening
}

var (
	// ErrBack means that the old system is running again.
	ErrBack = errors.New("we went back to the old system")
	// ErrStuck means that people have to sort it out.
	ErrStuck = errors.New("this needs people")
)

// Ready looks for holes in the plan. Run it long before the day.
func (p *Plan) Ready(start time.Time) error {
	var errs []error
	at, back, wayBack := start, time.Duration(0), true
	for _, s := range p.Steps {
		if s.Do == nil || s.Check == nil || s.Who == "" {
			errs = append(errs, fmt.Errorf("%s: it needs somebody to"+
				" do it, and a check", s.Name))
		}
		wayBack = wayBack && !s.NoWay
		if wayBack && s.Undo == nil {
			errs = append(errs, fmt.Errorf("%s: how do we undo it?",
				s.Name))
		}
		at = at.Add(s.Takes)
		back += s.Undoing
		if wayBack && at.Add(back).After(p.OpenBy) {
			errs = append(errs, fmt.Errorf("%s: if it fails, there's"+
				" no time left to go back", s.Name))
		}
	}
	if at.After(p.OpenBy) {
		errs = append(errs, errors.New("the plan takes too long"))
	}
	return errors.Join(errs...)
}

// Timetable is the plan on one page. The last column says when each
// step has to be finished. If it isn't, we go back.
func (p *Plan) Timetable(start time.Time) string {
	var s strings.Builder
	at, back, wayBack := start, time.Duration(0), true
	fmt.Fprintf(&s, "%-6s %-30s %-10s %s\n", "Start", "Step", "Who",
		"Done by")
	for _, step := range p.Steps {
		wayBack = wayBack && !step.NoWay
		back += step.Undoing
		limit := "no way back"
		if wayBack {
			limit = p.OpenBy.Add(-back).Format("15:04")
		}
		fmt.Fprintf(&s, "%-6s %-30s %-10s %s\n", at.Format("15:04"),
			step.Name, step.Who, limit)
		at = at.Add(step.Takes)
	}
	return s.String()
}

// Run goes through the plan. It stops at the first thing that doesn't
// work, and goes back if it can.
func (p *Plan) Run(ctx context.Context) error {
	back := time.Duration(0)
	wayBack := true
	for i, s := range p.Steps {
		// Is there time to do this, and to undo it all if it fails?
		need := s.Takes
		if !s.NoWay {
			back += s.Undoing
			need += back
		}
		if wayBack && p.Now().Add(need).After(p.OpenBy) {
			p.say("%s: too late to begin", s.Name)
			return p.goBack(ctx, i-1, errors.New("no time left"))
		}
		wayBack = wayBack && !s.NoWay
		p.say("%s: %s begins", s.Name, s.Who)
		err := s.Do(ctx)
		if err == nil {
			err = s.Check(ctx)
		}
		switch {
		case err == nil:
			p.say("%s: done", s.Name)
		case wayBack:
			p.say("%s: %v", s.Name, err)
			return p.goBack(ctx, i, err) // it may be half done
		default:
			p.say("%s: %v", s.Name, err)
			return fmt.Errorf("%s: %w: %w", s.Name, ErrStuck, err)
		}
	}
	p.say("the new system is open")
	return nil
}

// goBack undoes the steps, beginning with the last one.
func (p *Plan) goBack(ctx context.Context, last int, why error) error {
	ctx = context.WithoutCancel(ctx) // don't stop halfway
	for i := last; i >= 0; i-- {
		s := p.Steps[i]
		if err := s.Undo(ctx); err != nil {
			p.say("%s: can't undo it: %v", s.Name, err)
			return fmt.Errorf("undoing %s: %w: %w", s.Name, ErrStuck,
				err)
		}
		p.say("%s: undone", s.Name)
	}
	p.say("the old system is open")
	return fmt.Errorf("%w: %w", ErrBack, why)
}

func (p *Plan) say(format string, a ...any) {
	p.Say(p.Now().Format("15:04 ") + fmt.Sprintf(format, a...))
}
