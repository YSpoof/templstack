package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// afterwards returns a middleware that hands the request on and, once the
// inner chain answered it, calls ErrorPage with status.
func afterwards(status int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r)
			ErrorPage(w, r, status)
		})
	}
}

// secondCalls is how many times the log of a request says ErrorPage was
// called again.
func secondCalls(log string) int {
	return strings.Count(log, "ui.ErrorPage: called again for a request it already answered")
}

// Two different middleware of one chain each call ErrorPage: the inner
// refuses with 404, the outer calls it with 503 once next returned. The
// first call answers, once: one page, the inner one's, one warning for the
// request, whatever the kind of request; another request is independent, and
// so are requests that run at once (go test -race).
func TestErrorPageCalledByTwoMiddleware(t *testing.T) {
	log := captureCallLog(t)
	h := errChainTree(t, afterwards(http.StatusServiceUnavailable), refusingWith(nil, http.StatusNotFound))
	check := func(kind string, rw *httptest.ResponseRecorder) {
		t.Helper()
		body := rw.Body.String()
		if rw.Code != http.StatusNotFound || strings.Count(body, "admin error 404") != 1 || strings.Contains(body, "error 503") || strings.Count(body, "<html") > 1 {
			t.Errorf("%s: %d\n%s", kind, rw.Code, body)
		}
	}
	for kind, rw := range misuseKinds(h) {
		check(kind, rw)
	}
	if n := secondCalls(log.String()); n != 3 {
		t.Errorf("%d warnings for 3 requests:\n%s", n, log)
	}
	log.Reset()

	// A second request of the same kind is independent: it is answered, and
	// warned of, as the first was.
	for kind, rw := range misuseKinds(h) {
		check("again, "+kind, rw)
	}
	if n := secondCalls(log.String()); n != 3 {
		t.Errorf("%d warnings for 3 more requests:\n%s", n, log)
	}
	log.Reset()

	const requests = 24
	var wg sync.WaitGroup
	answers := make([]*httptest.ResponseRecorder, requests)
	for i := range answers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			answers[i] = getPage(h, "/admin/x", nil)
		}()
	}
	wg.Wait()
	for i, rw := range answers {
		check("concurrent", rw)
		if t.Failed() {
			t.Logf("request %d", i)
			break
		}
	}
	if n := secondCalls(log.String()); n != requests {
		t.Errorf("%d warnings for %d concurrent requests", n, requests)
	}
}
