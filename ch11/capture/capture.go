// Package capture sends each request to an old and a new system at the
// same time, and writes down what each of them answered and saved. The
// caller always gets the old answer. Nothing is compared until later.
package capture

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"sort"
	"sync"
	"time"
)

// Fields is a request, a reply or a database row, as text.
type Fields map[string]string

// Request is one thing that a client asked for.
type Request struct {
	ID      int // in the order in which they came in
	At      time.Time
	Account string
	Kind    string
	Fields  Fields
}

// Result is one line in a capture file.
type Result struct {
	Request Request
	Reply   Fields
	Err     string
	Rows    map[string]Fields // nil if we couldn't tell
}

// System is the old system or the new one.
type System struct {
	Call func(context.Context, Request) (Fields, error)
	// Look reads what's in the database for one account.
	Look func(context.Context, string) (map[string]Fields, error)
}

// Recorder sits between the clients and the two systems.
type Recorder struct {
	Old, New       System
	OldLog, NewLog *Log
	Timeout        time.Duration

	mu      sync.Mutex
	last    int
	dropped int
	active  map[string]*active
	lanes   []chan Request
	slots   chan struct{}
	saving  sync.WaitGroup
	working sync.WaitGroup
}

// active is what's going on in the old system for one account.
type active struct{ open, last int }

// Start gets the recorder ready. Each lane does one request at a time
// in the new system, and up to waiting requests can stand in line.
func (r *Recorder) Start(lanes, waiting int) {
	r.active = map[string]*active{}
	r.slots = make(chan struct{}, waiting)
	for i := 0; i < lanes; i++ {
		lane := make(chan Request, waiting)
		r.lanes = append(r.lanes, lane)
		r.working.Add(1)
		go func() {
			defer r.working.Done()
			for q := range lane {
				r.NewLog.Add(Run(r.New, q, r.Timeout))
			}
		}()
	}
}

// Close waits until everything has been written down. Don't call Handle
// after this.
func (r *Recorder) Close() {
	r.saving.Wait()
	for _, lane := range r.lanes {
		close(lane)
	}
	r.working.Wait()
}

// Settle waits until the old system's results so far are written down.
func (r *Recorder) Settle() { r.saving.Wait() }

// Dropped says how many requests are missing from one of the files.
func (r *Recorder) Dropped() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.dropped
}

// Handle gives a request to both systems, and returns the old answer.
func (r *Recorder) Handle(ctx context.Context, q Request) (Fields,
	error) {
	q = r.begin(q) // the new one can start on it now
	reply, err := r.Old.Call(ctx, q)

	res := Result{Request: q, Reply: maps.Clone(reply), Err: text(err)}
	select {
	case r.slots <- struct{}{}:
	default:
		r.end(q, true)
		return reply, err
	}
	r.saving.Add(1)
	go func() {
		defer r.saving.Done()
		defer func() { <-r.slots }()
		r.saveOld(res)
	}()
	return reply, err
}

// begin numbers a request and puts it in line for the new system.
func (r *Recorder) begin(q Request) Request {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.last++
	q.ID, q.At = r.last, time.Now()
	q.Fields = maps.Clone(q.Fields)

	a := r.active[q.Account]
	if a == nil {
		a = &active{}
		r.active[q.Account] = a
	}
	a.open++
	a.last = q.ID

	// An account always gets the same lane, so its requests stay in
	// order.
	select {
	case r.lanes[laneFor(q.Account, len(r.lanes))] <- q:
	default:
		r.dropped++ // the line is full, and nobody waits for it
	}
	return q
}

// end says whether this request had the account to itself.
func (r *Recorder) end(q Request, dropped bool) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if dropped {
		r.dropped++
	}
	a := r.active[q.Account]
	alone := a.open == 1 && a.last == q.ID
	a.open--
	if a.open == 0 {
		delete(r.active, q.Account)
	}
	return alone
}

func (r *Recorder) saveOld(res Result) {
	ctx, cancel := context.WithTimeout(context.Background(), r.Timeout)
	defer cancel()
	rows, err := r.Old.Look(ctx, res.Request.Account)
	// If another request for this account came in, these rows may not
	// be the ones that this request left behind.
	if r.end(res.Request, false) && err == nil {
		res.Rows = rows
	}
	r.OldLog.Add(res)
}

// Run gives one request to one system, and looks at what it saved. A
// crash counts as an error.
func Run(s System, q Request, limit time.Duration) (res Result) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	res.Request = q
	defer func() {
		if p := recover(); p != nil {
			res.Err, res.Rows = fmt.Sprintf("crashed: %v", p), nil
		}
	}()
	own := q
	own.Fields = maps.Clone(q.Fields)
	reply, err := s.Call(ctx, own)
	res.Reply, res.Err = reply, text(err)
	if rows, err := s.Look(ctx, q.Account); err == nil {
		res.Rows = rows
	}
	return res
}

// Replay gives captured requests to a system again, in order.
func Replay(captured []Result, s System, limit time.Duration,
	log *Log) {
	for _, c := range captured {
		log.Add(Run(s, c.Request, limit))
	}
}

func text(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func laneFor(account string, lanes int) int {
	n := uint32(0)
	for _, b := range []byte(account) {
		n = n*31 + uint32(b)
	}
	return int(n % uint32(lanes))
}

// Log writes results to a file, one on each line.
type Log struct {
	mu  sync.Mutex
	enc *json.Encoder
	err error
}

// NewLog makes a Log that writes to w.
func NewLog(w io.Writer) *Log { return &Log{enc: json.NewEncoder(w)} }

// Add writes one result. If that fails, Err will say so.
func (l *Log) Add(r Result) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.enc.Encode(r); err != nil {
		l.err = errors.Join(l.err, err)
	}
}

// Err says what went wrong with the writing, if anything did.
func (l *Log) Err() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.err
}

// Read reads a capture file and puts it in the order of the requests.
func Read(r io.Reader) ([]Result, error) {
	var out []Result
	dec := json.NewDecoder(bufio.NewReader(r))
	for {
		var res Result
		err := dec.Decode(&res)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("record %d: %w", len(out)+1, err)
		}
		out = append(out, res)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Request.ID < out[j].Request.ID
	})
	return out, nil
}
