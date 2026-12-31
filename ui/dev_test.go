package ui

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// setDev switches development mode for one test.
func setDev(t *testing.T, on bool) {
	t.Helper()
	t.Cleanup(render.SwitchDev(on))
}

func scriptsHTML(t *testing.T) string {
	t.Helper()
	var buf bytes.Buffer
	if err := Scripts().Render(context.Background(), &buf); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestDevModeOff(t *testing.T) {
	setDev(t, false)
	if got := scriptsHTML(t); strings.Contains(got, "data-templstack-dev") {
		t.Errorf("Scripts = %q, want no data-templstack-dev", got)
	}
	rw := httptest.NewRecorder()
	Assets().ServeHTTP(rw, httptest.NewRequest(http.MethodGet, devEventsPath, nil))
	if rw.Code != http.StatusNotFound {
		t.Errorf("events: status %d, want 404", rw.Code)
	}
}

// openEvents connects to the event stream and returns the lines up to the
// first message, and a function that closes the connection.
func openEvents(t *testing.T, url string) ([]string, func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url+devEventsPath, nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("status %d, Content-Type %q", res.StatusCode, res.Header.Get("Content-Type"))
	}
	var lines []string
	scanner := bufio.NewScanner(res.Body)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
		if strings.HasPrefix(scanner.Text(), "data: ") {
			break
		}
	}
	return lines, func() { cancel(); res.Body.Close() }
}

func TestDevModeOn(t *testing.T) {
	setDev(t, true)
	if got := scriptsHTML(t); got != preloadLinks("")+generatedLinks("exprs.js", "pages.js", "")+recoverElement("")+runtimeScriptStart()+` data-templstack-dev="`+buildID+`"></script>` {
		t.Errorf("Scripts = %q", got)
	}
	ended := make(chan struct{}, 2)
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		Assets().ServeHTTP(rw, r)
		ended <- struct{}{}
	}))
	defer server.Close()

	want := []string{"retry: 300", "", "data: " + buildID}
	first, close1 := openEvents(t, server.URL)
	second, close2 := openEvents(t, server.URL)
	for i, lines := range [][]string{first, second} {
		if strings.Join(lines, "\n") != strings.Join(want, "\n") {
			t.Errorf("connection %d: %q, want %q", i+1, lines, want)
		}
	}
	if buildID == "" {
		t.Error("empty build identity")
	}
	// The handler returns when the client goes away.
	close1()
	close2()
	for range 2 {
		select {
		case <-ended:
		case <-time.After(5 * time.Second):
			t.Fatal("the stream handler did not return after the client left")
		}
	}
}

func TestDevEventsEndOnShutdown(t *testing.T) {
	setDev(t, true)
	server := httptest.NewServer(Assets())
	defer server.Close()
	_, closeStream := openEvents(t, server.URL)
	defer closeStream()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Config.Shutdown(ctx); err != nil {
		t.Errorf("Shutdown: %v; the open stream kept the server", err)
	}
}

