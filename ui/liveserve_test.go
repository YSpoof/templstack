package ui

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// The live shards of the tests of the live connection.
var (
	livePublic  = NewShard0("uiLiveTest.public", func() templ.Component { return text("<p>public</p>") }, Live())
	liveGuarded = NewShard0("uiLiveTest.guarded", func() templ.Component { return text("<p>secret</p>") }, Live())
	livePanics  = NewShard0("uiLiveTest.panics", func() templ.Component { return text("<p>x</p>") }, Live())
	liveSession = NewShard0("uiLiveTest.session", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, err := io.WriteString(w, "<p>"+Session(ctx)+"</p>")
			return err
		})
	}, Live())
)

// liveServer serves Assets for the rest of the test.
func liveServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(Assets())
	t.Cleanup(server.Close)
	return server
}

// liveRequest returns a connection request of body with the headers the
// runtime sends; edit changes it first.
func liveRequest(ctx context.Context, url, body string, edit func(r *http.Request)) *http.Request {
	r, _ := http.NewRequestWithContext(ctx, http.MethodPost, url+livePath, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if edit != nil {
		edit(r)
	}
	return r
}

// liveConnection is an open connection of a test.
type liveConnection struct {
	res    *http.Response
	lines  chan string
	cancel context.CancelFunc
}

// connect opens a live connection to server with body; it ends with the
// test.
func connect(t *testing.T, server *httptest.Server, body string, edit func(r *http.Request)) *liveConnection {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	res, err := server.Client().Do(liveRequest(ctx, server.URL, body, edit))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	c := &liveConnection{res: res, lines: make(chan string, 100), cancel: cancel}
	go func() {
		defer close(c.lines)
		scanner := bufio.NewScanner(res.Body)
		for scanner.Scan() {
			c.lines <- withoutConnID(scanner.Text())
		}
	}()
	t.Cleanup(func() {
		cancel()
		res.Body.Close()
	})
	return c
}

// next returns the next line, "" when the answer ended, failing the test
// after wait.
func (c *liveConnection) next(t *testing.T, wait time.Duration) string {
	t.Helper()
	select {
	case line := <-c.lines:
		return line
	case <-time.After(wait):
		t.Fatalf("no line within %v", wait)
		return ""
	}
}

// nothingWithin checks that no line comes within wait.
func (c *liveConnection) nothingWithin(t *testing.T, wait time.Duration) {
	t.Helper()
	select {
	case line, ok := <-c.lines:
		if ok {
			t.Errorf("unexpected line %s", line)
		}
	case <-time.After(wait):
	}
}

// openIDForm is the random id of an open frame: its last field, or the
// one before the resources.
var openIDForm = regexp.MustCompile(`(?m)^(\["open",.*),"[A-Za-z0-9_-]{22}"((?:,\[.*\])?)\]$`)

// withoutConnID returns text with the id of each open frame in it replaced
// by ID.
func withoutConnID(text string) string { return openIDForm.ReplaceAllString(text, `$1,"ID"$2]`) }

// liveBody lists names with the current generation of each.
func liveBody(names ...string) string {
	var parts []string
	for _, name := range names {
		parts = append(parts, fmt.Sprintf("%q:%d", name, hub.generation(name)))
	}
	return `{"shards":{` + strings.Join(parts, ",") + `}}`
}

// signInChain hands on a request with an X-User header and answers 401
// otherwise; seen records the path and body length of each request.
func signInChain(seen *[]string, mu *sync.Mutex) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			mu.Lock()
			*seen = append(*seen, fmt.Sprintf("%s %d", r.URL.Path, len(body)))
			mu.Unlock()
			if r.Header.Get("X-User") == "" {
				http.Error(rw, "sign in", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(rw, r)
		})
	}
}

// Scenario "Missing header", and the other request checks of a shard
// request: no name is registered, nothing is counted.
func TestLiveServeRequestChecks(t *testing.T) {
	server := liveServer(t)
	body := liveBody("uiLiveTest.public")
	for _, tc := range []struct {
		what   string
		edit   func(r *http.Request)
		status int
	}{
		{"missing header", func(r *http.Request) { r.Header.Del("X-Templstack-Request") }, http.StatusForbidden},
		{"cross-site", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, http.StatusForbidden},
		{"GET", func(r *http.Request) { r.Method = http.MethodGet }, http.StatusMethodNotAllowed},
		{"text body", func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, http.StatusUnsupportedMediaType},
		{"other build", func(r *http.Request) { r.Header.Set(pageHeader, "b1") }, http.StatusPreconditionFailed},
		{"other origin, no Sec-Fetch-Site", func(r *http.Request) {
			r.Header.Del("Sec-Fetch-Site")
			r.Header.Set("Origin", "http://evil.example")
		}, http.StatusForbidden},
	} {
		res, err := server.Client().Do(liveRequest(context.Background(), server.URL, body, tc.edit))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != tc.status {
			t.Errorf("%s: %d, want %d", tc.what, res.StatusCode, tc.status)
		}
		hub.mu.Lock()
		listeners, conns := len(hub.name("uiLiveTest.public").conns), hub.conns
		hub.mu.Unlock()
		if listeners != 0 || conns != 0 {
			t.Errorf("%s: %d listeners, %d counted", tc.what, listeners, conns)
		}
	}
}

