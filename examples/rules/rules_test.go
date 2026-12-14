package main

import (
	"net/http"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest"
)

// TestRules checks the rules of app: a document load of an old path gets the
// redirect, the runtime's fetch of a link gets the 204 it follows in place,
// every page carries the frame header and the browser files do not.
func TestRules(t *testing.T) {
	client := uitest.New(t, app())
	for _, c := range []struct {
		path, navigate string
		status         int
		location       string // Location, or X-Templstack-Redirect for a 204
		frame          string
	}{
		// A wildcard rule: the rest is copied, escaped, with the query.
		{"/blog/1", "", 308, "/posts/1", "DENY"},
		{"/blog/1/x?page=2", "", 308, "/posts/1/x?page=2", "DENY"},
		{"/blog/a%20b/c%3Fd", "", 308, "/posts/a%20b/c%3Fd", "DENY"},
		// A rule over a page pattern is followed in place, by a fetch of the
		// runtime; the document load gets the redirect itself.
		{"/posts/latest", "", 307, "/posts/3", "DENY"},
		{"/posts/latest", "1", 204, "/posts/3", "DENY"},
		// What no rule names goes to the handler, with the header.
		{"/posts/1", "", 200, "", "DENY"},
		{"/blog", "", 404, "", "DENY"},
		// The browser files never see a rule.
		{"/_templstack/runtime.js", "", 200, "", ""},
	} {
		get := client.Get
		if c.navigate != "" {
			get = client.Navigate
		}
		rec := get(c.path)
		location := rec.Header.Get("Location")
		if rec.Status == http.StatusNoContent {
			location = rec.Header.Get("X-Templstack-Redirect")
			if rec.Header.Get("X-Templstack-Page") == "" {
				t.Errorf("%s navigate %q: 204 without X-Templstack-Page", c.path, c.navigate)
			}
		}
		if rec.Status != c.status || location != c.location || rec.Header.Get("X-Frame-Options") != c.frame {
			t.Errorf("%s navigate %q: %d, to %q, X-Frame-Options %q; want %d %q %q",
				c.path, c.navigate, rec.Status, location, rec.Header.Get("X-Frame-Options"), c.status, c.location, c.frame)
		}
	}
}

// TestRulesAreChecked: a mistake in a rule panics when ui.Rules is called, so
// it shows at start-up, not in a request.
func TestRulesAreChecked(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a redirect rule without a status did not panic")
		}
	}()
	ui.Rules(Handler(), ui.Rule{Path: "/old", Redirect: "/new"})
}