func TestDevEventsPing(t *testing.T) {
	setDev(t, true)
	old := devPing
	devPing = 10 * time.Millisecond
	t.Cleanup(func() { devPing = old })
	server := httptest.NewServer(Assets())
	defer server.Close()
	req, _ := http.NewRequest(http.MethodGet, server.URL+devEventsPath, nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	scanner := bufio.NewScanner(res.Body)
	for scanner.Scan() {
		if scanner.Text() == ": ping" {
			return
		}
	}
	t.Error("no comment line on an idle stream")
}

// Another site's page cannot open the stream. An empty Sec-Fetch-Site is
// none: the Origin decides (TestDevEventsRefuseOtherOrigin).
func TestDevEventsRefuseCrossSite(t *testing.T) {
	setDev(t, true)
	for _, site := range []string{"cross-site", "same-site"} {
		// A deadline, so a stream served by mistake ends the test.
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		r := httptest.NewRequest(http.MethodGet, devEventsPath, nil).WithContext(ctx)
		r.Host = "localhost"
		r.Header.Set("Sec-Fetch-Site", site)
		rw := httptest.NewRecorder()
		Assets().ServeHTTP(rw, r)
		if rw.Code != http.StatusForbidden {
			t.Errorf("Sec-Fetch-Site %q: status %d, want 403", site, rw.Code)
		}
	}
}

// A page of another origin cannot open the stream on a plain-http host
// that is not loopback, where the browser sends no Sec-Fetch-Site but sends
// Origin; a page of the same origin can.
func TestDevEventsRefuseOtherOrigin(t *testing.T) {
	setDev(t, true)
	for origin, want := range map[string]int{
		"http://evil.example":       http.StatusForbidden,
		"http://dev.localhost:8080": http.StatusForbidden,
		"null":                      http.StatusForbidden,
		"http://dev.localhost":      http.StatusOK,
	} {
		// A deadline, so a stream served ends the test.
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		r := httptest.NewRequest(http.MethodGet, devEventsPath, nil).WithContext(ctx)
		r.Host = "dev.localhost"
		r.Header.Set("Origin", origin)
		rw := httptest.NewRecorder()
		Assets().ServeHTTP(rw, r)
		if rw.Code != want {
			t.Errorf("Origin %q: status %d, want %d", origin, rw.Code, want)
		}
	}
}

// A server stop that begins while the first message is written still ends
// the stream: the hook exists before the first write.
func TestDevEventsStopDuringFirstWrite(t *testing.T) {
	setDev(t, true)
	srv := &http.Server{}
	ctx := context.WithValue(context.Background(), http.ServerContextKey, srv)
	r := httptest.NewRequest(http.MethodGet, devEventsPath, nil).WithContext(ctx)
	r.Host = "localhost"
	done := make(chan struct{})
	rw := &stopOnWrite{ResponseRecorder: httptest.NewRecorder(), srv: srv}
	go func() {
		serveDevEvents(rw, r)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the stream did not end after the server stopped during its first write")
	}
}

// stopOnWrite stops the server on the first write, as a stop that begins
// at that moment would.
type stopOnWrite struct {
	*httptest.ResponseRecorder
	srv     *http.Server
	stopped bool
}

func (s *stopOnWrite) Write(p []byte) (int, error) {
	if !s.stopped {
		s.stopped = true
		stop := s.srv.Shutdown
		stop(context.Background())
	}
	return s.ResponseRecorder.Write(p)
}

// The stream's identity names one start of the program: buildID is drawn
// from crypto/rand when the package starts, so two starts differ. A second
// draw by the same call is not the value of this process, and the value is
// text that needs no escaping.
func TestDevBuildIdentityIsRandomPerStart(t *testing.T) {
	if !regexp.MustCompile(`^[A-Z2-7]{26}$`).MatchString(buildID) {
		t.Fatalf("buildID %q is not 26 base32 characters", buildID)
	}
	seen := map[string]bool{buildID: true}
	for range 50 {
		next := rand.Text() // what a new start of the program draws
		if seen[next] {
			t.Fatalf("the generator repeated %q: two starts would share an identity", next)
		}
		seen[next] = true
	}
}

// The stream accepts a request without Sec-Fetch-Site (a browser that sends
// none, a command-line client), with an empty one, which is none, and the
// values same-origin and none; it refuses every other value.
func TestDevEventsSecFetchSiteValues(t *testing.T) {
	setDev(t, true)
	server := httptest.NewServer(Assets())
	defer server.Close()
	for _, c := range []struct {
		site   string // "-" sends no header
		status int
	}{
		{"-", 200}, {"same-origin", 200}, {"none", 200},
		{"", 200}, {"cross-site", 403}, {"same-site", 403}, {"SAME-ORIGIN", 403}, {"x", 403},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+devEventsPath, nil)
		if c.site != "-" {
			req.Header["Sec-Fetch-Site"] = []string{c.site}
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			cancel()
			t.Errorf("Sec-Fetch-Site %q: %v", c.site, err)
			continue
		}
		if res.StatusCode != c.status {
			t.Errorf("Sec-Fetch-Site %q: status %d, want %d", c.site, res.StatusCode, c.status)
		}
		res.Body.Close()
		cancel()
	}
}

