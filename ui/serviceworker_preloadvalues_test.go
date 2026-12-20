package ui

import (
	"net/http"
	"testing"
)

// TestServiceWorkerNetworkPreloadValues: the navigation preload of a page of
// Network is recognised by the header's presence, not its value: the worker
// sends `true` by default, and NavigationPreloadManager.setHeaderValue lets
// the application send any text, or none. Each is answered 204 without
// reaching next; a request without the header reaches it.
func TestServiceWorkerNetworkPreloadValues(t *testing.T) {
	calls := 0
	h := ServiceWorker(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }), Worker{Network: []string{"/cleanup"}})
	for _, values := range [][]string{{""}, {"1"}, {"false"}, {"preload for /cleanup"}, {"true", "other"}} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			rec := workerGet(t, h, method, "/cleanup", http.Header{"Service-Worker-Navigation-Preload": values})
			if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Vary") != "Service-Worker-Navigation-Preload" {
				t.Errorf("%s %q: %d %v %q", method, values, rec.Code, rec.Header(), rec.Body)
			}
		}
	}
	if calls != 0 {
		t.Fatalf("next ran %d times for preloads", calls)
	}
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		calls = 0
		workerGet(t, h, method, "/cleanup", nil)
		if calls != 1 {
			t.Errorf("%s without the header: next ran %d times, want 1", method, calls)
		}
	}
}
