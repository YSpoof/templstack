package ui

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// lateChain is the middleware of the resource uiResourceTest.how in these
// tests: the mode its request names in X-Late says what it does around its
// next, and only for that resource's own request; every other request
// passes it untouched.
//
//	status: WriteHeader(418) after next        body: Write("late") after next
//	both:   both, in that order                before: a header line before next
//	after:  a header line after next           hook: a writer whose WriteHeader
//	refuse: 403 without next                   and Write each add a Set-Cookie
func lateChain(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		mode := r.Header.Get("X-Late")
		if r.URL.Path != resourcePath+"uiResourceTest.how" {
			mode = ""
		}
		switch mode {
		case "before":
			rw.Header().Add("X-Before", "1")
		case "hook":
			rw = &cookieHook{ResponseWriter: rw}
		case "refuse":
			http.Error(rw, "403 forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(rw, r)
		switch mode {
		case "status":
			rw.WriteHeader(http.StatusTeapot)
		case "body":
			_, _ = rw.Write([]byte("late"))
		case "both":
			rw.WriteHeader(http.StatusTeapot)
			_, _ = rw.Write([]byte("late"))
		case "after":
			rw.Header().Add("X-After", "1")
		}
	})
}

// cookieHook is a writer that adds a Set-Cookie in its WriteHeader and
// another in its Write.
type cookieHook struct{ http.ResponseWriter }

func (w *cookieHook) WriteHeader(status int) {
	http.SetCookie(w.ResponseWriter, &http.Cookie{Name: "hookHeader", Value: "1"})
	w.ResponseWriter.WriteHeader(status)
}

func (w *cookieHook) Write(b []byte) (int, error) {
	http.SetCookie(w.ResponseWriter, &http.Cookie{Name: "hookWrite", Value: "1"})
	return w.ResponseWriter.Write(b)
}

// lateServer serves the page /posts/{id}, the resource uiResourceTest.how
// behind lateChain and uiResourceTest.rows behind lateChain and countChain,
// a chain of its own that the page's runs whole.
type lateServer struct {
	h     http.Handler
	frame string
	logs  *bytes.Buffer
	told  func() []Failure
}

func newLateServer(t *testing.T) lateServer {
	t.Helper()
	var logs bytes.Buffer
	withLog(t, &logs)
	told := recordFailures(t)
	withResourceChain(t, "uiResourceTest.how", lateChain)
	page := withResourceChain(t, "uiResourceTest.rows", lateChain, countChain)
	h := viewNavHandler(t, page)
	_, frame := navigation(h, "/posts/3", nil)
	return lateServer{h, frame, &logs, told}
}

func lateMode(mode string) func(r *http.Request) {
	return func(r *http.Request) { r.Header.Set("X-Late", mode) }
}

const (
	lateReads = `[["uiResourceTest.how",["3"]],["uiResourceTest.rows",["1"]]]`
	lateItems = `[["t","3"],["[{ID:i,Title:t}]",[{"ID":"1","Title":"row 1 <-->"}]]]`
	lateRows  = `["[{ID:i,Title:t}]",[{"ID":"1","Title":"row 1 <-->"}]]`
	// lateLog is the line a late write of lateChain logs.
	lateLog = "ui: the middleware of test uiResourceTest.how wrote after the resource uiResourceTest.how had answered: dropped"
)

// lateCase is what each path answers for a mode of lateChain: the header
// lines of the mode (X-Before, X-After, Set-Cookie) as sent, and whether
// the late write is logged. The status is 200 and the body the answer
// without the mode in every case.
type lateCase struct {
	mode   string
	header map[string][]string
	logged bool
}

// lateCases are the modes of lateChain that call next: a late status or
// body is dropped and logged once; header lines go out as the path sends
// them (hook, before and after differ by path).
func lateCases(before, after, hook map[string][]string) []lateCase {
	return []lateCase{
		{"status", nil, true},
		{"body", nil, true},
		{"both", nil, true},
		{"before", before, false},
		{"after", after, false},
		{"hook", hook, false},
	}
}

