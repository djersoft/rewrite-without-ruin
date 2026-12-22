package front

import (
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}

// oldApp stands in for the clerks' application. It has a few habits
// that are common in old ones.
func oldApp(w http.ResponseWriter, r *http.Request) {
	who := map[string]string{"sid=a1": "ana", "sid=b2": "ben"}[r.Header.
		Get("Cookie")]
	switch {
	case r.URL.Path == "/whoami":
		if who == "" {
			w.WriteHeader(http.StatusUnauthorized)
		}
		fmt.Fprint(w, who)
	case r.URL.Path == "/calls":
		fmt.Fprintf(w, "call list for %s", who)
	case r.URL.Path == "/old-start": // builds a full address
		w.Header().Set("Location", "http://"+r.Host+"/start")
		w.WriteHeader(http.StatusFound)
	case r.URL.Path == "/zipped":
		w.Header().Set("Content-Encoding", "gzip")
		z := gzip.NewWriter(w)
		fmt.Fprint(z, "zipped")
		z.Close()
	case r.URL.Path == "/logo.gif":
		w.Header().Set("Cache-Control", "public, max-age=3600")
		fmt.Fprint(w, "logo")
	default:
		body, _ := io.ReadAll(r.Body)
		fmt.Fprintf(w, "old: %s %s %s", r.Method, r.RequestURI, body)
	}
}

func start(t *testing.T, h http.Handler) (*url.URL, string) {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	u, err := url.Parse(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	return u, s.URL
}

// ask sends a request exactly as written. It doesn't follow redirects.
func ask(t *testing.T, method, address, cookie, body string) (
	*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(method, address, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	tr := &http.Transport{DisableCompression: true}
	defer tr.CloseIdleConnections()
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, string(b)
}

// simple is the proxy that you'd write first.
func simple(old *url.URL) http.Handler {
	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) { pr.SetURL(old) },
	}
}

func TestNothingChanges(t *testing.T) {
	old, direct := start(t, http.HandlerFunc(oldApp))
	_, viaFront := start(t, New(old, nil))
	for _, tt := range []struct{ method, path, body string }{
		{"GET", "/account?acct=0040100", ""},
		{"GET", "/account?acct=0040100;view=2", ""},
		{"GET", "/report//arrears", ""},
		{"GET", "/notes/a%2Fb", ""},
		{"GET", "/Account", ""},
		{"POST", "/account/email", "acct=0040100&email=x"},
		{"POST", "/account//email", "acct=0040100&email=x"},
		{"GET", "/zipped", ""},
	} {
		a, want := ask(t, tt.method, direct+tt.path, "", tt.body)
		b, got := ask(t, tt.method, viaFront+tt.path, "", tt.body)
		if a.StatusCode != b.StatusCode || want != got {
			t.Errorf("%s %s\n got %d %q\nwant %d %q", tt.method,
				tt.path, b.StatusCode, got, a.StatusCode, want)
		}
		for _, h := range []string{"Content-Encoding", "Content-Type",
			"Content-Length"} {
			if a.Header.Get(h) != b.Header.Get(h) {
				t.Errorf("%s: %s is %q, want %q", tt.path, h,
					b.Header.Get(h), a.Header.Get(h))
			}
		}
	}
	resp, _ := ask(t, "GET", viaFront+"/old-start", "", "")
	if resp.Header.Get("Location") != viaFront+"/start" {
		t.Errorf("sent to %s", resp.Header.Get("Location"))
	}
}

