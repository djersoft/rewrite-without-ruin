package front

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// Counter counts requests by page, and by which side answered.
type Counter struct {
	mu sync.Mutex
	n  map[[2]string]int
}

const maxPages = 5000

var digits = regexp.MustCompile(`[0-9]+`)

// Add counts one request. Numbers in the path become #, so that
// /bill/1001 and /bill/1002 count as the same page.
func (c *Counter) Add(page, side string) {
	key := [2]string{digits.ReplaceAllString(page, "#"), side}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.n == nil {
		c.n = map[[2]string]int{}
	}
	if _, ok := c.n[key]; !ok && len(c.n) >= maxPages {
		key[0] = "(other)" // somebody's trying addresses at random
	}
	c.n[key]++
}

// Report lists the pages that one side has answered, busiest first.
func (c *Counter) Report(side string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var keys [][2]string
	for k := range c.n {
		if k[1] == side {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if c.n[a] != c.n[b] {
			return c.n[a] > c.n[b]
		}
		return a[0] < b[0]
	})
	var s strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&s, "%6d  %s\n", c.n[k], k[0])
	}
	return s.String()
}
