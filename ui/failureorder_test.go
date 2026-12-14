package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/a-h/templ"
)

func passOn(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { next.ServeHTTP(w, r) })
}

func panicAfterNext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		panic("after next")
	})
}

// recovered serves r through h and returns what h panicked with.
func recovered(h http.Handler, r *http.Request) (v any) {
	defer func() { v = recover() }()
	h.ServeHTTP(httptest.NewRecorder(), r)
	return nil
}

// A failing page behind a chain is told once; a middleware that panics
// after next leaves the failure told and its panic to net/http; the
// panic net/http uses to abort is no failure; a HEAD request is told as a
// GET is.
func TestPageFailureBehindChain(t *testing.T) {
	captureCallLog(t)
	got := recordFailures(t)
	page := servePage(failing("panic"), errorPage)
	get(behind(registerChain(nil, "example.com/hook/pass", passOn), page), http.MethodGet)
	wantFailures(t, "behind a chain", got(), Failure{Kind: "page", Status: 500})

	got = recordFailuresAgain(t)
	h := behind(registerChain(nil, "example.com/hook/panicAfter", panicAfterNext), page)
	if v := recovered(h, httptest.NewRequest(http.MethodGet, "/x", nil)); v != "after next" {
		t.Errorf("panic after next: recovered %v", v)
	}
	wantFailures(t, "panic after next", got(), Failure{Kind: "page", Status: 500})

	got = recordFailuresAgain(t)
	abort := servePage(func(*http.Request) templ.Component { panic(http.ErrAbortHandler) }, errorPage)
	if v := recovered(abort, httptest.NewRequest(http.MethodGet, "/x", nil)); v != http.ErrAbortHandler {
		t.Errorf("abort: recovered %v", v)
	}
	wantFailures(t, "abort", got())

	got = recordFailuresAgain(t)
	if rec := get(page, http.MethodHead); rec.Code != 500 {
		t.Errorf("HEAD: %d", rec.Code)
	}
	wantFailures(t, "HEAD", got(), Failure{Kind: "page", Status: 500})
}

// A failure logged after the report ran, from another goroutine, is told
// at once and once (run with -race to check the list's lock).
func TestFailureAfterTheReport(t *testing.T) {
	captureCallLog(t)
	got := recordFailures(t)
	r, report := collectFailures(httptest.NewRequest(http.MethodGet, "/x", nil))
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { logFailure(r, Failure{Kind: "page"}, "late") })
	}
	report()
	wg.Wait()
	if len(got()) != 4 {
		t.Errorf("told %d times, want 4", len(got()))
	}
}

// The fail frame of a stream is written before the hook runs.
func TestStreamFailFrameBeforeHook(t *testing.T) {
	captureCallLog(t)
	rec := httptest.NewRecorder()
	var body string
	hookTo(t, func(*http.Request, Failure) { body = rec.Body.String() })
	r := httptest.NewRequest(http.MethodPost, streamPath+"uiStreamTest.errAfter", strings.NewReader(`[]`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	Assets().ServeHTTP(rec, r)
	if !strings.HasSuffix(body, "[\"fail\"]\n") {
		t.Errorf("the hook saw %q", body)
	}
}

// OnError while failing requests are served: no data race (-race), and
// each failure is told at most once.
func TestOnErrorWhileServing(t *testing.T) {
	captureCallLog(t)
	t.Cleanup(func() { errorHook.Store(nil) })
	page := servePage(failing("error"), errorPage)
	var mu sync.Mutex
	told := 0
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { get(page, http.MethodGet) })
	}
	OnError(func(*http.Request, Failure) {
		mu.Lock()
		defer mu.Unlock()
		told++
	})
	wg.Wait()
	if told > 8 {
		t.Errorf("told %d times for 8 failures", told)
	}
}
