package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPageReadsTheCookie renders the page with and without the preference.
// A value that is no known theme reads as the default. The cookies are sent
// as written, by hand: the names of both modes and a value that does not
// decode are what the test is about.
func TestPageReadsTheCookie(t *testing.T) {
	for cookie, want := range map[string]string{
		"":                      "light",
		"__Host-theme=dark":     "dark",
		"__Host-theme=light":    "light",
		"__Host-theme=hotpink":  "light",
		"theme=dark":            "light", // the name of development mode is not read here
		"__Host-theme=%E0%A4%A": "light",
	} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		if cookie != "" {
			request.Header.Set("Cookie", cookie)
		}
		answer := uitest.New(t, Handler()).Do(request)
		page := answer.Clean()
		if want := `<p class="theme">The theme is ` + want + `.</p>`; answer.Status != http.StatusOK || !strings.Contains(page, want) {
			t.Errorf("Cookie %q: %d, the page lacks %s:\n%s", cookie, answer.Status, want, page)
		}
	}
}

// TestSetTheme calls the procedure as the browser does and reads the cookie
// it sets. Outside development mode the framework names it __Host-theme and
// gives it Path=/, HttpOnly, Secure and SameSite=Lax.
func TestSetTheme(t *testing.T) {
	for _, c := range []struct {
		arg, cookie, answer string
	}{
		{"dark", "__Host-theme=dark; Path=/; Max-Age=31536000; HttpOnly; Secure; SameSite=Lax", "dark"},
		{"light", "__Host-theme=light; Path=/; Max-Age=31536000; HttpOnly; Secure; SameSite=Lax", "light"},
		// "" deletes the cookie: Max-Age=0.
		{"", "__Host-theme=; Path=/; Max-Age=0; HttpOnly; Secure; SameSite=Lax", "light"},
		// An unknown name changes nothing and sets no cookie.
		{"hotpink", "", "light"},
	} {
		answer := uitest.New(t, Handler()).Call(setTheme, c.arg)
		set := answer.Header.Values("Set-Cookie")
		if got := uitest.Value[string](answer); answer.Status != http.StatusOK || got != c.answer || (c.cookie == "") != (len(set) == 0) || (c.cookie != "" && (len(set) != 1 || set[0] != c.cookie)) {
			t.Errorf("%q: %d %q, Set-Cookie %q; want %s and %q", c.arg, answer.Status, got, set, c.answer, c.cookie)
		}
	}
}
