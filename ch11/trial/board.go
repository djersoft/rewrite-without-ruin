package trial

import (
	"fmt"
	"strings"
	"sync"
)

// Board keeps the score, for each kind of question.
type Board struct {
	mu       sync.Mutex
	counts   map[string]map[Outcome]int
	examples map[string][]string
}

const maxExamples = 5

func (b *Board) Add(kind string, o Outcome, note string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.counts == nil {
		b.counts = map[string]map[Outcome]int{}
		b.examples = map[string][]string{}
	}
	if b.counts[kind] == nil {
		b.counts[kind] = map[Outcome]int{}
	}
	b.counts[kind][o]++
	if note != "" && len(b.examples[kind]) < maxExamples {
		b.examples[kind] = append(b.examples[kind], note)
	}
}

func (b *Board) Count(kind string, o Outcome) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.counts[kind][o]
}

func (b *Board) Examples(kind string) []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.examples[kind]...)
}

// Report has a line for each kind that you expect to see, including
// the ones that haven't turned up.
func (b *Board) Report(kinds []string) string {
	var s strings.Builder
	for _, k := range kinds {
		same, diff := b.Count(k, Same), b.Count(k, Different)
		verdict := "ok so far"
		switch {
		case diff > 0:
			verdict = "DIFFERENT"
		case same == 0:
			verdict = "NOT SEEN"
		}
		fmt.Fprintf(&s, "%-24s%6d same%5d different  %s\n",
			k, same, diff, verdict)
	}
	return s.String()
}