// Scenario "Too many names", and every other body that is not
// {"shards": {NAME: GEN}} with at most 64 names, GEN below 2^53, at most
// 64 KiB.
func TestLiveServeBody(t *testing.T) {
	server := liveServer(t)
	names := func(n int) string {
		var parts []string
		for i := range n {
			parts = append(parts, fmt.Sprintf(`"x.n%d":0`, i))
		}
		return `{"shards":{` + strings.Join(parts, ",") + `}}`
	}
	events := func(n int) string {
		var parts []string
		for i := range n {
			parts = append(parts, fmt.Sprintf(`"x:e%d"`, i))
		}
		return `"events":[` + strings.Join(parts, ",") + `]`
	}
	for _, tc := range []struct {
		body   string
		status int
	}{
		{names(65), http.StatusBadRequest},
		{names(64), http.StatusOK},
		{`{"shards":{"x.a":9007199254740991}}`, http.StatusOK},
		{`{"shards":{"x.a":9007199254740992}}`, http.StatusBadRequest},
		{`{"shards":{"x.a":-1}}`, http.StatusBadRequest},
		{`{"shards":{"x.a":1.5}}`, http.StatusBadRequest},
		{`{"shards":{"x.a":1e3}}`, http.StatusBadRequest},
		{`{"shards":{"x.a":"7"}}`, http.StatusBadRequest},
		{`{"shards":{"x.a":07}}`, http.StatusBadRequest},
		{`{"shards":{"x.a":1,"x.a":2}}`, http.StatusBadRequest},
		{`{"shards":{},"more":1}`, http.StatusBadRequest},
		{`{"names":{}}`, http.StatusBadRequest},
		{`{"shards":[]}`, http.StatusBadRequest},
		{`{"shards":{}} {}`, http.StatusBadRequest},
		{`{"shards":{}`, http.StatusBadRequest},
		{`{"shards":{"` + strings.Repeat("x", 70<<10) + `":0}}`, http.StatusRequestEntityTooLarge},
		// Server events (add-server-events): optional, after or before the
		// shards, names each once, counted with the shards.
		{`{"shards":{},"events":[]}`, http.StatusOK},
		{`{"events":["x:a"],"shards":{"x.a":0}}`, http.StatusOK},
		{`{"events":[]}`, http.StatusBadRequest},
		{`{"shards":{},"events":["x:a","x:a"]}`, http.StatusBadRequest},
		{`{"shards":{},"events":[1]}`, http.StatusBadRequest},
		{`{"shards":{},"events":{}}`, http.StatusBadRequest},
		{`{"shards":{},"events":[],"events":[]}`, http.StatusBadRequest},
		{strings.Replace(names(40), "}}", "},"+events(24)+"}", 1), http.StatusOK},
		{strings.Replace(names(40), "}}", "},"+events(25)+"}", 1), http.StatusBadRequest},
	} {
		res, err := server.Client().Do(liveRequest(context.Background(), server.URL, tc.body, nil))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != tc.status {
			t.Errorf("%.60s: %d, want %d", tc.body, res.StatusCode, tc.status)
		}
	}
}

// Scenario "The live connection request": the answer's header, and the
// open frame first.
func TestLiveServeAnswer(t *testing.T) {
	server := liveServer(t)
	c := connect(t, server, liveBody("uiLiveTest.public"), nil)
	h := c.res.Header
	if c.res.StatusCode != http.StatusOK || h.Get("Content-Type") != "application/x-ndjson" || h.Get("Cache-Control") != "no-cache, no-transform" ||
		h.Get("X-Accel-Buffering") != "no" || h.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("%d %v", c.res.StatusCode, h)
	}
	if line := c.next(t, 5*time.Second); line != `["open",["uiLiveTest.public"],[],30000,"ID"]` {
		t.Errorf("first frame %s", line)
	}
}

