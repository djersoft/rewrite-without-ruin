// Command billnight works out one night's bills. It reads the same file
// as the old BILLCALC and writes the same layout, to a different name.
package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"runtime/debug"

	"github.com/djersoft/rewrite-without-ruin/ch05/internal/billing"
	"github.com/djersoft/rewrite-without-ruin/ch05/internal/oldfiles"
)

func main() {
	in := flag.String("in", "READINGS", "file of meter readings")
	out := flag.String("out", "BILLS.NEW", "file of bills to write")
	flag.Parse()

	version := "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		version = versionOf(info)
	}
	if err := run(*in, *out, version); err != nil {
		fmt.Fprintln(os.Stderr, "billnight:", err)
		os.Exit(1)
	}
}

func run(in, out, version string) error {
	if _, err := os.Stat(out); !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s exists, or can't be checked", out)
	}
	data, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	readings, err := oldfiles.ReadReadings(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("%s: %w", in, err)
	}

	rates := billing.Current()
	var bills []billing.Bill
	var total billing.Cents
	for _, r := range readings {
		b := rates.Bill(r)
		bills = append(bills, b)
		total += b.Amount
	}

	var file bytes.Buffer
	if err := oldfiles.WriteBills(&file, bills); err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	record := fmt.Sprintf(
		"version: %s\ninput:   %s\nprint:   %x\nbills:   %d\n"+
			"total:   $%d.%02d\n",
		version, in, sum[:16], len(bills),
		total/100, total%100)
	if err := write(out+".run", []byte(record)); err != nil {
		return err
	}
	return write(out, file.Bytes())
}

// write puts the whole file in place at once, so that nobody ever sees
// half of it.
func write(name string, data []byte) error {
	tmp := name + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, name)
}

// versionOf says which commit the program was built from, shortened. Go
// records it when you build inside a git repository.
func versionOf(info *debug.BuildInfo) string {
	commit, changed := "unknown", ""
	for _, s := range info.Settings {
		switch {
		case s.Key == "vcs.revision":
			commit = s.Value[:min(12, len(s.Value))]
		case s.Key == "vcs.modified" && s.Value == "true":
			changed = " (with uncommitted changes)"
		}
	}
	return commit + changed
}