var (
	xBefore = map[string][]string{"X-Before": {"1"}}
	xAfter  = map[string][]string{"X-After": {"1"}}
)

// Scenario "A chain writes after next", on the resource's endpoint: the
// function's items are written inside next, so they are the first bytes and
// the status is 200 already; what the chain writes once they went out is
// dropped (the late body is no longer appended after the JSON) and logged
// once. A header line after next is lost, as net/http freezes the header
// when the first byte goes; one before next goes out once. A wrapper's
// Write hook runs at the items' write, so its Set-Cookie goes out; its
// WriteHeader hook never runs, as the status comes from the writer under
// it.
func TestResourceChainWritesAfterNextEndpoint(t *testing.T) {
	s := newLateServer(t)
	for _, c := range lateCases(xBefore, nil, map[string][]string{"Set-Cookie": {"hookWrite=1"}}) {
		t.Run(c.mode, func(t *testing.T) {
			rw := postResource("uiResourceTest.how", `[["3"]]`, lateMode(c.mode))
			lateCheck(t, rw, c, `[["t","3"]]`)
			if rw.Header().Get("X-After") != "" != (c.mode == "after") {
				t.Errorf("the header map after the answer: %v", rw.Header())
			}
			s.checkLog(t, c.logged)
		})
	}
	t.Run("several sets", func(t *testing.T) {
		rw := postResource("uiResourceTest.how", `[["3"],["fail"],["4"]]`, lateMode("both"))
		lateCheck(t, rw, lateCase{mode: "both"}, `[["t","3"],[404],["t","4"]]`)
		s.checkLog(t, true)
	})
	t.Run("unchanged", func(t *testing.T) {
		s.unchanged(t, func(mode, read string) *httptest.ResponseRecorder {
			return postResource("uiResourceTest.how", `[["`+read+`"]]`, lateMode(mode))
		})
	})
}

// Scenario "A chain writes after next", in a page data request: the items
// are written after every chain returned, and what a chain writes after
// its next returned is dropped and logged once, so the answer is 200 with
// the items alone. A wrapper's hooks never run, the items go through the
// page's writer, so its Set-Cookie is not sent. A header line before or
// after next goes out once. The other resource's item is the same in
// every mode.
func TestResourceChainWritesAfterNextPageData(t *testing.T) {
	s := newLateServer(t)
	for _, c := range lateCases(xBefore, xAfter, nil) {
		t.Run(c.mode, func(t *testing.T) {
			rw := postData(s.h, "/posts/3", lateReads, lateMode(c.mode))
			lateCheck(t, rw, c, lateItems)
			if got := rw.Header().Get(pageHeader); got != currentBuild() {
				t.Errorf("the page header %q", got)
			}
			s.checkLog(t, c.logged)
		})
	}
	t.Run("the other read first", func(t *testing.T) {
		rw := postData(s.h, "/posts/3", `[["uiResourceTest.rows",["1"]],["uiResourceTest.how",["3"]]]`, lateMode("both"))
		lateCheck(t, rw, lateCase{mode: "both"}, "["+lateRows+`,["t","3"]]`)
		s.checkLog(t, true)
	})
	t.Run("unchanged", func(t *testing.T) {
		s.unchanged(t, func(mode, read string) *httptest.ResponseRecorder {
			return postData(s.h, "/posts/3", `[["uiResourceTest.how",["`+read+`"]],["uiResourceTest.rows",["1"]]]`, lateMode(mode))
		})
	})
}

