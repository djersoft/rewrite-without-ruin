// Command nightspeed runs one night of bills, and says how long it
// took.
//
//	nightspeed make night-readings.txt 300000
//	nightspeed merge
//	nightspeed -direct -profile cpu.out merge
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime/pprof"
	"strconv"
	"time"

	"github.com/djersoft/rewrite-without-ruin/ch20/speed"
)

func main() {
	direct := flag.Bool("direct", false, "write each line at once")
	profile := flag.String("profile", "", "write a CPU profile here")
	flag.Parse()
	if err := run(*direct, *profile, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "nightspeed:", err)
		os.Exit(1)
	}
}

func run(direct bool, profile string, args []string) (err error) {
	if len(args) == 3 && args[0] == "make" {
		return makeFiles(args[1], args[2])
	}
	ways := map[string]speed.Night{"scan": speed.Scan,
		"map": speed.Map, "merge": speed.Merge}
	if len(args) != 1 || ways[args[0]] == nil {
		return errors.New("say make, scan, map or merge")
	}
	night := ways[args[0]]
	if !direct {
		night = speed.Buffered(night)
	}
	if profile != "" {
		f, err := os.Create(profile)
		if err != nil {
			return err
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			return err
		}
		defer pprof.StopCPUProfile()
	}
	readings, err := os.Open("READINGS")
	if err != nil {
		return err
	}
	defer readings.Close()
	customers, err := os.Open("CUSTOMERS")
	if err != nil {
		return err
	}
	defer customers.Close()
	out, err := os.Create("PRINT")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, out.Close()) }()

	start := time.Now()
	if err := night(readings, customers, out); err != nil {
		return err
	}
	fmt.Printf("%.2f seconds\n", time.Since(start).Seconds())
	return nil
}

func makeFiles(night, count string) error {
	data, err := os.ReadFile(night)
	if err != nil {
		return err
	}
	n, err := strconv.Atoi(count)
	if err != nil {
		return err
	}
	readings, err := os.Create("READINGS")
	if err != nil {
		return err
	}
	customers, err := os.Create("CUSTOMERS")
	if err != nil {
		return errors.Join(err, readings.Close())
	}
	return errors.Join(speed.Make(string(data), n, readings, customers),
		readings.Close(), customers.Close())
}