// Scenarios "Signed-out visitor lists a guarded shard" and "Dropped names
// look alike", with the path the chain sees: only the public name is kept,
// the guarded one gets no frame, and the answer is that of a connection
// that listed an unknown name instead.
func TestLiveServeWhoMayListen(t *testing.T) {
	var seen []string
	var mu sync.Mutex
	withChain(t, "uiLiveTest.guarded", signInChain(&seen, &mu))
	time.Sleep(2 * liveFrameEvery) // a trailing frame of an earlier test fires first
	server := liveServer(t)
	c := connect(t, server, liveBody("uiLiveTest.public", "uiLiveTest.guarded", "uiShardTest.none", "x.unknown"), nil)
	if line := c.next(t, 5*time.Second); line != `["open",["uiLiveTest.public"],[],30000,"ID"]` {
		t.Errorf("open frame %s", line)
	}
	mu.Lock()
	if len(seen) != 1 || seen[0] != shardPath+"uiLiveTest.guarded 0" {
		t.Errorf("the chain saw %q", seen)
	}
	mu.Unlock()
	Invalidate(liveGuarded)
	c.nothingWithin(t, 300*time.Millisecond)
	Invalidate(livePublic)
	if line := c.next(t, 5*time.Second); !strings.HasPrefix(line, `["refresh","uiLiveTest.public",`) {
		t.Errorf("frame %s", line)
	}

	answer := func(names ...string) string {
		// A name kept by mistake holds the answer: the deadline ends it.
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		res, err := server.Client().Do(liveRequest(ctx, server.URL, liveBody(names...), nil))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		res.Header.Del("Date")
		return fmt.Sprintf("%d %v %s", res.StatusCode, res.Header, withoutConnID(string(body)))
	}
	unknown := answer("x.unknown")
	for _, name := range []string{"uiLiveTest.guarded", "uiShardTest.none", "x.other"} {
		if got := answer(name); got != unknown {
			t.Errorf("%s: %s\nwant the answer of an unknown name:\n%s", name, got, unknown)
		}
	}
	if !strings.Contains(unknown, `["open",[],[],30000,"ID"]`) {
		t.Errorf("unknown: %s", unknown)
	}
	// Signed in, the chain hands on and the name is kept.
	c = connect(t, server, liveBody("uiLiveTest.guarded"), func(r *http.Request) { r.Header.Set("X-User", "ann") })
	if line := c.next(t, 5*time.Second); line != `["open",["uiLiveTest.guarded"],[],30000,"ID"]` {
		t.Errorf("signed in: %s", line)
	}
}

// Scenario "Middleware panics for one name".
func TestLiveServeMiddlewarePanics(t *testing.T) {
	logged := captureCallLog(t)
	told := recordFailures(t)
	withChain(t, "uiLiveTest.panics", func(http.Handler) http.Handler {
		return http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("middleware broke") })
	})
	server := liveServer(t)
	c := connect(t, server, liveBody("uiLiveTest.panics", "uiLiveTest.public"), nil)
	if line := c.next(t, 5*time.Second); line != `["open",["uiLiveTest.public"],[],30000,"ID"]` {
		t.Errorf("open frame %s", line)
	}
	wantFailures(t, "panic", told(), Failure{Kind: "shard", Name: "uiLiveTest.panics", Status: http.StatusInternalServerError})
	if !strings.Contains(logged.String(), "middleware broke") {
		t.Errorf("log: %s", logged)
	}
	Invalidate(livePublic)
	if line := c.next(t, 5*time.Second); !strings.HasPrefix(line, `["refresh","uiLiveTest.public",`) {
		t.Errorf("the other name is not served: %s", line)
	}
}

// Scenarios "Middleware renews the session" and "Middleware ends the
// session", and a cookie of a refusing run: the connection's answer sets
// what the chains set, as any answer does.
func TestLiveServeCookies(t *testing.T) {
	var ending atomic.Bool
	withChain(t, "uiLiveTest.guarded", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if ending.Load() {
				EndSession(r.Context())
			} else {
				StartSession(r.Context(), time.Hour)
			}
			next.ServeHTTP(rw, r)
		})
	})
	withChain(t, "uiLiveTest.panics", func(http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			SetCookie(r.Context(), "refused", "x", time.Hour)
			http.Error(rw, "no", http.StatusForbidden)
		})
	})
	server := liveServer(t)
	refused := wireName(render.Dev, "refused") + "=x;"
	c := connect(t, server, liveBody("uiLiveTest.guarded", "uiLiveTest.panics"), nil)
	if cookies := c.res.Header.Values("Set-Cookie"); len(cookies) != 2 || !strings.HasPrefix(cookies[0], wireName(render.Dev, sessionCookie)+"=") ||
		strings.Contains(cookies[0], "Max-Age=0") || !strings.HasPrefix(cookies[1], refused) {
		t.Errorf("renewing middleware: Set-Cookie %q", cookies)
	}
	ending.Store(true)
	c = connect(t, server, liveBody("uiLiveTest.guarded", "uiLiveTest.panics"), func(r *http.Request) {
		r.AddCookie(&http.Cookie{Name: wireName(render.Dev, sessionCookie), Value: strings.Repeat("A", 43)})
	})
	cookies := c.res.Header.Values("Set-Cookie")
	if len(cookies) != 2 || !strings.HasPrefix(cookies[0], wireName(render.Dev, sessionCookie)+"=") ||
		!strings.Contains(cookies[0], "Max-Age=0") || !strings.HasPrefix(cookies[1], refused) {
		t.Errorf("ending middleware: Set-Cookie %q", cookies)
	}
}

