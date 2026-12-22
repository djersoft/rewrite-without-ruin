package trial

import (
	"context"
	"errors"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/djersoft/rewrite-without-ruin/ch10/fees"
)

type quote = func(context.Context, fees.Overdue) (fees.Cents, error)

// old is Chapter 10's fee, which gives the same answers as the COBOL
// program.
var old quote = fees.New{}.Quote

// second is what you'd have after fixing the rounding in the first
// draft. The senior discount still comes before the minimum.
func second(_ context.Context, o fees.Overdue) (fees.Cents, error) {
	if o.Days <= 15 || o.Balance < 5_00 {
		return 0, nil
	}
	rate := fees.Cents(15)
	if o.Days > 60 {
		rate = 25
	}
	f := o.Balance * rate / 1000
	if o.Class == "S" {
		f /= 2
	}
	return min(max(f, 1_00), 250_00), nil
}

func kind(o fees.Overdue) string {
	name := map[string]string{"R": "residential", "C": "commercial",
		"S": "senior"}[o.Class]
	switch {
	case o.Days <= 15:
		return name + ", not late yet"
	case o.Days <= 60:
		return name + ", late"
	}
	return name + ", very late"
}

var kinds = []string{
	"residential, not late yet", "residential, late",
	"residential, very late",
	"commercial, not late yet", "commercial, late",
	"commercial, very late",
	"senior, not late yet", "senior, late", "senior, very late",
}

// day is 10,000 quotes. Most are for ordinary customers who are a
// little late, as they would be on any real day.
func day() []fees.Overdue {
	r := rand.New(rand.NewSource(11))
	var out []fees.Overdue
	for i := 0; i < 10_000; i++ {
		o := fees.Overdue{Account: 40000 + i, Class: "R",
			Days:    1 + r.Intn(40),
			Balance: fees.Cents(20_00 + r.Intn(180_00))}
		switch n := r.Intn(100); {
		case n < 4:
			o.Class = "S"
		case n < 12:
			o.Class = "C"
			o.Balance *= 10
		}
		if r.Intn(100) == 0 {
			o.Days = 61 + r.Intn(200)
		}
		out = append(out, o)
	}
	return out
}

func newTrial(newer quote) *Trial[fees.Overdue, fees.Cents] {
	t := &Trial[fees.Overdue, fees.Cents]{Old: old, New: newer,
		Kind: kind, Timeout: time.Second, Board: &Board{}}
	t.Start(10_000)
	return t
}

func ask(t *testing.T, tr *Trial[fees.Overdue, fees.Cents],
	questions []fees.Overdue) {
	t.Helper()
	for _, q := range questions {
		got, err := tr.Ask(context.Background(), q)
		want, wantErr := old(context.Background(), q)
		if got != want || err != wantErr {
			t.Fatalf("the caller got %d, %v", got, err)
		}
	}
	tr.Wait()
}

func TestBoard(t *testing.T) {
	all := newTrial(second)
	ask(t, all, day())
	want := `
residential, not late yet  3267 same    0 different  ok so far
residential, late         5451 same    0 different  ok so far
residential, very late      85 same    0 different  ok so far
commercial, not late yet   263 same    0 different  ok so far
commercial, late           532 same    0 different  ok so far
commercial, very late        5 same    0 different  ok so far
senior, not late yet       121 same    0 different  ok so far
senior, late               108 same  163 different  DIFFERENT
senior, very late            2 same    3 different  DIFFERENT
`
	if got := "\n" + all.Board.Report(kinds); got != want {
		t.Errorf("got%s", got)
	}

	fixed := newTrial(old)
	ask(t, fixed, day())
	for _, k := range kinds {
		if fixed.Board.Count(k, Different) != 0 {
			t.Errorf("%s: different", k)
		}
	}
}

// There are 100 ways to take every hundredth quote. How many of those
// samples would have told us that something's wrong?
func TestSamples(t *testing.T) {
	missed, notSeen := 0, 0
	for n := 0; n < 100; n++ {
		tr := newTrial(second)
		tr.Pick = func(o fees.Overdue) bool {
			return o.Account%100 == n
		}
		ask(t, tr, day())
		different := 0
		for _, k := range kinds {
			different += tr.Board.Count(k, Different)
		}
		if different == 0 {
			missed++
		}
		if tr.Board.Count("senior, very late", Same)+
			tr.Board.Count("senior, very late", Different) == 0 {
			notSeen++
		}
	}
	if missed != 18 || notSeen != 95 {
		t.Errorf("%d missed it, %d saw no very late seniors", missed,
			notSeen)
	}

	// Taking all of the rare ones, and a few of the others.
	tr := newTrial(second)
	tr.Pick = func(o fees.Overdue) bool {
		return o.Class == "S" || o.Days > 60 || o.Account%100 == 0
	}
	ask(t, tr, day())
	total := 0
	for _, k := range kinds {
		total += tr.Board.Count(k, Same) + tr.Board.Count(k, Different)
	}
	late := tr.Board.Count("senior, late", Different)
	veryLate := tr.Board.Count("senior, very late", Different)
	if total != 583 || late != 163 || veryLate != 3 {
		t.Errorf("%d compared, %d and %d different", total, late,
			veryLate)
	}
}

