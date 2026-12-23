// Package night runs a chain of nightly jobs. Each step reads files and
// writes files, and can be done by the old program or the new one.
package night

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Program does the work of one step. It reads and writes files in dir,
// under the names that the old system has always used.
type Program func(ctx context.Context, dir string) error

// Use says who does a step.
type Use int

const (
	Old  Use = iota // the old program
	Both            // the old one counts, and the new one is compared
	New             // the new one, and the old one if that fails
)

// Step is one link in the chain.
type Step struct {
	Name     string
	In, Out  []string // file names
	Old, New Program
	Use      Use
	Check    Program // looks at the output before anybody uses it
	Usual    time.Duration
	Limit    time.Duration // give up after this long; 0 is an hour
}

// Night is the whole chain, in order.
type Night struct {
	Dir   string
	Steps []Step
	Now   func() time.Time // time.Now, if it's nil
}

func (n *Night) now() time.Time {
	if n.Now == nil {
		return time.Now()
	}
	return n.Now()
}

// Run does whatever is left to do for this date. After a failure, fix
// the problem and run it again. It carries on from where it stopped.
func (n *Night) Run(ctx context.Context, date string) error {
	log, err := n.begin(date)
	if err != nil {
		return err
	}
	for _, s := range n.Steps {
		if log.did(s.Name) {
			continue
		}
		if err := n.inputs(log, s); err != nil {
			return fmt.Errorf("%s: %w", s.Name, err)
		}
		start := n.now()
		note, err := n.do(ctx, s)
		if err != nil {
			return fmt.Errorf("%s: %w", s.Name, err)
		}
		if err := log.add(n.Dir, s, note, n.now().Sub(start)); err !=
			nil {
			return err
		}
	}
	log.Finished = true
	return log.save(n.Dir)
}

// begin opens tonight's log, or starts a new one.
func (n *Night) begin(date string) (*Log, error) {
	log, err := ReadLog(n.Dir)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return &Log{Date: date, Files: map[string]string{}}, nil
	case err != nil:
		return nil, err
	case log.Date == date:
		return log, nil
	case !log.Finished:
		return nil, fmt.Errorf("the night of %s never finished",
			log.Date)
	}
	return &Log{Date: date, Files: map[string]string{},
		LastNight: log.Files}, nil
}

// inputs makes sure that every file that a step reads is tonight's.
func (n *Night) inputs(log *Log, s Step) error {
	for _, name := range s.In {
		sum, err := hash(filepath.Join(n.Dir, name))
		if err != nil {
			return err
		}
		known, ok := log.Files[name]
		switch {
		case ok && sum != known:
			return fmt.Errorf("%s has changed since it was made", name)
		case !ok && sum == log.LastNight[name]:
			return fmt.Errorf("%s is the same file as last night", name)
		}
		log.Files[name] = sum
	}
	return nil
}

// do runs a step, and returns a note for whoever reads the log.
func (n *Night) do(ctx context.Context, s Step) (string, error) {
	switch s.Use {
	case New:
		err := n.try(ctx, s, s.New, "")
		if err == nil {
			return "new", nil
		}
		note := fmt.Sprintf("old, because the new one failed: %v", err)
		return note, n.try(ctx, s, s.Old, "")
	case Both:
		if err := n.try(ctx, s, s.Old, ""); err != nil {
			return "", err
		}
		return "old, " + n.compare(ctx, s), nil
	}
	return "old", n.try(ctx, s, s.Old, "")
}

// compare runs the new program beside the old one. Whatever happens to
// it, the night goes on.
func (n *Night) compare(ctx context.Context, s Step) string {
	if err := n.try(ctx, s, s.New, ".NEW"); err != nil {
		return fmt.Sprintf("and the new one failed: %v", err)
	}
	for _, name := range s.Out {
		path := filepath.Join(n.Dir, name)
		a, err1 := hash(path)
		b, err2 := hash(path + ".NEW")
		if err := errors.Join(err1, err2); err != nil {
			return err.Error()
		}
		if a != b {
			return "and " + name + ".NEW is different"
		}
	}
	return "and the new one agrees"
}

// try runs a program in an empty folder, with copies of its input. Its
// output only comes out of there if everything went well.
func (n *Night) try(ctx context.Context, s Step, p Program,
	suffix string) error {
	work, err := os.MkdirTemp(n.Dir, "work-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	for _, name := range s.In {
		err := copyFile(filepath.Join(n.Dir, name),
			filepath.Join(work, name))
		if err != nil {
			return err
		}
	}
	limit := s.Limit
	if limit == 0 {
		limit = time.Hour
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	if err := p(ctx, work); err != nil {
		return err
	}
	for _, name := range s.Out {
		if _, err := os.Stat(filepath.Join(work, name)); err != nil {
			return fmt.Errorf("it didn't write %s", name)
		}
	}
	if s.Check != nil {
		if err := s.Check(ctx, work); err != nil {
			return err
		}
	}
	for _, name := range s.Out {
		err := os.Rename(filepath.Join(work, name),
			filepath.Join(n.Dir, name+suffix))
		if err != nil {
			return err
		}
	}
	return nil
}

// Forecast says when tonight will be finished, if the steps that are
// left take as long as they usually do.
func (n *Night) Forecast(log *Log) time.Time {
	end := n.now()
	for _, s := range n.Steps {
		if !log.did(s.Name) {
			end = end.Add(s.Usual)
		}
	}
	return end
}
