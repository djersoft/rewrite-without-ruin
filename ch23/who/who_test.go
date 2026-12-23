package who

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestTallowCreek(t *testing.T) {
	f, err := os.Open("tallow.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	topics, err := Read(f)
	if err != nil {
		t.Fatal(err)
	}
	leaving := map[string]time.Time{
		"Ruth": time.Date(2027, 6, 30, 0, 0, 0, 0, time.UTC)}
	var got strings.Builder
	for _, w := range Worries(topics, leaving) {
		fmt.Fprintf(&got, "%-22s %s\n", w.Topic, w.Why)
	}
	want := `server 10.0.4.17       nobody knows, and it isn't ` +
		`written down
starting again at 3am  Ruth leaves on June 30, and it isn't written down
year-end tax report    Ruth leaves on June 30
bank file              only Sam, and it isn't written down
new billing            only Ana
reading estimates      known, but not written down
`
	if got.String() != want {
		t.Error(got.String())
	}
}

func TestMistake(t *testing.T) {
	_, err := Read(strings.NewReader("# note\n\nbank file | Sam\n"))
	if err == nil || err.Error() != "line 3: it needs three parts" {
		t.Error(err)
	}
}
