package night

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Log is what happened tonight. It's saved after every step.
type Log struct {
	Date      string
	Finished  bool
	Steps     []Done
	Files     map[string]string // the SHA-256 of tonight's files
	LastNight map[string]string
}

// Done is a step that worked.
type Done struct {
	Name string
	Took time.Duration
	Note string
}

func (l *Log) did(name string) bool {
	for _, d := range l.Steps {
		if d.Name == name {
			return true
		}
	}
	return false
}

func (l *Log) add(dir string, s Step, note string,
	took time.Duration) error {
	for _, name := range s.Out {
		sum, err := hash(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		l.Files[name] = sum
	}
	l.Steps = append(l.Steps, Done{s.Name, took, note})
	return l.save(dir)
}

const logName = "NIGHT.json"

func (l *Log) save(dir string) error {
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(dir, logName)
	if err := os.WriteFile(path+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func ReadLog(dir string) (*Log, error) {
	data, err := os.ReadFile(filepath.Join(dir, logName))
	if err != nil {
		return nil, err
	}
	var l Log
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, err
	}
	return &l, nil
}

// Finished complains unless this date's night is finished. Run it from
// another machine, at the time when it has to be done.
func Finished(dir, date string) error {
	log, err := ReadLog(dir)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return errors.New("the nightly job has never run")
	case err != nil:
		return err
	case log.Date != date:
		return fmt.Errorf("the last night that ran was %s", log.Date)
	case !log.Finished:
		return fmt.Errorf("it isn't finished, steps done: %d",
			len(log.Steps))
	}
	return nil
}

// Command is a Program that runs an old program in the folder.
func Command(path string) Program {
	return func(ctx context.Context, dir string) error {
		cmd := exec.CommandContext(ctx, path)
		cmd.Dir = dir
		cmd.WaitDelay = 10 * time.Second
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%w: %s", err, bytes.TrimSpace(out))
		}
		return nil
	}
}

// Records is a Check for a file that should have between low and high
// lines in it.
func Records(name string, low, high int) Program {
	return func(_ context.Context, dir string) error {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		n := bytes.Count(data, []byte("\n"))
		if n < low || n > high {
			return fmt.Errorf("%s has %d records, and it should have"+
				" %d to %d", name, n, low, high)
		}
		return nil
	}
}

func hash(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(data)), nil
}

func copyFile(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}