// In development mode, pages, procedure calls, shard requests, the
// framework's files and the stream answer only requests for an IP address, localhost, a name under
// .localhost or a name of TEMPLSTACK_DEV_HOSTS, whatever the port: a page of
// another site cannot reach the development server under a name of its own
// that resolves to it (DNS rebinding). Outside development mode every host
// is served.
func TestDevModeRefusesOtherHosts(t *testing.T) {
	old := devHosts
	devHosts = parseDevHosts(" Dev.Example , ,box.lan")
	t.Cleanup(func() { devHosts = old })
	page := Page(func(*http.Request) templ.Component { return text("<p>page</p>") })
	requests := map[string]func() (http.Handler, *http.Request){
		"page": func() (http.Handler, *http.Request) { return page, httptest.NewRequest(http.MethodGet, "/", nil) },
		"call": func() (http.Handler, *http.Request) {
			return Assets(), httptest.NewRequest(http.MethodPost, callPath+"uiCallTest.count", strings.NewReader(`["1"]`))
		},
		"shard": func() (http.Handler, *http.Request) {
			return Assets(), httptest.NewRequest(http.MethodPost, shardPath+"uiShardTest.none", strings.NewReader(`{"instance":"1","args":[],"signals":{}}`))
		},
		"file": func() (http.Handler, *http.Request) {
			return Assets(), httptest.NewRequest(http.MethodGet, AssetsPath+"exprs.js", nil)
		},
		"stream": func() (http.Handler, *http.Request) {
			return Assets(), httptest.NewRequest(http.MethodGet, devEventsPath, nil)
		},
	}
	for _, on := range []bool{true, false} {
		setDev(t, on)
		for host, served := range map[string]bool{
			"127.0.0.1:8080": true, "[::1]:3000": true, "192.168.1.5": true, "localhost": true, "LOCALHOST:8080": true,
			"app.localhost:1": true, "dev.example": true, "box.lan:80": true,
			"evil.example": false, "localhost.evil.example": false, "example.com:8080": false, "": false,
		} {
			for name, request := range requests {
				h, r := request()
				ctx, cancel := context.WithTimeout(r.Context(), 100*time.Millisecond)
				r = r.WithContext(ctx)
				r.Host = host
				r.Header.Set("Content-Type", "application/json")
				r.Header.Set("X-Templstack-Request", "1")
				rw := httptest.NewRecorder()
				h.ServeHTTP(rw, r)
				cancel()
				refused := rw.Code == http.StatusForbidden && strings.Contains(rw.Body.String(), "TEMPLSTACK_DEV_HOSTS")
				if want := on && !served; refused != want {
					t.Errorf("development mode %v, %s for host %q: status %d, body %q; want refused %v", on, name, host, rw.Code, rw.Body, want)
				}
			}
		}
	}
}

// The server's WriteTimeout does not cut the development event stream, over
// HTTP/1.1 or HTTP/2: the pings go on past it.
func TestDevEventsOutlastWriteTimeout(t *testing.T) {
	setDev(t, true)
	old := devPing
	devPing = shortWriteTimeout / 5 // ten pings last twice the timeout
	t.Cleanup(func() { devPing = old })
	for _, h2 := range []bool{false, true} {
		server := httptest.NewUnstartedServer(Assets())
		server.Config.WriteTimeout = shortWriteTimeout
		server.EnableHTTP2 = h2
		server.StartTLS()
		req, _ := http.NewRequest(http.MethodGet, server.URL+devEventsPath, nil)
		res, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		pings := 0
		scanner := bufio.NewScanner(res.Body)
		for pings < 10 && scanner.Scan() {
			if scanner.Text() == ": ping" {
				pings++
			}
		}
		if pings < 10 {
			t.Errorf("HTTP/%d: the stream ended after %d pings: %v", res.ProtoMajor, pings, scanner.Err())
		}
		res.Body.Close()
		server.Close()
	}
}
