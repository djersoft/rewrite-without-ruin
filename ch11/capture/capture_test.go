package capture_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/djersoft/rewrite-without-ruin/ch11/capture"
	"github.com/djersoft/rewrite-without-ruin/ch11/office"
)

var skip = map[string]bool{"payment.id": true, "payment.at": true}

type rig struct {
	*capture.Recorder
	old, newer bytes.Buffer
}

func start(old, newer capture.System, lanes, waiting int) *rig {
	g := &rig{}
	g.Recorder = &capture.Recorder{Old: old, New: newer,
		OldLog:  capture.NewLog(&g.old),
		NewLog:  capture.NewLog(&g.newer),
		Timeout: time.Second}
	g.Start(lanes, waiting)
	return g
}

func (g *rig) files(t *testing.T) (old, newer []capture.Result) {
	t.Helper()
	g.Close()
	old, err := capture.Read(&g.old)
	if err != nil {
		t.Fatal(err)
	}
	newer, err = capture.Read(&g.newer)
	if err != nil {
		t.Fatal(err)
	}
	return old, newer
}

func pay(account string) capture.Request {
	return capture.Request{Account: account, Kind: "pay",
		Fields: capture.Fields{"cents": "100"}}
}

// Fifty clients at once, each with an account of its own. Two systems
// that work the same must not give a single false alarm.
func TestManyClients(t *testing.T) {
	g := start(office.Open(1).System(), office.Open(900).System(), 8,
		5000)
	var wg sync.WaitGroup
	for c := 0; c < 50; c++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 1; i <= 40; i++ {
				q := pay(fmt.Sprint(40000 + c))
				got, err := g.Handle(context.Background(), q)
				want := fmt.Sprint(40_00 + c*10 - i*100)
				if err != nil || got["balance"] != want {
					t.Errorf("%v %v, want %s", got, err, want)
				}
				got["balance"] = "changed by the caller"
			}
		}()
	}
	wg.Wait()
	old, newer := g.files(t)
	rep := capture.Compare(old, newer, skip)
	p := rep["pay"]
	t.Logf("%+v", *p)
	if p.Different+p.After+p.Missing != 0 || g.Dropped() != 0 ||
		p.Same+p.NoRows != 2000 {
		t.Errorf("%+v, dropped %d", *p, g.Dropped())
	}
}

// The new system gets to work while the old one is still busy.
func TestAtTheSameTime(t *testing.T) {
	started := make(chan struct{})
	old, newer := office.Open(1).System(), office.Open(1).System()
	callNew, callOld := newer.Call, old.Call
	newer.Call = func(ctx context.Context, q capture.Request) (
		capture.Fields, error) {
		close(started)
		return callNew(ctx, q)
	}
	old.Call = func(ctx context.Context, q capture.Request) (
		capture.Fields, error) {
		select {
		case <-started:
		case <-time.After(5 * time.Second):
			t.Error("the new one was waiting for the old one")
		}
		return callOld(ctx, q)
	}
	g := start(old, newer, 1, 10)
	_, err := g.Handle(context.Background(), pay("40000"))
	if err != nil {
		t.Error(err)
	}
	g.Close()
}

// Whatever the new system does, the client gets the old answer.
func TestBadNewSystem(t *testing.T) {
	hang := make(chan struct{})
	for name, call := range map[string]func(context.Context,
		capture.Request) (capture.Fields, error){
		"crash": func(context.Context, capture.Request) (
			capture.Fields, error) {
			panic("oops")
		},
		"error": func(context.Context, capture.Request) (
			capture.Fields, error) {
			return nil, errors.New("no")
		},
		"hang": func(context.Context, capture.Request) (
			capture.Fields, error) {
			<-hang
			return nil, errors.New("too late")
		},
	} {
		newer := office.Open(1).System()
		newer.Call = call
		g := start(office.Open(1).System(), newer, 1, 10)
		begin := time.Now()
		for i := 1; i <= 30; i++ {
			got, err := g.Handle(context.Background(), pay("40000"))
			if want := fmt.Sprint(4000 - i*100); err != nil ||
				got["balance"] != want {
				t.Errorf("%s: %v %v", name, got, err)
			}
			g.Settle()
		}
		if time.Since(begin) > 5*time.Second {
			t.Errorf("%s: the clients had to wait", name)
		}
		if name == "hang" {
			if g.Dropped() < 19 {
				t.Errorf("dropped only %d", g.Dropped())
			}
			close(hang)
		}
		old, newerFile := g.files(t)
		p := capture.Compare(old, newerFile, skip)["pay"]
		if len(old) != 30 || p.Same != 0 {
			t.Errorf("%s: %d old, %+v", name, len(old), *p)
		}
		if name == "crash" && !strings.Contains(p.Examples[0],
			"crashed: oops") {
			t.Error(p.Examples)
		}
	}
}

// If a second request comes in before we've looked at the rows, we
// can't tell what the first one left behind.
func TestOverlap(t *testing.T) {
	old := office.Open(1).System()
	look := old.Look
	looking, goOn := make(chan struct{}, 9), make(chan struct{})
	old.Look = func(ctx context.Context, a string) (
		map[string]capture.Fields, error) {
		looking <- struct{}{}
		<-goOn
		return look(ctx, a)
	}
	g := start(old, office.Open(1).System(), 1, 10)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		if _, err := g.Handle(ctx, pay("40000")); err != nil {
			t.Fatal(err)
		}
		<-looking
	}
	if _, err := g.Handle(ctx, pay("40001")); err != nil {
		t.Fatal(err)
	}
	close(goOn)
	res, newer := g.files(t)
	if res[0].Rows != nil {
		t.Error("the first request's rows can't be trusted")
	}
	if res[2].Rows == nil {
		t.Error("another account shouldn't matter")
	}
	p := capture.Compare(res, newer, skip)["pay"]
	if p.Different+p.After != 0 || p.NoRows == 0 {
		t.Errorf("%+v", *p)
	}
}

func TestCompareAfterAndMissing(t *testing.T) {
	line := func(id int, account, balance string) capture.Result {
		return capture.Result{Request: capture.Request{ID: id,
			Account: account, Kind: "pay"},
			Reply: capture.Fields{"balance": balance},
			Rows:  map[string]capture.Fields{}}
	}
	old := []capture.Result{line(1, "a", "5"), line(2, "a", "4"),
		line(3, "b", "9"), line(4, "c", "1")}
	newer := []capture.Result{line(1, "a", "6"), line(2, "a", "5"),
		line(3, "b", "9"), line(5, "d", "1")}
	extra := map[string]capture.Fields{"payment 1": {}}
	newer[2].Rows = extra
	p := capture.Compare(old, newer, nil)["pay"]
	if p.Different != 2 || p.After != 1 || p.Missing != 2 ||
		p.Same != 0 {
		t.Errorf("%+v", *p)
	}
	if !strings.Contains(strings.Join(p.Examples, "\n"),
		"payment 1: only in the new one") {
		t.Error(p.Examples)
	}
}
