//go:build e2e

package e2e_test

import "net/http"

// anyBuild serves h's requests without the page's build: the pages of these
// tests are written by hand and announce a build of their own (procs1,
// reactive1, ...), which the navigation tests also answer with, so their
// runtime requests carry a build the server never had and would be answered
// 412 (add-build-check). Served as requests of a page from before the check;
// stale_e2e_test.go tests the check itself.
func anyBuild(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Del("X-Templstack-Page")
		h.ServeHTTP(w, r)
	})
}
