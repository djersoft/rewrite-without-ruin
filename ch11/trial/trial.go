// Package trial asks an old and a new version the same question. The
// caller always gets the old answer. The new one is only compared.
package trial

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Outcome is what came of one comparison.
type Outcome string

const (
	Same      Outcome = "same"
	Different Outcome = "different"
	Failed    Outcome = "failed"  // only one of them gave an error
	Late      Outcome = "late"    // the new one took too long
	Moved     Outcome = "moved"   // the data changed while we looked
	Skipped   Outcome = "skipped" // too many were already running
)

// Trial compares two versions. Q is the question and A the answer.
type Trial[Q any, A comparable] struct {
	Old, New func(context.Context, Q) (A, error)
	Kind     func(Q) string // which group a question belongs to
	Pick     func(Q) bool   // which ones to compare; nil means all
	Timeout  time.Duration  // for the new version
	Board    *Board

	slots chan struct{}
	wg    sync.WaitGroup
}

// Start sets how many comparisons can run at the same time.
func (t *Trial[Q, A]) Start(atOnce int) {
	t.slots = make(chan struct{}, atOnce)
}

// Wait waits for the comparisons that are still running.
func (t *Trial[Q, A]) Wait() { t.wg.Wait() }

// Ask returns what the old version says. The new one is asked
// afterward, in the background.
func (t *Trial[Q, A]) Ask(ctx context.Context, q Q) (A, error) {
	answer, err := t.Old(ctx, q)
	if t.Pick != nil && !t.Pick(q) {
		return answer, err
	}
	select {
	case t.slots <- struct{}{}:
	default:
		t.Board.Add(t.Kind(q), Skipped, "")
		return answer, err
	}
	t.wg.Add(1)
	go func() {
		defer t.wg.Done()
		defer func() { <-t.slots }()
		// The caller may be gone by now, and that's fine.
		t.compare(context.WithoutCancel(ctx), q, answer, err)
	}()
	return answer, err
}

func (t *Trial[Q, A]) compare(ctx context.Context, q Q, old A,
	oldErr error) {
	limited, cancel := context.WithTimeout(ctx, t.Timeout)
	defer cancel()
	answer, err := t.askNew(limited, q)

	outcome := Same
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		outcome = Late
	case (err == nil) != (oldErr == nil):
		outcome = Failed
	case err == nil && answer != old:
		outcome = Different
	}
	if outcome == Different {
		// Did the new one get it wrong, or has the data changed?
		again, err := t.Old(ctx, q)
		if err == nil && again != old {
			outcome = Moved
		}
	}
	note := ""
	if outcome != Same {
		note = fmt.Sprintf("%+v: old %v (%v), new %v (%v)", q, old,
			oldErr, answer, err)
	}
	t.Board.Add(t.Kind(q), outcome, note)
}

// askNew makes sure that a crash in the new version stays there.
func (t *Trial[Q, A]) askNew(ctx context.Context, q Q) (a A,
	err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("crashed: %v", p)
		}
	}()
	return t.New(ctx, q)
}