// Scenario "A chain writes after next", in a view navigation: the frame
// document is written after every chain returned, as a page data request's
// items are, so a chain's late status or body is dropped and logged once:
// 200 with X-Templstack-View: 1 and the frame document alone. The header
// lines go out once; a wrapper's Set-Cookie is not sent.
func TestResourceChainWritesAfterNextViewNavigation(t *testing.T) {
	s := newLateServer(t)
	read := func(mode, how string) *httptest.ResponseRecorder {
		return postView(s.h, "/posts/3", `[["uiResourceTest.how",["`+how+`"]],["uiResourceTest.rows",["1"]]]`, s.frame, "", lateMode(mode))
	}
	plain := read("", "3")
	doc := renderToken.ReplaceAllString(plain.Body.String(), "TOKEN")
	if plain.Code != 200 || plain.Header().Get(viewHeader) != "1" || !strings.HasPrefix(doc, "<!DOCTYPE html>") {
		t.Fatalf("without a late write: %d %v\n%s", plain.Code, plain.Header(), doc)
	}
	for _, c := range lateCases(xBefore, xAfter, nil) {
		t.Run(c.mode, func(t *testing.T) {
			rw := read(c.mode, "3")
			if got := renderToken.ReplaceAllString(rw.Body.String(), "TOKEN"); got != doc {
				t.Errorf("the body %.120q, want the frame document alone", got)
			}
			if rw.Code != 200 || rw.Header().Get(viewHeader) != "1" || rw.Header().Get(pageHeader) != currentBuild() {
				t.Errorf("%d %v", rw.Code, rw.Header())
			}
			lateHeader(t, rw, c)
			s.checkLog(t, c.logged)
		})
	}
	t.Run("unchanged", func(t *testing.T) { s.unchanged(t, read) })
}

// unchanged checks, on the path read serves (a mode of lateChain and the
// argument of uiResourceTest.how), what the drop leaves as it was: a chain
// that refuses without next answers the whole request 403, nothing logged;
// a late write after a read that redirected leaves the redirect answer as
// it is without one, the late write logged once.
func (s lateServer) unchanged(t *testing.T, read func(mode, how string) *httptest.ResponseRecorder) {
	t.Helper()
	if rw := read("refuse", "3"); rw.Code != http.StatusForbidden || rw.Body.String() != "403 forbidden\n" {
		t.Errorf("refused: %d %q", rw.Code, rw.Body)
	}
	s.checkLog(t, false)
	want := read("", "redirect")
	s.checkLog(t, false)
	got := read("both", "redirect")
	if got.Code != want.Code || got.Body.String() != want.Body.String() || !equalHeader(got.Result().Header, want.Result().Header) {
		t.Errorf("redirected: %d %v %q, want %d %v %q", got.Code, got.Result().Header, got.Body, want.Code, want.Result().Header, want.Body)
	}
	if want.Header().Get(redirectHeader) != "/signin" {
		t.Errorf("no redirect answer: %d %v", want.Code, want.Header())
	}
	s.checkLog(t, true)
}

// equalHeader reports whether a and b hold the same lines.
func equalHeader(a, b http.Header) bool {
	if len(a) != len(b) {
		return false
	}
	for name, values := range a {
		if !slices.Equal(values, b[name]) {
			return false
		}
	}
	return true
}

// lateCheck checks rw, the answer of a mode: 200, JSON, its header lines,
// and the body, items alone.
func lateCheck(t *testing.T, rw *httptest.ResponseRecorder, c lateCase, items string) {
	t.Helper()
	if got := rw.Body.String(); got != items {
		t.Errorf("the body %q, want %q", got, items)
	}
	if rw.Code != http.StatusOK || rw.Header().Get("Content-Type") != "application/json" {
		t.Errorf("%d %v", rw.Code, rw.Header())
	}
	lateHeader(t, rw, c)
}

// lateHeader checks the header lines of an answer of a mode as they were
// sent: only the lines the case lists, each once.
func lateHeader(t *testing.T, rw *httptest.ResponseRecorder, c lateCase) {
	t.Helper()
	sent := rw.Result().Header
	for _, name := range []string{"X-Before", "X-After", "Set-Cookie"} {
		if !slices.Equal(sent[name], c.header[name]) {
			t.Errorf("%s %q, want %q", name, sent[name], c.header[name])
		}
	}
}

