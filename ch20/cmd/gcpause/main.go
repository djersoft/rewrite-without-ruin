// Command gcpause keeps a lot of small things in memory, and measures
// how much work they are for the garbage collector.
package main

import (
	"fmt"
	"runtime"
	"slices"
	"time"
)

type unread struct{ Channel, Last, Count int64 }

const n = 5_000_000

func main() {
	if runtime.GOMAXPROCS(0) < 2 {
		fmt.Println("this needs two processors: one is for the lookups")
		return
	}
	fmt.Println(runtime.Version())
	pointers := make(map[int64]*unread, n)
	for i := range int64(n) {
		pointers[i] = &unread{Channel: i}
	}
	measure("with pointers", func(k int64) int64 {
		return pointers[k].Channel
	})
	pointers = nil

	values := make(map[int64]unread, n)
	for i := range int64(n) {
		values[i] = unread{Channel: i}
	}
	measure("without pointers", func(k int64) int64 {
		return values[k].Channel
	})
	runtime.KeepAlive(values)
}

// measure runs the collector five times, and looks things up meanwhile.
func measure(name string, look func(int64) int64) {
	runtime.GC()
	var took []time.Duration
	stop := make(chan bool)
	worst := make(chan time.Duration)
	go func() {
		var longest time.Duration
		for k := int64(0); ; k = (k + 7919) % n {
			select {
			case <-stop:
				worst <- longest
				return
			default:
			}
			start := time.Now()
			if look(k) != k {
				panic("wrong answer")
			}
			longest = max(longest, time.Since(start))
		}
	}()
	for range 5 {
		start := time.Now()
		runtime.GC()
		took = append(took, time.Since(start))
	}
	close(stop)
	slices.Sort(took)
	fmt.Printf("%-17s one collection takes %3d ms, slowest lookup "+
		"%.1f ms\n", name, took[2].Milliseconds(),
		float64((<-worst).Microseconds())/1000)
}
