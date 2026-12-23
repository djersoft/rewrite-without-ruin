// Command makenights writes three months of made-up meter readings, the
// same ones every time. Each customer's meter is read once every 31
// nights, and it goes on from where it was the last time.
package main

import (
	"fmt"
	"math/rand/v2"
	"time"
)

type meter struct {
	rate rune
	at   int
}

func main() {
	rnd := rand.New(rand.NewPCG(24, 2027))
	meters := map[int]*meter{}
	first := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	for night := range 92 {
		fmt.Println("=" + first.AddDate(0, 0, night).
			Format("2006-01-02"))
		// Sometimes, nobody could get to one of the meters.
		blank := -1
		if night >= 10 && (night == 10 || rnd.IntN(4) == 0) {
			blank = rnd.IntN(100)
		}
		for i := range 100 {
			account := 40001 + night%31*100 + i
			m := meters[account]
			if m == nil {
				m = &meter{'R', rnd.IntN(1_000_000)}
				switch n := rnd.IntN(100); {
				case account == 41877 || n < 10:
					m.rate = 'C'
				case n < 20:
					m.rate = 'S'
				case n < 21:
					m.rate = 'F'
				}
				meters[account] = m
			}
			if i == blank && m.rate != 'F' {
				fmt.Printf("%07d%c%06d      A\n", account, m.rate,
					m.at)
				continue
			}
			usage := 1000 + rnd.IntN(11000)
			switch m.rate {
			case 'C':
				usage = 5000 + rnd.IntN(120000)
			case 'F':
				usage = rnd.IntN(2000)
			}
			source := 'A'
			if rnd.IntN(20) == 0 {
				source = 'E'
			}
			now := (m.at + usage) % 1_000_000
			fmt.Printf("%07d%c%06d%06d%c\n", account, m.rate, m.at,
				now, source)
			m.at = now
		}
	}
}
