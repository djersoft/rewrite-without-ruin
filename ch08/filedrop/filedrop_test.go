package filedrop

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var monday = time.Date(2026, 12, 21, 1, 40, 0, 0, time.UTC)

func send(t *testing.T, dir string, number int, data string) {
	t.Helper()
	sent := monday.AddDate(0, 0, number-1)
	err := Send(dir, "READINGS", number, sent, []byte(data))
	if err != nil {
		t.Fatal(err)
	}
}

func change(t *testing.T, dir, name, data string) {
	t.Helper()
	err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644)
	if err != nil {
		t.Fatal(err)
	}
}

func TestReceive(t *testing.T) {
	for _, tt := range []struct {
		name    string
		arrange func(t *testing.T, dir string)
		handled string // after file 1
		want    string
	}{
		{"nothing new", func(t *testing.T, dir string) {},
			"", "file 2: not here yet"},
		{"the next two", func(t *testing.T, dir string) {
			send(t, dir, 3, "c\n")
			send(t, dir, 2, "b\n")
		}, "2 3", "file 4: not here yet"},
		{"no ready file yet", func(t *testing.T, dir string) {
			change(t, dir, "READINGS.000002", "half of i")
		}, "", "file 2: not here yet"},
		{"an empty file", func(t *testing.T, dir string) {
			send(t, dir, 2, "")
		}, "2", "file 3: not here yet"},
		{"cut short", func(t *testing.T, dir string) {
			send(t, dir, 2, "a\nb\nc\n")
			change(t, dir, "READINGS.000002", "a\nb\n")
		}, "", "file 2: 2 records, but 3 were sent"},
		{"changed", func(t *testing.T, dir string) {
			send(t, dir, 2, "a\nb\nc\n")
			change(t, dir, "READINGS.000002", "a\nX\nc\n")
		}, "", "file 2: it isn't the file that was sent"},
		{"a gap", func(t *testing.T, dir string) {
			send(t, dir, 3, "c\n")
		}, "", "file 2 is missing, but file 3 is here"},
		{"the same file again", func(t *testing.T, dir string) {
			send(t, dir, 1, "a\n")
		}, "", "file 2: not here yet"},
		{"sent again, but different", func(t *testing.T, dir string) {
			send(t, dir, 1, "z\n")
			send(t, dir, 2, "b\n")
		}, "", "file 1 was sent again, and it's different"},
	} {
		dir := t.TempDir()
		in := Inbox{Dir: dir, Name: "READINGS"}
		send(t, dir, 1, "a\n")
		var handled []string
		handle := func(c Control, data []byte) error {
			handled = append(handled, fmt.Sprint(c.Number))
			return nil
		}
		if err := in.Receive(handle); !errors.Is(err, ErrNotYet) {
			t.Fatal(err)
		}
		handled = nil
		tt.arrange(t, dir)
		err := in.Receive(handle)
		if err == nil || err.Error() != tt.want {
			t.Errorf("%s: %v", tt.name, err)
		}
		if got := strings.Join(handled, " "); got != tt.handled {
			t.Errorf("%s: handled %q", tt.name, got)
		}
	}
}

// If handling a file fails, it isn't marked as done.
func TestTryAgain(t *testing.T) {
	dir := t.TempDir()
	send(t, dir, 1, "a\n")
	in := Inbox{Dir: dir, Name: "READINGS"}
	tries := 0
	handle := func(Control, []byte) error {
		if tries++; tries == 1 {
			return errors.New("the database is down")
		}
		return nil
	}
	err := in.Receive(handle)
	if err == nil || err.Error() != "file 1: the database is down" {
		t.Error(err)
	}
	if err := in.Receive(handle); !errors.Is(err, ErrNotYet) {
		t.Error(err)
	}
	if tries != 2 || len(in.Done) != 1 {
		t.Errorf("%d tries, %d done", tries, len(in.Done))
	}
}

func TestOverdue(t *testing.T) {
	in := Inbox{Done: []Control{{Number: 1, Sent: monday}}}
	const every = 25 * time.Hour
	if in.Overdue(monday.Add(24*time.Hour), every) {
		t.Error("after 24 hours")
	}
	if !in.Overdue(monday.Add(26*time.Hour), every) {
		t.Error("after 26 hours")
	}
}
