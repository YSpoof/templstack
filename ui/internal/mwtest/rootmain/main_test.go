package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
)

// A test binary names the root package by its import path, not main: its
// procedures, and those of the packages below it, are behind the chain
// registered as main all the same.
func TestRootMainGuardedInATestBinary(t *testing.T) {
	for _, name := range []string{"rootmain.purge", "rootmain.audit"} {
		r := httptest.NewRequest(http.MethodPost, ui.AssetsPath+"call/"+name, strings.NewReader("[]"))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		rw := httptest.NewRecorder()
		ui.Assets().ServeHTTP(rw, r)
		if rw.Code != http.StatusForbidden {
			t.Errorf("%s: %d %q, want the middleware's 403", name, rw.Code, rw.Body)
		}
	}
}
