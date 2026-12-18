package ui

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// A resource's chain may answer while the resource still runs:
// http.TimeoutHandler runs the handler in a goroutine of its own and
// answers 503 at its deadline. The data request, or the view navigation,
// is then that answer, and what the late run gives is dropped: it never
// writes what the request's goroutine reads (run with -race).
func TestPageDataChainAnswersWhileAReadRuns(t *testing.T) {
	m := withResourceChain(t, "uiResourceTest.how", func(next http.Handler) http.Handler {
		limited := http.TimeoutHandler(next, 20*time.Millisecond, "503 timeout")
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, resourcePath) {
				limited.ServeHTTP(rw, r)
				return
			}
			next.ServeHTTP(rw, r)
		})
	})
	h := dataHandler(t, m)
	for range 20 {
		rw := postData(h, "/posts/1", `[["uiResourceTest.how",["wait"]],["uiResourceTest.rows",["1"]]]`, nil)
		if rw.Code != http.StatusServiceUnavailable || strings.Contains(rw.Body.String(), "late") {
			t.Fatalf("%d %q", rw.Code, rw.Body)
		}
	}
	// A view navigation runs its reads the same way.
	vh := viewNavHandler(t, m)
	_, frame := navigation(vh, "/posts/3", nil)
	for range 20 {
		rw := postView(vh, "/posts/3", `[["uiViewNavAudience.mine",[]],["uiResourceTest.how",["wait"]],["uiResourceTest.rows",["1"]]]`, frame, "", nil)
		if rw.Code != http.StatusServiceUnavailable || rw.Header().Get(viewHeader) != "" || strings.Contains(rw.Body.String(), "late") {
			t.Fatalf("view navigation: %d %v %q", rw.Code, rw.Header(), rw.Body)
		}
	}
	time.Sleep(50 * time.Millisecond) // the late runs end
}
