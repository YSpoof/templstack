//go:build e2e

package e2e_test

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// What a test that waits for the runtime reports when it is not ready in
// time: both sides of every request, so one failure tells a server that
// failed or dropped an answer from a browser that failed or never sent a
// request. loggedServer keeps the server's side; a cdp that watches the
// network (watchNetwork) keeps Chrome's; notReady adds what the page saw.

// loggedServer is httptest.NewServer(handler) that keeps in memory a line
// for every connection opened or closed and every request answered: the
// time since the start, the connection (the client's port), method, path,
// status, the bytes written, how long the handler took, and the error of a
// write that failed. The log is printed when the test fails.
func loggedServer(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	log := &serverLog{start: time.Now()}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		begin := time.Now()
		w := &loggingWriter{ResponseWriter: rw}
		done := false
		defer func() {
			line := fmt.Sprintf("%s %s %s %d %dB %s", portOf(r.RemoteAddr), r.Method, r.URL.RequestURI(), w.status, w.bytes, time.Since(begin).Round(time.Microsecond))
			if w.err != nil {
				line += " write error: " + w.err.Error()
			}
			if !done {
				line += " panicked"
			}
			log.add(begin, line)
		}()
		handler.ServeHTTP(w, r)
		done = true
	}))
	server.Config.ConnState = func(c net.Conn, state http.ConnState) {
		if state == http.StateNew || state == http.StateClosed || state == http.StateHijacked {
			log.add(time.Now(), portOf(c.RemoteAddr().String())+" "+state.String())
		}
	}
	server.Start()
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("server log of %s:\n%s", server.URL, log)
		}
	})
	return server
}

// portOf returns the port of address, which names the connection.
func portOf(address string) string {
	_, port, _ := net.SplitHostPort(address)
	return ":" + port
}

// serverLog is loggedServer's log.
type serverLog struct {
	sync.Mutex
	start time.Time
	lines []string
}

func (l *serverLog) add(at time.Time, line string) {
	l.Lock()
	defer l.Unlock()
	l.lines = append(l.lines, fmt.Sprintf("+%.3fs %s", at.Sub(l.start).Seconds(), line))
}

func (l *serverLog) String() string {
	l.Lock()
	defer l.Unlock()
	return strings.Join(l.lines, "\n")
}

// loggingWriter records the status, the bytes and the first failed write
// of an answer.
type loggingWriter struct {
	http.ResponseWriter
	status, bytes int
	err           error
}

func (w *loggingWriter) WriteHeader(code int) {
	if w.status == 0 && code >= 200 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *loggingWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(p)
	w.bytes += n
	if err != nil && w.err == nil {
		w.err = err
	}
	return n, err
}

// Flush is for code that asserts http.Flusher; http.ResponseController
// finds the rest through Unwrap.
func (w *loggingWriter) Flush() { http.NewResponseController(w.ResponseWriter).Flush() }