// Scenario "Limit reached": 503 with Retry-After: 60 after the request
// checks, the body unread and no middleware run; one warning a minute.
func TestLiveServeTotalLimit(t *testing.T) {
	logged := captureCallLog(t)
	var runs atomic.Int64
	withChain(t, "uiLiveTest.guarded", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			runs.Add(1)
			next.ServeHTTP(rw, r)
		})
	})
	hub.mu.Lock()
	old := hub.conns
	hub.conns = liveMaxConns
	hub.mu.Unlock()
	t.Cleanup(func() {
		hub.mu.Lock()
		hub.conns = old
		hub.mu.Unlock()
	})
	liveCappedLogged.Store(0)
	for range 3 {
		body := &countingReader{r: strings.NewReader(liveBody("uiLiveTest.guarded"))}
		// A connection served by mistake is held: the deadline ends it.
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		r := httptest.NewRequestWithContext(ctx, http.MethodPost, livePath, body)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		rw := httptest.NewRecorder()
		Assets().ServeHTTP(rw, r)
		if rw.Code != http.StatusServiceUnavailable || rw.Header().Get("Retry-After") != "60" {
			t.Errorf("%d %v", rw.Code, rw.Header())
		}
		if body.n != 0 {
			t.Errorf("%d bytes of the body read", body.n)
		}
	}
	if runs.Load() != 0 {
		t.Errorf("the middleware ran %d times", runs.Load())
	}
	if n := strings.Count(logged.String(), "most live connections"); n != 1 {
		t.Errorf("%d warnings: %s", n, logged)
	}
	// The request checks come first: a refused request is not counted as
	// over the limit.
	r := httptest.NewRequest(http.MethodPost, livePath, strings.NewReader("{}"))
	rw := httptest.NewRecorder()
	Assets().ServeHTTP(rw, r)
	if rw.Code != http.StatusForbidden {
		t.Errorf("without the header at the limit: %d", rw.Code)
	}
}

// A connection whose chain is still running counts toward the total: the
// cap holds while the checks run.
func TestLiveServeSlowChainCounts(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	withChain(t, "uiLiveTest.guarded", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			once.Do(func() { close(entered) })
			<-release
			next.ServeHTTP(rw, r)
		})
	})
	server := liveServer(t)
	hub.mu.Lock()
	old := hub.conns
	hub.conns = liveMaxConns - 1
	hub.mu.Unlock()
	t.Cleanup(func() {
		hub.mu.Lock()
		hub.conns = old
		hub.mu.Unlock()
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	slow := make(chan *http.Response, 1)
	go func() {
		res, err := server.Client().Do(liveRequest(ctx, server.URL, liveBody("uiLiveTest.guarded"), nil))
		if err == nil {
			slow <- res
		}
		close(slow)
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("the chain did not run")
	}
	res, err := server.Client().Do(liveRequest(context.Background(), server.URL, liveBody("uiLiveTest.public"), nil))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("while a chain runs at the limit: %d, want 503", res.StatusCode)
	}
	close(release)
	if res := <-slow; res != nil {
		res.Body.Close()
	}
	cancel()
	// The slow connection ends before the count is put back.
	waitFor(t, 5*time.Second, "the slow connection ended", func() bool { return liveConns() == liveMaxConns-1 })
}

// A live connection of another visitor's page is opened, its names kept as
// their guards say, and marked.
func TestLiveConnectVisitor(t *testing.T) {
	server := liveServer(t)
	testReadVisitor(t, http.StatusOK, func(edit func(r *http.Request)) (int, http.Header) {
		c := connect(t, server, liveBody("uiLiveTest.public"), edit)
		if line := c.next(t, 5*time.Second); !strings.HasPrefix(line, `["open",["uiLiveTest.public"],`) {
			t.Errorf("open frame %s", line)
		}
		return c.res.StatusCode, c.res.Header
	})
}
