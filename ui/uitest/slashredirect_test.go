package uitest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The other form of a slash page's address (/pub for /pub/, ui/slash.go):
// a POST, with or without the runtime's navigation header, gets the HTTP
// redirect 308 with Location, which a browser follows with the POST's
// method and body; a HEAD of the runtime's navigation gets the redirect
// answer a GET of it gets (204, the destination in X-Templstack-Redirect),
// a HEAD without it the 308. Every answer carries Vary naming the
// navigation header, so a cache never gives one for the other.
func TestSlashOtherFormKeepsTheMethod(t *testing.T) {
	c := slashVisitors[0].client(t)
	for _, s := range []struct {
		method   string
		navigate bool
		status   int
		location string
		redirect string
	}{
		{http.MethodPost, true, http.StatusPermanentRedirect, "/pub/", ""},
		{http.MethodPost, false, http.StatusPermanentRedirect, "/pub/", ""},
		{http.MethodHead, true, http.StatusNoContent, "", "/pub/"},
		{http.MethodHead, false, http.StatusPermanentRedirect, "/pub/", ""},
	} {
		r := httptest.NewRequest(s.method, "/pub", strings.NewReader("a=1"))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if s.navigate {
			r.Header.Set("X-Templstack-Navigate", "1")
		}
		a := c.Do(r)
		if a.Status != s.status || a.Header.Get("Location") != s.location || a.Header.Get("X-Templstack-Redirect") != s.redirect ||
			!strings.Contains(strings.Join(a.Header.Values("Vary"), ","), "X-Templstack-Navigate") {
			t.Errorf("%s, navigation %v: %d, Location %q, X-Templstack-Redirect %q, Vary %q; want %d %q %q",
				s.method, s.navigate, a.Status, a.Header.Get("Location"), a.Header.Get("X-Templstack-Redirect"), a.Header.Values("Vary"), s.status, s.location, s.redirect)
		}
	}
}
