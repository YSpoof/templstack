package ui

import "net/http"

// refuseStale answers a request the browser runtime made for a page of
// another build, and reports whether it did: 412 Precondition Failed, with
// the server's build in X-Templstack-Page, so the runtime reloads the page.
// The page's build travels in the same header; a request without it (curl,
// a test, a page rendered before the check) is served. Every handler of
// requests the runtime makes with X-Templstack-Request: 1 calls it before it
// reads anything: a page of another build may number its signals otherwise,
// and its values would land on other signals.
func refuseStale(rw http.ResponseWriter, r *http.Request) bool {
	sent := r.Header.Values(pageHeader)
	if len(sent) == 0 {
		return false
	}
	build := currentBuild()
	if len(sent) == 1 && sent[0] == build {
		return false
	}
	rw.Header().Set(pageHeader, build)
	rw.Header().Set("Cache-Control", "no-store")
	http.Error(rw, "412 precondition failed: the page is of another build; reload it", http.StatusPreconditionFailed)
	return true
}
