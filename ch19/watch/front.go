// Package watch tells you how an old and a new system are doing while
// they're both running.
package watch

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"time"
)

// Header carries the request's number from one system to the next.
const Header = "X-Request-ID"

type ctxKey struct{}

// request is what we know about a request while it's on its way.
type request struct {
	id   string
	side string // "old", unless a new page takes it
}

// Front goes around everything. It gives each request a number, and
// notes how it went, whichever system answered.
func Front(log *slog.Logger, m *Meter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,
		r *http.Request) {
		req := &request{side: "old"}
		req.id = fmt.Sprintf("%016x", rand.Uint64())
		r = r.WithContext(context.WithValue(r.Context(), ctxKey{}, req))
		r.Header.Set(Header, req.id) // the old system gets it, too
		w.Header().Set(Header, req.id)

		sw := &statusWriter{ResponseWriter: w}
		page := Page(r.Method, r.URL.Path)
		start := time.Now()
		done := false
		defer func() {
			took := time.Since(start)
			failed := !done || sw.status >= 500
			m.Add(start, page, req.side, failed, took)
			log.InfoContext(r.Context(), "request", "page", page,
				"side", req.side, "status", sw.status,
				"failed", failed, "ms", took.Milliseconds())
		}()
		next.ServeHTTP(sw, r)
		done = true // we don't get here if it crashed
		if sw.status < 200 {
			sw.status = http.StatusOK // it had nothing to say
		}
	})
}

// New goes around each page that the new system answers.
func New(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,
		r *http.Request) {
		if req, ok := r.Context().Value(ctxKey{}).(*request); ok {
			req.side = "new"
		}
		next.ServeHTTP(w, r)
	})
}

// statusWriter remembers the status of the answer.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status < 200 { // 1xx only means that there's more to come
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status < 200 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

// Unwrap lets the proxy reach the real one, to send things on at once.
func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// Logs adds the request's number to every line that's about a request.
type Logs struct{ slog.Handler }

func (h Logs) Handle(ctx context.Context, rec slog.Record) error {
	if req, ok := ctx.Value(ctxKey{}).(*request); ok {
		rec.AddAttrs(slog.String("request", req.id))
	}
	return h.Handler.Handle(ctx, rec)
}

// Without these two, log.With(...) would lose the number again.

func (h Logs) WithAttrs(a []slog.Attr) slog.Handler {
	return Logs{h.Handler.WithAttrs(a)}
}

func (h Logs) WithGroup(name string) slog.Handler {
	return Logs{h.Handler.WithGroup(name)}
}
