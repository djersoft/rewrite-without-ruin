package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/djersoft/rewrite-without-ruin/ch11/capture"
)

func read(t *testing.T, name string) []capture.Result {
	t.Helper()
	f, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out, err := capture.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// The numbers in the book come from here.
func TestDay(t *testing.T) {
	dir := t.TempDir()
	if err := run(dir); err != nil {
		t.Fatal(err)
	}
	old := read(t, filepath.Join(dir, "old.jsonl"))
	newer := read(t, filepath.Join(dir, "new.jsonl"))
	fixed := read(t, filepath.Join(dir, "fixed.jsonl"))
	if len(old) != 2000 || len(newer) != 2000 || len(fixed) != 2000 {
		t.Fatal(len(old), len(newer), len(fixed))
	}

	replies := 0
	for i := range old {
		if old[i].Reply["balance"] == newer[i].Reply["balance"] &&
			old[i].Err == newer[i].Err {
			replies++
		}
	}
	if replies != 2000 {
		t.Errorf("only %d replies are the same", replies)
	}

	all := capture.Compare(old, newer, nil)
	skip := map[string]bool{"payment.id": true, "payment.at": true}
	rep := capture.Compare(old, newer, skip)
	kinds := []string{"address", "balance", "pay", "refund"}
	w := testWriter{t}
	if all.Print(w, kinds) || rep.Print(w, kinds) {
		t.Error("the mistake wasn't found")
	}
	if g := rep["pay"]; g.Different == 0 || g.NoRows != 0 {
		t.Errorf("%+v", g)
	}
	again := capture.Compare(old, fixed, skip)
	if !again.Print(w, kinds[:3]) {
		t.Error("the fixed one should match")
	}
}

type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) {
	w.t.Logf("%s", p)
	return len(p), nil
}
