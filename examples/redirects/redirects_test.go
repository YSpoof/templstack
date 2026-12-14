package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestMoved: a Go page function returns ui.Moved, which answers 308 and the
// place it moved to, with no page.
func TestMoved(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/profile")
	if answer.Status != http.StatusPermanentRedirect || answer.Redirect() != "/account" || answer.Body != "" {
		t.Errorf("GET /profile: %d %v %q", answer.Status, answer.Header, answer.Body)
	}
}

// TestRedirect: a page that renders ui.Redirect gets 303 for a document
// load, and 204 with the destination in a header for the runtime's fetch of
// a page, which follows it in place. The destination is an absolute URL of
// an origin the program admitted.
func TestRedirect(t *testing.T) {
	const to = "https://pay.example/checkout"
	c := uitest.New(t, Handler())
	answer := c.Get("/checkout")
	if answer.Status != http.StatusSeeOther || answer.Redirect() != to || answer.Body != "" {
		t.Errorf("GET /checkout: %d %v %q", answer.Status, answer.Header, answer.Body)
	}
	answer = c.Navigate("/checkout")
	if answer.Status != http.StatusNoContent || answer.Redirect() != to || answer.Header.Get("Location") != "" {
		t.Errorf("GET /checkout from the runtime: %d %v", answer.Status, answer.Header)
	}
}

// TestVisit: the procedure redirects to a path of this site, as the browser
// calls it: 204 and the destination in a header. A value that is not a
// path of this site goes to "/" and never to the visitor's choice.
func TestVisit(t *testing.T) {
	c := uitest.New(t, Handler())
	for next, to := range map[string]string{
		"/account?from=home":            "/account?from=home",
		"//evil.example":                "/",
		"https://evil.example/":         "/",
		"https://pay.example/":          "/",
		`/\evil.example`:                "/",
		"javascript:alert(1)":           "/",
		"":                              "/",
		"/" + strings.Repeat("a", 4096): "/",
	} {
		answer := c.Call(visit, next)
		if answer.Status != http.StatusNoContent || answer.Redirect() != to || answer.Header.Get("Cache-Control") != "no-store" || answer.Body != "" {
			t.Errorf("visit %q: %d %v %q, want 204 to %q", next, answer.Status, answer.Header, answer.Body, to)
		}
	}
}