// What the simple proxy gets wrong.
func TestTheSimpleProxy(t *testing.T) {
	old, direct := start(t, http.HandlerFunc(oldApp))
	_, via := start(t, simple(old))

	resp, _ := ask(t, "GET", via+"/old-start", "", "")
	if resp.Header.Get("Location") != direct+"/start" {
		t.Errorf("sent to %s", resp.Header.Get("Location"))
	}
	_, body := ask(t, "GET", via+"/account?acct=0040100;view=2", "", "")
	if body != "old: GET /account " {
		t.Errorf("got %q", body)
	}
	resp, body = ask(t, "GET", via+"/zipped", "", "")
	if body != "zipped" || resp.Header.Get("Content-Encoding") != "" {
		t.Errorf("got %q", body)
	}

	// Go's own router tidies the address, and a form gets lost.
	mux := http.NewServeMux()
	mux.Handle("/", NewProxy(old))
	_, via = start(t, mux)
	resp, _ = ask(t, "POST", via+"/account//email", "", "email=x")
	if resp.StatusCode/100 != 3 ||
		resp.Header.Get("Location") != "/account/email" {
		t.Errorf("%s, %s", resp.Status, resp.Header.Get("Location"))
	}
	t.Log("router answers", resp.Status)
}

func newPages(old *url.URL) map[string]http.Handler {
	login := Login{Old: old, Client: http.DefaultClient}
	return map[string]http.Handler{
		"GET /account": http.HandlerFunc(func(w http.ResponseWriter,
			r *http.Request) {
			fmt.Fprint(w, "new: account ", r.URL.Query().Get("acct"))
		}),
		"GET /calls": http.HandlerFunc(func(w http.ResponseWriter,
			r *http.Request) {
			who, err := login.Who(r)
			if err == ErrNotLoggedIn {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}
			if err != nil {
				http.Error(w, "please try again", http.StatusBadGateway)
				return
			}
			fmt.Fprintf(w, "new call list for %s", who)
		}),
	}
}

func TestOnePageAtATime(t *testing.T) {
	old, _ := start(t, http.HandlerFunc(oldApp))
	f := New(old, newPages(old))
	_, via := start(t, f)
	check := func(method, path, want string) {
		t.Helper()
		_, got := ask(t, method, via+path, "", "")
		if !strings.HasPrefix(got, want) {
			t.Errorf("%s %s: %q", method, path, got)
		}
	}

	check("GET", "/account?acct=0040100", "old:")
	if err := f.SwitchOn("GET /account"); err != nil {
		t.Fatal(err)
	}
	check("GET", "/account?acct=0040100", "new: account 0040100")
	check("POST", "/account", "old:")
	check("GET", "/Account?acct=0040100", "old:")
	check("GET", "/account/", "old:")

	// A mistake in the list changes nothing.
	err := f.SwitchOn("GET /calls", "GET /acount")
	if err == nil || err.Error() !=
		`there's no new version of "GET /acount"` {
		t.Error(err)
	}
	check("GET", "/account?acct=0040100", "new:")

	if err := f.SwitchOn(); err != nil { // everything back
		t.Fatal(err)
	}
	check("GET", "/account?acct=0040100", "old:")
}

func TestLogin(t *testing.T) {
	old, _ := start(t, http.HandlerFunc(oldApp))
	f := New(old, newPages(old))
	if err := f.SwitchOn("GET /calls"); err != nil {
		t.Fatal(err)
	}
	_, via := start(t, f)
	_, got := ask(t, "GET", via+"/calls", "sid=b2", "")
	if got != "new call list for ben" {
		t.Errorf("got %q", got)
	}
	resp, _ := ask(t, "GET", via+"/calls", "sid=zz", "")
	if resp.Header.Get("Location") != "/login" {
		t.Errorf("got %s", resp.Status)
	}
}

// sharedCache is a small version of what a caching service does: it
// remembers an answer by its address, unless it's told not to.
func sharedCache(next http.Handler) http.Handler {
	saved := map[string]string{}
	return http.HandlerFunc(func(w http.ResponseWriter,
		r *http.Request) {
		if body, ok := saved[r.RequestURI]; ok {
			fmt.Fprint(w, body)
			return
		}
		rec := httptest.NewRecorder()
		next.ServeHTTP(rec, r)
		cc := rec.Header().Get("Cache-Control")
		if !strings.Contains(cc, "no-store") {
			saved[r.RequestURI] = rec.Body.String()
		}
		fmt.Fprint(w, rec.Body.String())
	})
}

