package main

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/djersoft/rewrite-without-ruin/ch04/golden"
)

const legacy = "../../../ch04/legacy/"

func lines(t *testing.T, name string) []string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(data))
}

// The program, run from end to end on Chapter 4's night. Only the
// sixteen hydrants differ, and they're all billed nothing.
func TestNightMatchesTheOldSystem(t *testing.T) {
	out := filepath.Join(t.TempDir(), "BILLS.NEW")
	in := legacy + "night-readings.txt"
	if err := run(in, out, "test"); err != nil {
		t.Fatal(err)
	}
	diffs, err := golden.Compare(
		lines(t, legacy+"night-bills.txt"), lines(t, out),
		[]golden.Field{{Name: "account", From: 0, To: 7},
			{Name: "gallons", From: 7, To: 13},
			{Name: "amount", From: 13, To: 22}})
	if err != nil {
		t.Fatal(err)
	}
	readings := lines(t, in)
	for _, d := range diffs {
		if readings[d.Line-1][7] != 'F' || d.Got != "000000000" {
			t.Error(d)
		}
	}
	if len(diffs) != 16 {
		t.Errorf("%d differences, want 16", len(diffs))
	}

	record, err := os.ReadFile(out + ".run")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"version: test\n",
		"print:   7c7e74c28a14ca6738671f9650f5e89c\n",
		"bills:   2000\n", "total:   $126332.45\n",
	} {
		if !strings.Contains(string(record), want) {
			t.Errorf("no %q in:\n%s", want, record)
		}
	}
}

// One bad record means no output at all, not most of it.
func TestBadInputLeavesNothingBehind(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "READINGS")
	bad := "0010001R104200108400A\n0010002X104200108400A\n"
	if err := os.WriteFile(in, []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	err := run(in, filepath.Join(dir, "BILLS.NEW"), "test")
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("got %v", err)
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 1 {
		t.Errorf("left behind: %v", files)
	}
}

// It must never write over a file that's already there, least of all
// the old system's.
func TestRefusesToOverwrite(t *testing.T) {
	out := filepath.Join(t.TempDir(), "BILLS")
	if err := os.WriteFile(out, []byte("precious"), 0o644); err != nil {
		t.Fatal(err)
	}
	if run(legacy+"night-readings.txt", out, "test") == nil {
		t.Error("want an error")
	}
	if got, _ := os.ReadFile(out); string(got) != "precious" {
		t.Errorf("the file is now %q", got)
	}
}

func TestVersionOf(t *testing.T) {
	info := &debug.BuildInfo{Settings: []debug.BuildSetting{
		{Key: "vcs.revision", Value: "0123456789abcdef"},
		{Key: "vcs.modified", Value: "true"},
	}}
	want := "0123456789ab (with uncommitted changes)"
	if got := versionOf(info); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := versionOf(&debug.BuildInfo{}); got != "unknown" {
		t.Errorf("got %q", got)
	}
}
