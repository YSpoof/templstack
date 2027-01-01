package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"
)

// The procedure, stream and shard of these tests count their runs.
var (
	staleRuns  atomic.Int64
	staleProc  = NewProc0("uiStaleTest.proc", func(cx *Cx) int { staleRuns.Add(1); return 1 })
	staleShard = NewShard0("uiStaleTest.shard", func() templ.Component { staleRuns.Add(1); return text("<p>x</p>") })
	_          = NewStream0("uiStaleTest.stream", func(cx *Cx, send func(int) error) error { staleRuns.Add(1); return send(1) })
)

// staleRequests are a call, a stream read and a shard request, with edit
// applied to each before it is served.
func staleRequests(edit func(r *http.Request)) map[string]*httptest.ResponseRecorder {
	stream := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, streamPath+"uiStaleTest.stream", strings.NewReader(`[]`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		edit(r)
		rw := httptest.NewRecorder()
		newStreamHandler().ServeHTTP(rw, r)
		return rw
	}
	return map[string]*httptest.ResponseRecorder{
		"call":   postCall("uiStaleTest.proc", `[]`, edit),
		"shard":  postShard("uiStaleTest.shard", `{"instance":"1","args":[],"signals":{}}`, edit),
		"stream": stream(),
	}
}

// Scenarios "Old page" and "Identities of an older build": the shared
// table's answer, nothing run.
func TestStaleSharedAnswer(t *testing.T) {
	var protocol struct {
		Headers      []string     `json:"headers"`
		HeadMarker   string       `json:"headMarker"`
		RegionMarker string       `json:"regionMarker"`
		Attributes   []string     `json:"attributes"`
		Failures     []failureRow `json:"failures"`
		Stale        failureRow   `json:"stale"`
		// Checked by TestVisitorSharedAnswer.
		Visitor failureRow `json:"visitor"`
		// Read by the runtime's tests only.
		TransitionTypes []string `json:"transitionTypes"`
	}
	readShared(t, "protocol.json", &protocol)
	row := protocol.Stale
	staleRuns.Store(0)
	for what, rw := range staleRequests(func(r *http.Request) { r.Header.Set(pageHeader, "000000000000000000000000") }) {
		if rw.Code != row.Status || rw.Body.String() != row.Body || rw.Header().Get("Content-Type") != row.Type {
			t.Errorf("%s: %d %q %q", what, rw.Code, rw.Header().Get("Content-Type"), rw.Body)
		}
		for name, value := range row.Headers {
			want := *value
			if want == "BUILD" {
				want = currentBuild()
			}
			if got := rw.Header().Get(name); got != want {
				t.Errorf("%s: %s %q, want %q", what, name, got, want)
			}
		}
	}
	if n := staleRuns.Load(); n != 0 {
		t.Errorf("%d runs for requests of another build", n)
	}
}

// Scenario "No header", and a request of the current build.
func TestStaleCurrentOrNoBuildServed(t *testing.T) {
	for name, edit := range map[string]func(r *http.Request){
		"no header":     func(r *http.Request) {},
		"current build": func(r *http.Request) { r.Header.Set(pageHeader, currentBuild()) },
	} {
		staleRuns.Store(0)
		for what, rw := range staleRequests(edit) {
			if rw.Code != http.StatusOK {
				t.Errorf("%s, %s: status %d %q", name, what, rw.Code, rw.Body)
			}
		}
		if n := staleRuns.Load(); n != 3 {
			t.Errorf("%s: %d runs, want 3", name, n)
		}
	}
}

// A request of another build is refused, not failed: the error hook hears
// nothing, and nothing is logged at error level.
func TestStaleIsNoFailure(t *testing.T) {
	failures := recordFailures(t)
	log := captureCallLog(t)
	staleRequests(func(r *http.Request) { r.Header.Set(pageHeader, "000000000000000000000000") })
	if got := failures(); len(got) != 0 {
		t.Errorf("reported %v", got)
	}
	if strings.Contains(log.String(), "ERROR") {
		t.Errorf("logged %s", log)
	}
}
