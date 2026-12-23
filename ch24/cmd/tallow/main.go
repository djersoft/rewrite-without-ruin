// Command tallow runs three months of Tallow Creek's nights. Start it
// from the folder with go.mod in it: go run ./ch24/cmd/tallow
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/djersoft/rewrite-without-ruin/ch24/capstone"
)

func main() {
	dir := flag.String("nights", "ch24/legacy", "the kept nights")
	flag.Parse()
	nights, err := capstone.Load(*dir)
	if err == nil {
		err = capstone.Story(os.Stdout, nights)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "tallow:", err)
		os.Exit(1)
	}
}
