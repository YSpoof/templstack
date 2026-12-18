package ui

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"
)

// A form posted to a page mounted by hand, outside a route tree, is checked
// as a request (site, origin, build, _key, body type) before the page
// function runs to find whether the path names a page: a cross-site post
// never reaches application code.
func TestHandMountedFormChecksFirst(t *testing.T) {
	captureCallLog(t)
	runs := 0
	page := Page(func(*http.Request) templ.Component {
		runs++
		return text("<p>page</p>")
	})
	for _, c := range []struct {
		what string
		edit func(r *http.Request)
		want int
	}{
		{"cross-site", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, http.StatusForbidden},
		{"foreign Origin", func(r *http.Request) { r.Header.Del("Sec-Fetch-Site"); r.Header.Set("Origin", "https://evil.example") }, http.StatusForbidden},
		{"empty _key", badQuery("&_key="), http.StatusBadRequest},
		{"text body", func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, http.StatusUnsupportedMediaType},
		{"other build", func(r *http.Request) { r.Header.Set(requestHeader, "1"); r.Header.Set(pageHeader, "another") }, http.StatusPreconditionFailed},
	} {
		runs = 0
		r := namesRequest("/x?_form=uiNamesTest.form", "application/x-www-form-urlencoded", "A=1")
		r.Header.Del(requestHeader)
		c.edit(r)
		rw := httptest.NewRecorder()
		page.ServeHTTP(rw, r)
		if rw.Code != c.want || runs != 0 {
			t.Errorf("%s: %d %q, the page function ran %d times; want %d, none", c.what, rw.Code, rw.Body, runs, c.want)
		}
	}
	r := namesRequest("/x?_form=uiNamesTest.form", "application/x-www-form-urlencoded", "A=1")
	r.Header.Del(requestHeader)
	rw := httptest.NewRecorder()
	page.ServeHTTP(rw, r)
	if rw.Code != http.StatusSeeOther {
		t.Errorf("well formed: %d %q, want 303", rw.Code, rw.Body)
	}
}