// checkLog checks what was logged since the last check: lateLog once when
// logged is set, else nothing; and that the error hook was told nothing.
func (s lateServer) checkLog(t *testing.T, logged bool) {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(s.logs.String()), "\n")
	switch {
	case !logged && s.logs.Len() != 0,
		logged && (len(lines) != 1 || !strings.Contains(lines[0], "level=WARN") || !strings.Contains(lines[0], lateLog)):
		t.Errorf("logged %q, want the late write logged: %v", s.logs, logged)
	}
	if told := s.told(); len(told) != 0 {
		t.Errorf("told %v", told)
	}
	s.logs.Reset()
}

// A chain's write after next changes neither the status nor the bytes of
// a batch's answer: the items, or the frame document, alone with 200.
func TestLateWriteDroppedInBatch(t *testing.T) {
	s := newLateServer(t)
	for _, mode := range []string{"status", "body", "both"} {
		rw := postData(s.h, "/posts/3", lateReads, lateMode(mode))
		if rw.Code != http.StatusOK || rw.Body.String() != lateItems {
			t.Errorf("page data, %s: %d %q, want 200 %q", mode, rw.Code, rw.Body, lateItems)
		}
		vn := postView(s.h, "/posts/3", lateReads, s.frame, "", lateMode(mode))
		if vn.Code != http.StatusOK || vn.Body.String()[:5] != "<!DOC" {
			t.Errorf("view navigation, %s: %d %.40q, want 200 <!DOCTYPE", mode, vn.Code, vn.Body)
		}
	}
}

// uiResourceLateTest.save is a procedure whose answer carries reads of uiResourceTest.how.
var _ = NewProc0("uiResourceLateTest.save", func(cx *Cx) string {
	cx.Refresh(resourceHow)
	return ""
}, Refreshes(resourceHow))

// Scenario "A chain writes after next", for a read that rides in a
// mutation's answer: its chain writes to a writer whose answer goes
// nowhere, so what it writes after next changes nothing; it is dropped and
// logged once, as on the other paths, and the read rides.
func TestResourceChainWritesAfterNextRider(t *testing.T) {
	var logs bytes.Buffer
	withLog(t, &logs)
	s := lateServer{logs: &logs, told: recordFailures(t)}
	withResourceChain(t, "uiResourceTest.how", lateChain)
	for _, c := range []struct {
		mode   string
		logged bool
	}{{"", false}, {"status", true}, {"body", true}, {"both", true}} {
		rw := postCallTo(Assets(), "uiResourceLateTest.save", rideBody(`[]`, `["uiResourceTest.how",["3"]]`), lateMode(c.mode))
		if want := `{"result":["t",""],"resources":[["t","3"]]}`; rw.Code != http.StatusOK || rw.Body.String() != want {
			t.Errorf("%s: %d %q, want %q", c.mode, rw.Code, rw.Body, want)
		}
		s.checkLog(t, c.logged)
	}
}

// An endpoint behind a middleware that buffers its answer and sends it once
// next returned (http.TimeoutHandler) answers the items: they never went
// through the chain's writer before next returned, so nothing is dropped
// or logged.
func TestResourceEndpointBufferedChain(t *testing.T) {
	var logs bytes.Buffer
	withLog(t, &logs)
	withResourceChain(t, "uiResourceTest.how", func(next http.Handler) http.Handler {
		return http.TimeoutHandler(next, time.Minute, "503 timeout")
	})
	rw := postResource("uiResourceTest.how", `[["3"],["4"]]`, nil)
	if rw.Code != http.StatusOK || rw.Body.String() != `[["t","3"],["t","4"]]` || logs.Len() != 0 {
		t.Errorf("%d %q, logged %q", rw.Code, rw.Body, &logs)
	}
}
