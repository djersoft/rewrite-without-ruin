package speed

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func night(t testing.TB, n int) (readings, customers string) {
	t.Helper()
	data, err := os.ReadFile("../../ch04/legacy/night-readings.txt")
	if err != nil {
		t.Fatal(err)
	}
	var r, c strings.Builder
	if err := Make(string(data), n, &r, &c); err != nil {
		t.Fatal(err)
	}
	return r.String(), c.String()
}

var ways = []struct {
	name string
	run  Night
}{{"scan", Scan}, {"map", Map}, {"merge", Merge}}

// Being fast is no use if the answer's different.
func TestAllTheSame(t *testing.T) {
	readings, customers := night(t, 3000)
	var first string
	for _, w := range ways {
		for _, run := range []Night{w.run, Buffered(w.run)} {
			var out bytes.Buffer
			err := run(strings.NewReader(readings),
				strings.NewReader(customers), &out)
			if err != nil {
				t.Fatal(w.name, err)
			}
			if first == "" {
				first = out.String()
			}
			if out.String() != first || strings.Count(first, "\n") !=
				3000 {
				t.Errorf("%s is different", w.name)
			}
		}
	}
}

func TestMistakes(t *testing.T) {
	readings, customers := night(t, 10)
	lines := strings.SplitAfter(customers, "\n")
	missing := strings.Join(append(append([]string{}, lines[:4]...),
		lines[5:]...), "")
	for _, w := range ways {
		err := w.run(strings.NewReader(readings),
			strings.NewReader(missing), &bytes.Buffer{})
		if err == nil || err.Error() !=
			"account 1000004: no such customer" {
			t.Errorf("%s: %v", w.name, err)
		}
	}
	lines[2], lines[3] = lines[3], lines[2]
	err := Merge(strings.NewReader(readings),
		strings.NewReader(strings.Join(lines, "")), &bytes.Buffer{})
	if err == nil {
		t.Error("the files aren't sorted, and nobody noticed")
	}
}

func BenchmarkNight(b *testing.B) {
	readings, customers := night(b, 2000)
	for _, w := range ways {
		b.Run(w.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				var out bytes.Buffer
				err := w.run(strings.NewReader(readings),
					strings.NewReader(customers), &out)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
