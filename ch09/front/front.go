// Package front stands in front of an old web application, and lets a
// new one take over from it, one page at a time.
package front

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

// Front sends each request to the old application, unless there's a new
// version of that page and it's switched on.
type Front struct {
	old   http.Handler
	pages map[string]http.Handler         // "GET /account": new version
	on    atomic.Pointer[map[string]bool] // which ones are switched on
	Seen  Counter
}

func New(old *url.URL, pages map[string]http.Handler) *Front {
	f := &Front{old: NewProxy(old), pages: pages}
	f.on.Store(&map[string]bool{})
	return f
}

func (f *Front) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	page := r.Method + " " + r.URL.Path
	if (*f.on.Load())[page] {
		f.Seen.Add(page, "new")
		f.pages[page].ServeHTTP(keepPrivate(w), r)
		return
	}
	f.Seen.Add(page, "old")
	f.old.ServeHTTP(w, r)
}

// SwitchOn sets the whole list of pages that the new application
// answers. Everything else goes to the old one. If there's a mistake in
// the list, nothing changes.
func (f *Front) SwitchOn(pages ...string) error {
	on := map[string]bool{}
	for _, page := range pages {
		if f.pages[page] == nil {
			return fmt.Errorf("there's no new version of %q", page)
		}
		on[page] = true
	}
	f.on.Store(&on)
	return nil
}

// NewProxy passes requests to the old application, and changes as
// little as it can.
func NewProxy(old *url.URL) *httputil.ReverseProxy {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableCompression = true // don't unpack what we pass on
	transport.ResponseHeaderTimeout = 60 * time.Second
	transport.MaxIdleConnsPerHost = 50

	return &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(old)
			pr.SetXForwarded()
			pr.Out.Host = pr.In.Host
			pr.Out.URL.RawQuery = pr.In.URL.RawQuery
		},
		ModifyResponse: func(resp *http.Response) error {
			setPrivate(resp.Header)
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request,
			err error) {
			log.Printf("old application: %s %s: %v", r.Method,
				r.URL.Path, err)
			http.Error(w, "This page isn't available at the moment."+
				" Please try again in a few minutes.",
				http.StatusBadGateway)
		},
	}
}

// setPrivate tells every cache on the way to keep its hands off, unless
// the page has said for itself what caches may do.
func setPrivate(h http.Header) {
	if h.Get("Cache-Control") == "" {
		h.Set("Cache-Control", "private, no-store")
	}
}

// keepPrivate does the same for our own pages. They can still set their
// own header, which replaces this one.
func keepPrivate(w http.ResponseWriter) http.ResponseWriter {
	setPrivate(w.Header())
	return w
}

// ErrNotLoggedIn means that the old application doesn't know this
// person.
var ErrNotLoggedIn = errors.New("not logged in")

// Login finds out who's logged in by asking the old application.
type Login struct {
	Old    *url.URL
	Client *http.Client
}

// Who returns the user name for a request. It passes on the cookies
// that came with it, and nothing else.
func (l Login) Who(r *http.Request) (string, error) {
	req, err := http.NewRequestWithContext(r.Context(), "GET",
		l.Old.JoinPath("/whoami").String(), nil)
	if err != nil {
		return "", err
	}
	req.Header["Cookie"] = r.Header["Cookie"]
	resp, err := l.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return "", ErrNotLoggedIn
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("asking who's logged in: %s", resp.Status)
	}
	name, err := io.ReadAll(io.LimitReader(resp.Body, 100))
	if err != nil {
		return "", err
	}
	if len(strings.TrimSpace(string(name))) == 0 {
		return "", ErrNotLoggedIn
	}
	return strings.TrimSpace(string(name)), nil
}
