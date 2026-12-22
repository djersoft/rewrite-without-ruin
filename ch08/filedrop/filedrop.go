// Package filedrop passes numbered files from one system to another
// through a shared folder.
package filedrop

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Control describes a data file. It's written after the data, so when
// it's there, the data is complete.
type Control struct {
	Number  int       `json:"number"`
	Sent    time.Time `json:"sent"`
	Records int       `json:"records"`
	SHA256  string    `json:"sha256"`
}

func describe(number int, sent time.Time, data []byte) Control {
	return Control{
		Number:  number,
		Sent:    sent,
		Records: bytes.Count(data, []byte("\n")),
		SHA256:  fmt.Sprintf("%x", sha256.Sum256(data)),
	}
}

func dataName(name string, number int) string {
	return fmt.Sprintf("%s.%06d", name, number)
}

// Send puts a file in the folder: first the data, and then the control
// file that says it's ready.
func Send(dir, name string, number int, sent time.Time,
	data []byte) error {
	path := filepath.Join(dir, dataName(name, number))
	control, err := json.Marshal(describe(number, sent, data))
	if err != nil {
		return err
	}
	if err := write(path, data); err != nil {
		return err
	}
	return write(path+".ready", control)
}

func write(path string, data []byte) error {
	if err := os.WriteFile(path+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// Inbox is the receiving side. Done lists the files that we've dealt
// with, in order. The caller has to keep it somewhere safe.
type Inbox struct {
	Dir, Name string
	Done      []Control
}

// ErrNotYet means that the next file isn't complete yet.
var ErrNotYet = errors.New("not here yet")

func (in *Inbox) next() int {
	if len(in.Done) == 0 {
		return 1
	}
	return in.Done[len(in.Done)-1].Number + 1
}

// Receive handles every file that's ready, strictly in order. When
// there are no more, it returns ErrNotYet. Any other error needs a
// person.
func (in *Inbox) Receive(handle func(Control, []byte) error) error {
	if err := in.checkOldFiles(); err != nil {
		return err
	}
	for {
		number := in.next()
		control, data, err := in.read(number)
		if errors.Is(err, fs.ErrNotExist) {
			return in.missing(number)
		}
		if err != nil {
			return err
		}
		if err := handle(control, data); err != nil {
			return fmt.Errorf("file %d: %w", number, err)
		}
		in.Done = append(in.Done, control)
	}
}

// read returns a file that matches its control file.
func (in *Inbox) read(number int) (Control, []byte, error) {
	var c Control
	path := filepath.Join(in.Dir, dataName(in.Name, number))
	text, err := os.ReadFile(path + ".ready")
	if err != nil {
		return c, nil, err
	}
	if err := json.Unmarshal(text, &c); err != nil {
		return c, nil, fmt.Errorf("file %d: %w", number, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return c, nil, fmt.Errorf("file %d: %v", number, err)
	}
	got := describe(number, c.Sent, data)
	if got.Records != c.Records {
		return c, nil, fmt.Errorf("file %d: %d records, but %d were"+
			" sent", number, got.Records, c.Records)
	}
	if got.SHA256 != c.SHA256 || got.Number != c.Number {
		return c, nil, fmt.Errorf("file %d: it isn't the file that"+
			" was sent", number)
	}
	return c, data, nil
}

// missing works out whether the next file is late or lost. If a later
// one is here, it's lost.
func (in *Inbox) missing(number int) error {
	ready, err := filepath.Glob(filepath.Join(in.Dir,
		in.Name+".*.ready"))
	if err != nil {
		return err
	}
	for _, path := range ready {
		var n int
		_, err := fmt.Sscanf(filepath.Base(path), in.Name+".%d", &n)
		if err == nil && n > number {
			return fmt.Errorf("file %d is missing, but file %d is"+
				" here", number, n)
		}
	}
	return fmt.Errorf("file %d: %w", number, ErrNotYet)
}

// checkOldFiles makes sure that nobody has sent a file again with
// something else in it. The same file again is harmless.
func (in *Inbox) checkOldFiles() error {
	for _, old := range in.Done {
		c, _, err := in.read(old.Number)
		if errors.Is(err, fs.ErrNotExist) {
			continue // it's been tidied away
		}
		if err != nil {
			return err
		}
		if c.SHA256 != old.SHA256 {
			return fmt.Errorf("file %d was sent again, and it's"+
				" different", old.Number)
		}
	}
	return nil
}

// Overdue reports whether it's been too long since the last file was
// sent.
func (in *Inbox) Overdue(now time.Time, every time.Duration) bool {
	if len(in.Done) == 0 {
		return false
	}
	return now.Sub(in.Done[len(in.Done)-1].Sent) > every
}