// The person who asked doesn't wait for the new version, however slow
// it is.
func TestSlow(t *testing.T) {
	hang := func(ctx context.Context, _ fees.Overdue) (fees.Cents,
		error) {
		<-ctx.Done()
		return 0, ctx.Err()
	}
	tr := newTrial(hang)
	tr.Timeout = 2 * time.Second
	tr.Start(10)
	start := time.Now()
	for _, q := range day()[:100] {
		if _, err := tr.Ask(context.Background(), q); err != nil {
			t.Fatal(err)
		}
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("the callers waited %v", took)
	}
	tr.Wait()
	late, skipped := 0, 0
	for _, k := range kinds {
		late += tr.Board.Count(k, Late)
		skipped += tr.Board.Count(k, Skipped)
	}
	if late != 10 || skipped != 90 {
		t.Errorf("%d late, %d skipped", late, skipped)
	}
}

func TestCrash(t *testing.T) {
	tr := newTrial(func(context.Context, fees.Overdue) (fees.Cents,
		error) {
		panic("index out of range")
	})
	q := fees.Overdue{Account: 1, Class: "S", Days: 45, Balance: 10_00}
	ask(t, tr, []fees.Overdue{q})
	want := "{Account:1 Class:S Days:45 Balance:1000}: old 50 (<nil>)," +
		" new 0 (crashed: index out of range)"
	got := tr.Board.Examples("senior, late")
	if tr.Board.Count("senior, late", Failed) != 1 || got[0] != want {
		t.Errorf("got %q", got)
	}
}

// If both of them say no, they agree.
func TestBothFail(t *testing.T) {
	tr := newTrial(func(context.Context, fees.Overdue) (fees.Cents,
		error) {
		return 0, errors.New("no such class")
	})
	ask(t, tr, []fees.Overdue{{Account: 1, Class: "X", Days: 45,
		Balance: 10_00}})
	if tr.Board.Count(", late", Same) != 1 {
		t.Error("should be the same")
	}
}

// The caller hanging up doesn't stop the comparison.
func TestCallerLeaves(t *testing.T) {
	tr := newTrial(func(ctx context.Context, o fees.Overdue) (
		fees.Cents, error) {
		time.Sleep(20 * time.Millisecond)
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		return old(ctx, o)
	})
	ctx, cancel := context.WithCancel(context.Background())
	q := day()[0]
	if _, err := tr.Ask(ctx, q); err != nil {
		t.Fatal(err)
	}
	cancel()
	tr.Wait()
	if tr.Board.Count(kind(q), Same) != 1 {
		t.Error(tr.Board.Examples(kind(q)))
	}
}

// accounts is a tiny database. Payments come in while we compare.
type accounts struct {
	mu      sync.Mutex
	balance map[int]fees.Cents
}

func (a *accounts) get(account int) fees.Cents {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance[account]
}

func (a *accounts) pay(account int, amount fees.Cents) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.balance[account] -= amount
}

func TestDataMoves(t *testing.T) {
	db := &accounts{balance: map[int]fees.Cents{}}
	for i := 0; i < 1000; i++ {
		db.balance[i] = 200_00
	}
	fee := func(ctx context.Context, account int) (fees.Cents, error) {
		return old(ctx, fees.Overdue{Account: account, Class: "R",
			Days: 45, Balance: db.get(account)})
	}
	tr := &Trial[int, fees.Cents]{
		Old: fee,
		// The new version is right, but every twentieth customer
		// pays just before it looks.
		New: func(ctx context.Context, account int) (fees.Cents,
			error) {
			if account%20 == 0 {
				db.pay(account, 50_00)
			}
			return fee(ctx, account)
		},
		Kind:    func(int) string { return "all" },
		Timeout: time.Second, Board: &Board{},
	}
	tr.Start(1000)
	for i := 0; i < 1000; i++ {
		if _, err := tr.Ask(context.Background(), i); err != nil {
			t.Fatal(err)
		}
	}
	tr.Wait()
	same := tr.Board.Count("all", Same)
	moved := tr.Board.Count("all", Moved)
	different := tr.Board.Count("all", Different)
	if same != 950 || moved != 50 || different != 0 {
		t.Errorf("%d same, %d moved, %d different", same, moved,
			different)
	}
}

// Two versions that both write to the same place do everything twice.
func TestWrites(t *testing.T) {
	ctx := context.Background()
	charge := func(oldLog, newLog string) {
		t.Helper()
		for _, o := range day()[:100] {
			for _, log := range []string{oldLog, newLog} {
				if _, err := (fees.New{Log: log}).Charge(ctx, o); err !=
					nil {
					t.Fatal(err)
				}
			}
		}
	}
	count := func(path string) int {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(string(data), "\n")
	}
	dir := t.TempDir()
	shared := filepath.Join(dir, "SHARED")
	charge(shared, shared)
	if n := count(shared); n != 200 {
		t.Errorf("shared: %d", n)
	}
	real, shadow := filepath.Join(dir, "FEELOG"),
		filepath.Join(dir, "FEELOG.NEW")
	charge(real, shadow)
	a, _ := os.ReadFile(real)
	b, _ := os.ReadFile(shadow)
	if count(real) != 100 || string(a) != string(b) {
		t.Error("the two logs should be the same")
	}
}