func TestSharedCache(t *testing.T) {
	old, _ := start(t, http.HandlerFunc(oldApp))
	switched := New(old, newPages(old))
	if err := switched.SwitchOn("GET /calls"); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name     string
		front    http.Handler
		ana, ben string
	}{
		{"simple proxy", simple(old),
			"call list for ana", "call list for ana"},
		{"ours, old page", New(old, nil),
			"call list for ana", "call list for ben"},
		{"ours, new page", switched,
			"new call list for ana", "new call list for ben"},
	} {
		_, via := start(t, sharedCache(tt.front))
		_, ana := ask(t, "GET", via+"/calls", "sid=a1", "")
		_, ben := ask(t, "GET", via+"/calls", "sid=b2", "")
		if ana != tt.ana || ben != tt.ben {
			t.Errorf("%s: %q, %q", tt.name, ana, ben)
		}
	}
	// A page that's meant for everybody can still be cached.
	_, via := start(t, New(old, nil))
	resp, _ := ask(t, "GET", via+"/logo.gif", "", "")
	if got := resp.Header.Get("Cache-Control"); got !=
		"public, max-age=3600" {
		t.Errorf("logo: %q", got)
	}
}

func TestOldIsDown(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(oldApp))
	old, _ := url.Parse(s.URL)
	s.Close()
	f := New(old, newPages(old))
	if err := f.SwitchOn("GET /account"); err != nil {
		t.Fatal(err)
	}
	_, via := start(t, f)
	resp, body := ask(t, "GET", via+"/search", "", "")
	if resp.StatusCode != 502 || !strings.Contains(body, "try again") {
		t.Errorf("%s %q", resp.Status, body)
	}
	resp, _ = ask(t, "GET", via+"/account", "", "")
	if resp.StatusCode != 200 {
		t.Errorf("new page: %s", resp.Status)
	}
}

func TestForgedAddress(t *testing.T) {
	var got string
	old, _ := start(t, http.HandlerFunc(func(w http.ResponseWriter,
		r *http.Request) {
		got = r.Header.Get("X-Forwarded-For")
	}))
	_, via := start(t, New(old, nil))
	req, _ := http.NewRequest("GET", via+"/", nil)
	req.Header.Set("X-Forwarded-For", "10.0.0.1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got != "127.0.0.1" {
		t.Errorf("the old application saw %q", got)
	}
}

func TestReport(t *testing.T) {
	old, _ := start(t, http.HandlerFunc(oldApp))
	f := New(old, newPages(old))
	if err := f.SwitchOn("GET /account"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 1000; i++ {
		page := "GET /account"
		switch {
		case i%50 == 0:
			page = fmt.Sprintf("GET /bill/%d", 1000+i)
		case i%10 == 0:
			page = "POST /account/email"
		case i%3 == 0:
			page = "GET /search"
		case i == 77:
			page = "GET /export/county.csv"
		}
		method, path, _ := strings.Cut(page, " ")
		f.ServeHTTP(httptest.NewRecorder(),
			httptest.NewRequest(method, path, nil))
	}
	want := `   300  GET /search
    80  POST /account/email
    20  GET /bill/#
     1  GET /export/county.csv
`
	if got := f.Seen.Report("old"); got != want {
		t.Errorf("got\n%s", got)
	}
	if got := f.Seen.Report("new"); got != "   599  GET /account\n" {
		t.Errorf("got\n%s", got)
	}
}

func TestCounterIsLimited(t *testing.T) {
	var c Counter
	letters := strings.NewReplacer("0", "a", "1", "b", "2", "c", "3",
		"d", "4", "e", "5", "f", "6", "g", "7", "h", "8", "i", "9", "j")
	for i := 0; i < maxPages+500; i++ {
		c.Add("GET /"+letters.Replace(fmt.Sprint(i)), "old")
	}
	if !strings.HasPrefix(c.Report("old"), "   500  (other)\n") {
		t.Error("no (other) line")
	}
	if len(c.n) > maxPages+1 {
		t.Errorf("%d pages", len(c.n))
	}
}