func (w *loggingWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// networkLog is Chrome's side of every request of the attached page, from
// the Network domain's events, in the order the requests were sent.
type networkLog struct {
	byID  map[string]*netRequest
	order []*netRequest
}

// netRequest is one request as Chrome saw it. Times are Chrome's monotonic
// seconds.
type netRequest struct {
	url        string
	sent, end  float64
	status     int
	connection float64
	reused     bool
	finished   bool
	// failure is the error text of a request that failed, with "canceled"
	// and the reason it was blocked when there is one.
	failure string
}

// note records one Network event.
func (l *networkLog) note(method string, params jsontext.Value) {
	var event struct {
		RequestID string  `json:"requestId"`
		Timestamp float64 `json:"timestamp"`
		Request   struct {
			URL string `json:"url"`
		} `json:"request"`
		Response struct {
			Status           int     `json:"status"`
			ConnectionID     float64 `json:"connectionId"`
			ConnectionReused bool    `json:"connectionReused"`
		} `json:"response"`
		ErrorText     string `json:"errorText"`
		Canceled      bool   `json:"canceled"`
		BlockedReason string `json:"blockedReason"`
	}
	if json.Unmarshal(params, &event) != nil {
		return
	}
	request := l.byID[event.RequestID]
	if request == nil {
		if method != "Network.requestWillBeSent" {
			return
		}
		request = &netRequest{sent: event.Timestamp}
		l.byID[event.RequestID] = request
		l.order = append(l.order, request)
	}
	switch method {
	case "Network.requestWillBeSent":
		request.url = event.Request.URL
	case "Network.responseReceived":
		request.status, request.connection, request.reused = event.Response.Status, event.Response.ConnectionID, event.Response.ConnectionReused
	case "Network.loadingFinished":
		request.finished, request.end = true, event.Timestamp
	case "Network.loadingFailed":
		request.end = event.Timestamp
		request.failure = event.ErrorText
		if event.Canceled {
			request.failure += " canceled"
		}
		if event.BlockedReason != "" {
			request.failure += " blocked: " + event.BlockedReason
		}
	}
}

// String lists every request: when it was sent after the first, its path,
// status, connection, and how it ended.
func (l *networkLog) String() string {
	if len(l.order) == 0 {
		return "no request"
	}
	first := l.order[0].sent
	var lines []string
	for _, request := range l.order {
		line := fmt.Sprintf("+%.3fs %s %d conn %v", request.sent-first, pathOf(request.url), request.status, request.connection)
		if request.reused {
			line += " reused"
		}
		switch {
		case request.failure != "":
			line += fmt.Sprintf(" FAILED %s after %.3fs", request.failure, request.end-request.sent)
		case request.finished:
			line += fmt.Sprintf(" finished after %.3fs", request.end-request.sent)
		default:
			line += " PENDING"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// pathOf returns the path of address, or address when it has none.
func pathOf(address string) string {
	if _, rest, ok := strings.Cut(address, "://"); ok {
		if i := strings.IndexByte(rest, '/'); i >= 0 {
			return rest[i:]
		}
	}
	return address
}

// watchNetwork turns on the Network domain of the attached page, so that
// the requests from now on are in c.network.
func (c *cdp) watchNetwork() {
	c.t.Helper()
	c.network = &networkLog{byID: map[string]*netRequest{}}
	c.pipe.Event = func(method string, params jsontext.Value) {
		if strings.HasPrefix(method, "Network.") {
			c.network.note(method, params)
		}
	}
	c.call("Network.enable", map[string]any{})
}

// chromeLog keeps the last 8 KiB of what Chrome writes to its standard
// error, printed when the test fails without the lines of D-Bus, which the
// tests run without.
func chromeLog(t *testing.T) *tailBuffer {
	log := &tailBuffer{}
	t.Cleanup(func() {
		if t.Failed() {
			lines := slices.DeleteFunc(strings.Split(log.String(), "\n"), func(line string) bool { return strings.Contains(line, ":dbus/") })
			t.Logf("Chrome's log, the end:\n%s", strings.Join(lines, "\n"))
		}
	})
	return log
}

// tailBuffer is an io.Writer that keeps the last 8 KiB written.
type tailBuffer struct {
	sync.Mutex
	data []byte
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.Lock()
	defer b.Unlock()
	b.data = append(b.data, p...)
	if extra := len(b.data) - 8<<10; extra > 0 {
		b.data = b.data[extra:]
	}
	return len(p), nil
}

func (b *tailBuffer) String() string {
	b.Lock()
	defer b.Unlock()
	return string(b.data)
}

// runtimeModules returns every module runtime.js imports statically,
// itself first, in breadth-first order, the order the browser asks for
// them, from the golden import graph.
var runtimeModules = sync.OnceValue(func() []string {
	data, err := os.ReadFile("../testdata/imports.json")
	if err != nil {
		return nil
	}
	var graph map[string]struct {
		Static []string `json:"static"`
	}
	if json.Unmarshal(data, &graph) != nil {
		return nil
	}
	order := []string{"runtime.js"}
	for i := 0; i < len(order); i++ {
		for _, module := range graph[order[i]].Static {
			if !slices.Contains(order, module) {
				order = append(order, module)
			}
		}
	}
	return order
})

// notReady tells why the page's runtime is not ready: the address, the
// document's state and visibility, what the recorder saw fail or throw
// (when the page has it), each resource the page loaded with its status,
// bytes and times, the modules of the runtime's static graph with no
// resource entry, and Chrome's log of every request when it was watched.
func (c *cdp) notReady() string {
	c.t.Helper()
	var page struct {
		Href       string   `json:"href"`
		State      string   `json:"state"`
		Visibility string   `json:"visibility"`
		Uncaught   []string `json:"uncaught"`
		Resources  [][]any  `json:"resources"`
	}
	raw := c.evaluate(`({ href: location.href, state: document.readyState, visibility: document.visibilityState,
  uncaught: globalThis.e2eUncaught ?? ["(no recorder)"],
  resources: performance.getEntriesByType("resource").map((e) => [new URL(e.name).pathname, e.responseStatus, e.transferSize, Math.round(e.startTime), Math.round(e.duration)]) })`)
	if err := json.Unmarshal([]byte(raw), &page); err != nil {
		return raw
	}
	var report bytes.Buffer
	fmt.Fprintf(&report, "%s %s %s; failed or uncaught: %s\nresources (path status bytes start duration ms):", page.Href, page.State, page.Visibility, strings.Join(page.Uncaught, " | "))
	loaded := map[string]bool{}
	for _, entry := range page.Resources {
		fmt.Fprintf(&report, "\n  %v", entry)
		if name, ok := entry[0].(string); ok {
			loaded[path.Base(name)] = true
		}
	}
	var missing []string
	for _, module := range runtimeModules() {
		if !loaded[module] {
			missing = append(missing, module)
		}
	}
	fmt.Fprintf(&report, "\nmodules of the runtime's static graph without a resource entry (%d of %d, in request order): %s", len(missing), len(runtimeModules()), strings.Join(missing, " "))
	if c.network != nil {
		fmt.Fprintf(&report, "\nChrome's requests:\n%s", c.network)
	}
	return report.String()
}
