// Command makenight writes 2,000 made-up meter readings, the same ones
// every time. It stands in for a real night's file, which would have
// real customers in it.
package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	rnd := rand.New(rand.NewPCG(4, 2026))
	for i := range 2000 {
		account := 40001 + i // includes 0041877, the 1994 contract
		rate, usage := 'R', 1000+rnd.IntN(11000)
		switch n := rnd.IntN(100); {
		case account == 41877 || n < 10:
			rate, usage = 'C', 5000+rnd.IntN(120000)
		case n < 20:
			rate = 'S'
		case n < 21:
			rate, usage = 'F', rnd.IntN(2000)
		}
		source := 'A'
		if rnd.IntN(20) == 0 {
			source = 'E'
		}
		previous := rnd.IntN(1_000_000)
		current := (previous + usage) % 1_000_000
		fmt.Printf("%07d%c%06d%06d%c\n",
			account, rate, previous, current, source)
	}
}
