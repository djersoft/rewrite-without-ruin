package watch

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/djersoft/rewrite-without-ruin/ch03/billcalc"
	"github.com/djersoft/rewrite-without-ruin/ch04/billing"
	"github.com/djersoft/rewrite-without-ruin/ch09/front"
)

// logger leaves the times out, so that the tests can compare.
func logger(w io.Writer) *slog.Logger {
	return slog.New(Logs{slog.NewJSONHandler(w, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == "time" || a.Key == "ms" {
				return slog.Attr{}
			}
			return a
		}})})
}

func TestBothSidesShareANumber(t *testing.T) {
	var mu sync.Mutex
	var oldSaw []string
	old := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		oldSaw = append(oldSaw, r.Header.Get(Header))
		mu.Unlock()
		if r.URL.Path == "/broken" {
			w.WriteHeader(503)
		}
	}))
	defer old.Close()
	oldURL, err := url.Parse(old.URL)
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	log := logger(&out)
	// This page asks the old system for something, as in Chapter 9.
	account := http.HandlerFunc(func(w http.ResponseWriter,
		r *http.Request) {
		log.With("part", "account").InfoContext(r.Context(), "asking")
		req, err := http.NewRequestWithContext(r.Context(), "GET",
			old.URL+"/whoami", nil)
		if err != nil {
			t.Error(err)
			return
		}
		req.Header.Set(Header, r.Header.Get(Header))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Error(err)
			return
		}
		resp.Body.Close()
	})
	crash := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	})
	f := front.New(oldURL, map[string]http.Handler{
		"GET /account": New(account), "GET /crash": New(crash)})
	if err := f.SwitchOn("GET /account", "GET /crash"); err != nil {
		t.Fatal(err)
	}
	m := &Meter{Window: 15 * time.Minute, Slow: time.Minute}
	srv := httptest.NewServer(Front(log, m, f))
	defer srv.Close()

	get := func(path string) string {
		req, err := http.NewRequest("GET", srv.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set(Header, "from outside")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return ""
		}
		resp.Body.Close()
		return resp.Header.Get(Header)
	}
	id := get("/account")
	if len(id) != 16 || len(oldSaw) != 1 || oldSaw[0] != id {
		t.Errorf("we have %q, and the old one saw %q", id, oldSaw)
	}
	want := `{"level":"INFO","msg":"asking","part":"account",` +
		`"request":"` + id + `"}
{"level":"INFO","msg":"request","page":"GET /account","side":"new",` +
		`"status":200,"failed":false,"request":"` + id + `"}
`
	if out.String() != want {
		t.Errorf("got\n%swant\n%s", out.String(), want)
	}
	get("/bill/1001")
	get("/broken")
	get("/crash")
	srv.Close() // waits until they're all done
	now := time.Now()
	for _, c := range []struct {
		page, side string
		want       Tally
	}{
		{"GET /account", "new", Tally{All: 1}},
		{"GET /account", "old", Tally{}},
		{"GET /bill/#", "old", Tally{All: 1}},
		{"GET /broken", "old", Tally{All: 1, Failed: 1}},
	} {
		if got := m.Last(now, c.page, c.side); got != c.want {
			t.Errorf("%s %s: %+v", c.page, c.side, got)
		}
	}
	if got := m.Last(now, "GET /crash", "new"); got.All < 1 ||
		got.Failed != got.All {
		t.Errorf("a crash has to count as failed: %+v", got)
	}
}

