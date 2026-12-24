// Command compare reads two capture files and says where the old and
// the new system disagree. It exits with 1 if they do, and with 2 if it
// couldn't compare them.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/djersoft/rewrite-without-ruin/ch11/capture"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, out, problems io.Writer) int {
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	fs.SetOutput(problems)
	ignore := fs.String("ignore", "", "fields that may differ")
	kinds := fs.String("kinds", "", "kinds that you expect to see")
	if fs.Parse(args) != nil {
		return 2
	}
	if fs.NArg() != 2 {
		fmt.Fprintln(problems, "usage: compare [flags] OLD NEW")
		return 2
	}
	var files [2][]capture.Result
	for i := range files {
		var err error
		if files[i], err = load(fs.Arg(i)); err != nil {
			fmt.Fprintln(problems, err)
			return 2
		}
	}
	skip := map[string]bool{}
	for _, f := range list(*ignore) {
		skip[f] = true
	}
	rep := capture.Compare(files[0], files[1], skip)
	if !rep.Print(out, list(*kinds)) {
		return 1
	}
	return 0
}

func load(name string) ([]capture.Result, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	res, err := capture.Read(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return res, nil
}

func list(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' })
}
