package watch

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"slices"
	"sync"
	"time"
)

// Pulse notices when something has gone quiet.
type Pulse struct {
	mu    sync.Mutex
	every map[string]time.Duration
	last  map[string]time.Time
}

// Expect says that we want to hear from name at least this often. The
// time starts now, so it's also noticed if we never hear from it.
func (p *Pulse) Expect(now time.Time, name string,
	every time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.every == nil {
		p.every = map[string]time.Duration{}
		p.last = map[string]time.Time{}
	}
	p.every[name], p.last[name] = every, now
}

// Beat says that name is alive.
func (p *Pulse) Beat(now time.Time, name string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.every[name]; !ok {
		return fmt.Errorf("nobody's expecting %q", name)
	}
	p.last[name] = now
	return nil
}

// Quiet lists the ones that we should have heard from.
func (p *Pulse) Quiet(now time.Time) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	var quiet []string
	for name, every := range p.every {
		if d := now.Sub(p.last[name]); d > every {
			quiet = append(quiet, fmt.Sprintf("%s: nothing for %s",
				name, d.Round(time.Minute)))
		}
	}
	slices.Sort(quiet)
	return quiet
}

var message = regexp.MustCompile(`^([A-Z]{4}[0-9]{3})([IWE]) (.*)$`)

// OldLog turns the messages of the old programs into lines like ours.
// It keeps the ones that it doesn't understand.
func OldLog(ctx context.Context, log *slog.Logger, job string,
	r io.Reader) error {
	log = log.With("side", "old", "job", job)
	in := bufio.NewScanner(r)
	for in.Scan() {
		m := message.FindStringSubmatch(in.Text())
		if m == nil {
			log.WarnContext(ctx, in.Text(), "code", "unknown")
			continue
		}
		level := map[string]slog.Level{"I": slog.LevelInfo,
			"W": slog.LevelWarn, "E": slog.LevelError}[m[2]]
		log.Log(ctx, level, m[3], "code", m[1])
	}
	return in.Err()
}

// Unusual complains if today's number is far from what it has been. Far
// is a share of the usual one: 0.2 is 20% more or less.
func Unusual(name string, before []float64, today, far float64) error {
	if len(before) < 5 {
		return fmt.Errorf("%s: not enough to compare with", name)
	}
	sorted := slices.Clone(before)
	slices.Sort(sorted)
	usual := sorted[len(sorted)/2] // one odd day doesn't move it
	if today < usual*(1-far) || today > usual*(1+far) {
		return fmt.Errorf("%s is %.2f, and it's usually about %.2f",
			name, today, usual)
	}
	return nil
}
