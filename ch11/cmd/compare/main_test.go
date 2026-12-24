package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	line := func(id, notice string) string {
		return `{"Request":{"ID":1,"Account":"40000","Kind":"pay"},` +
			`"Reply":{"balance":"0"},"Rows":{"payment 1":{"id":"` +
			id + `"},"account":{"notice":"` + notice + `"}}}` + "\n"
	}
	old := write("old", line("7", "false"))
	good := write("good", line("9", "false"))
	bad := write("bad", line("9", "true"))
	broken := write("broken", line("9", "true")+`{"Request":`)
	empty := write("empty", "")

	for _, c := range []struct {
		name string
		args []string
		code int
		says string
	}{
		{"match", []string{"-ignore", "payment.id", old, good}, 0, ""},
		{"id", []string{old, good}, 1,
			`payment 1.id: old "7", new "9"`},
		{"notice", []string{"-ignore", "payment.id", old, bad}, 1,
			`account.notice: old "false", new "true"`},
		{"not seen", []string{"-ignore", "payment.id", "-kinds",
			"pay,refund", old, good}, 1, "NOT SEEN"},
		{"half a line", []string{old, broken}, 2, "record 2"},
		{"no file", []string{old, dir + "/none"}, 2, "none"},
		{"one file", []string{old}, 2, "usage"},
		{"both empty", []string{empty, empty}, 1, ""},
	} {
		var out strings.Builder
		if code := run(c.args, &out, &out); code != c.code ||
			!strings.Contains(out.String(), c.says) {
			t.Errorf("%s: code %d\n%s", c.name, code, &out)
		}
	}
}