func TestCompare(t *testing.T) {
	m := &Meter{Window: 15 * time.Minute, Slow: time.Second}
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	add := func(page, side string, n, failed, slow int) {
		for i := range n {
			took := 50 * time.Millisecond
			if i >= n-slow {
				took = 3 * time.Second
			}
			m.Add(start.Add(time.Duration(i)*time.Millisecond), page,
				side, i < failed, took)
		}
	}
	add("GET /account", "old", 9500, 19, 200)
	add("GET /account", "new", 500, 1, 2)
	add("GET /bill/#", "old", 9500, 10, 95)
	add("GET /bill/#", "new", 500, 15, 0)
	add("GET /move", "old", 90, 0, 0)
	add("GET /move", "new", 5, 1, 0)
	now := start.Add(10 * time.Minute)
	var got strings.Builder
	for _, page := range []string{"GET /account", "GET /bill/#",
		"GET /move", "POST /payment"} {
		got.WriteString(m.Compare(now, page, 100))
	}
	want := `GET /account
  old   9500 requests,   0.2% failed,   2.1% slow
  new    500 requests,   0.2% failed,   0.4% slow
  ok
GET /bill/#
  old   9500 requests,   0.1% failed,   1.0% slow
  new    500 requests,   3.0% failed,   0.0% slow
  NEW FAILS MORE
GET /move
  old     90 requests,   0.0% failed,   0.0% slow
  new      5 requests,  20.0% failed,   0.0% slow
  too few to say
POST /payment
  old      0 requests,   0.0% failed,   0.0% slow
  new      0 requests,   0.0% failed,   0.0% slow
  NOBODY'S THERE
`
	if got.String() != want {
		t.Error(got.String())
	}
	later := start.Add(16 * time.Minute)
	if n := m.Last(later, "GET /account", "old"); n.All != 0 {
		t.Error("that was too long ago", n)
	}
	m.Add(start.Add(time.Hour), "GET /", "old", false, 0)
	if len(m.minutes) != 1 {
		t.Error("old minutes stay in memory")
	}
}

func TestPulse(t *testing.T) {
	var p Pulse
	start := time.Date(2003, 8, 14, 14, 14, 0, 0, time.UTC)
	p.Expect(start, "alarms", 5*time.Minute)
	p.Expect(start, "nightly billing", 25*time.Hour)
	if q := p.Quiet(start.Add(5 * time.Minute)); q != nil {
		t.Error(q)
	}
	q := strings.Join(p.Quiet(start.Add(88*time.Minute)), "\n")
	if q != "alarms: nothing for 1h28m0s" {
		t.Error(q)
	}
	if err := p.Beat(start.Add(88*time.Minute), "alarms"); err != nil {
		t.Error(err)
	}
	if q := p.Quiet(start.Add(90 * time.Minute)); q != nil {
		t.Error(q)
	}
	if p.Beat(start, "alarmz") == nil {
		t.Error("a name with a typo should be noticed")
	}
}

func read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestOldLog(t *testing.T) {
	var out bytes.Buffer
	text := read(t, "../legacy/billchk-output.txt") + "SOMETHING ELSE\n"
	err := OldLog(context.Background(), logger(&out), "BILLCHK",
		strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != strings.Count(text, "\n") {
		t.Error("we lost some lines")
	}
	levels := map[string]int{}
	for _, line := range lines {
		var l struct{ Level, Side, Job string }
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			t.Fatal(err)
		}
		if l.Side != "old" || l.Job != "BILLCHK" {
			t.Error(line)
		}
		levels[l.Level]++
	}
	// 16 hydrants, and the line that isn't a message.
	if levels["INFO"] != 2 || levels["WARN"] != 17 {
		t.Error(levels)
	}
	if want := `{"level":"WARN","msg":"0040035 HAS CLASS F",` +
		`"side":"old","job":"BILLCHK","code":"BILL020"}`; lines[1] !=
		want {
		t.Error(lines[1])
	}
}

// A night where everything works, and all of the readings are in cubic
// feet instead of gallons: about 7.5 times too small.
func TestUnusual(t *testing.T) {
	average := func(shrink float64) float64 {
		var sum int64
		lines := strings.Fields(read(t,
			"../../ch04/legacy/night-readings.txt"))
		for _, line := range lines {
			r, err := billcalc.ParseReading(line)
			if err != nil {
				t.Fatal(err)
			}
			used := float64(billing.Usage(r)) / shrink
			r.Previous, r.Current = 0, int64(used)
			sum += billing.Current().Amount(r)
		}
		return float64(sum) / 100 / float64(len(lines))
	}
	good, wrong := average(1), average(7.48)
	before := []float64{good * 1.02, good * 0.97, good * 1.01,
		good * 0.99, good * 1.6, good}
	if err := Unusual("average bill", before, good, 0.2); err != nil {
		t.Error(err)
	}
	err := Unusual("average bill", before, wrong, 0.2)
	if err == nil || err.Error() !=
		"average bill is 19.17, and it's usually about 63.80" {
		t.Error(err)
	}
	if Unusual("average bill", before[:4], good, 0.2) == nil {
		t.Error("four nights aren't enough")
	}
}
