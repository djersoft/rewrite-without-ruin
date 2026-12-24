// Command demo captures a pretend day at the billing office. It writes
// old.jsonl and new.jsonl, and then fixes the new system and plays the
// same day again into fixed.jsonl.
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/djersoft/rewrite-without-ruin/ch11/capture"
	"github.com/djersoft/rewrite-without-ruin/ch11/office"
)

func main() {
	dir := "."
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	if err := run(dir); err != nil {
		log.Fatal(err)
	}
}

func run(dir string) error {
	var files []*os.File
	var logs []*capture.Log
	for _, n := range []string{"old", "new", "fixed"} {
		f, err := os.Create(filepath.Join(dir, n+".jsonl"))
		if err != nil {
			return err
		}
		defer f.Close()
		files = append(files, f)
		logs = append(logs, capture.NewLog(f))
	}

	second := office.Open(900001)
	second.ForgetNotice = true
	r := &capture.Recorder{Old: office.Open(1).System(),
		New: second.System(), OldLog: logs[0], NewLog: logs[1],
		Timeout: time.Second}
	r.Start(4, 2000)
	for _, q := range office.Day() {
		if _, err := r.Handle(context.Background(), q); err != nil {
			return err
		}
		// A real client takes longer than this to ask again.
		r.Settle()
	}
	r.Close()

	if _, err := files[0].Seek(0, 0); err != nil {
		return err
	}
	captured, err := capture.Read(files[0])
	if err != nil {
		return err
	}
	capture.Replay(captured, office.Open(500001).System(),
		time.Second, logs[2])
	return errors.Join(logs[0].Err(), logs[1].Err(), logs[2].Err())
}
