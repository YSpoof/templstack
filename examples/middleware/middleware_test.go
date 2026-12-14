package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// The directory /admin on the server: RequireUser guards its page, the
// procedure, the shard and the paths below it that name no page, and its
// redirect reaches each kind of request in the form that request needs.

// statsBody asks for the shard as the runtime does: instance 1, with the
// page's second signal, refreshes, at 2.
const statsBody = `{"instance":"1","args":[[1,"i","2"]],"signals":{}}`

// fromRuntime returns a POST to target as the runtime sends a call or a
// shard request. The procedure purge and the shard stats are declared in
// package admin, out of the test's reach, so they go through Client.Do.
func fromRuntime(target, body string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Templstack-Request", "1")
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	return request
}

// signedIn returns a client of a visitor who named themselves, as the
// browser sends it.
func signedIn(t *testing.T) *uitest.Client {
	t.Helper()
	c := uitest.New(t, Handler())
	c.SetCookie("user", "ada")
	return c
}

func TestSignedOut(t *testing.T) {
	c := uitest.New(t, Handler())
	// A document load gets the middleware's 303 as written.
	answer := c.Get("/admin")
	if answer.Status != http.StatusSeeOther || answer.Redirect() != "/" {
		t.Errorf("document load: %d %v", answer.Status, answer.Header)
	}
	// The runtime's requests get the redirect answer, which it follows.
	for what, answer := range map[string]*uitest.Answer{
		"page fetch": c.Navigate("/admin"),
		"procedure":  c.Do(fromRuntime("/_templstack/call/middleware.purge", `[]`)),
		"shard":      c.Do(fromRuntime("/_templstack/shard/middleware.stats", statsBody)),
	} {
		header := answer.Header
		if answer.Status != http.StatusNoContent || answer.Redirect() != "/" || header.Get("Location") != "" || header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d %v", what, answer.Status, header)
		}
		if what == "page fetch" && header.Get("X-Templstack-Page") == "" {
			t.Errorf("page fetch: no page header: %v", header)
		}
	}
	// A path below /admin that names no page is behind it too: it asks for
	// the visitor instead of telling which pages exist.
	if answer := c.Get("/admin/nothing"); answer.Status != http.StatusSeeOther {
		t.Errorf("unknown path: %d", answer.Status)
	}
	// The home page is outside it.
	if answer := c.Get("/"); answer.Status != http.StatusOK {
		t.Errorf("home: %d", answer.Status)
	}
}

func TestSignedIn(t *testing.T) {
	c := signedIn(t)
	answer := c.Get("/admin")
	page := answer.Clean()
	for _, want := range []string{`For <b class="who">ada</b>.`, `Stats for ada, refreshed 0 times.`} {
		if answer.Status != http.StatusOK || !strings.Contains(page, want) {
			t.Errorf("page: %d, lacks %s:\n%s", answer.Status, want, page)
		}
	}
	if answer := c.Do(fromRuntime("/_templstack/call/middleware.purge", `[]`)); answer.Status != http.StatusOK || uitest.Value[string](answer) != "purged by ada" {
		t.Errorf("procedure: %d %q", answer.Status, answer.Body)
	}
	answer = c.Do(fromRuntime("/_templstack/shard/middleware.stats", statsBody))
	if page := answer.Clean(); answer.Status != http.StatusOK || page != `<p class="stats">Stats for ada, refreshed 2 times.</p>` {
		t.Errorf("shard: %d %q", answer.Status, page)
	}
	if answer := c.Get("/admin/nothing"); answer.Status != http.StatusNotFound {
		t.Errorf("unknown path: %d", answer.Status)
	}
}

// TestRefusedBeforeTheMiddleware: the request checks of a procedure run
// before the middleware, so a forged call never reaches it.
func TestRefusedBeforeTheMiddleware(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/_templstack/call/middleware.purge", strings.NewReader(`[]`))
	request.Header.Set("Content-Type", "application/json")
	answer := signedIn(t).Do(request)
	if answer.Status != http.StatusForbidden {
		t.Errorf("without X-Templstack-Request: %d, want 403", answer.Status)
	}
}

// TestIdentify: the public procedure keeps the claim in a cookie and sends
// the browser to /admin; it forgets it with an empty name.
func TestIdentify(t *testing.T) {
	for _, c := range []struct{ name, cookie, to string }{
		{"ada", "__Host-user=ada; Path=/; Max-Age=86400; HttpOnly; Secure; SameSite=Lax", "/admin"},
		{"", "__Host-user=; Path=/; Max-Age=0; HttpOnly; Secure; SameSite=Lax", "/"},
	} {
		answer := uitest.New(t, Handler()).Call(identify, c.name)
		set := answer.Header.Values("Set-Cookie")
		if answer.Status != http.StatusNoContent || answer.Redirect() != c.to || len(set) != 1 || set[0] != c.cookie {
			t.Errorf("%q: %d %v, Set-Cookie %q", c.name, answer.Status, answer.Header, set)
		}
	}
	answer := uitest.New(t, Handler()).Call(identify, "mallory")
	if answer.Status != http.StatusOK || uitest.Value[bool](answer) || len(answer.Header.Values("Set-Cookie")) != 0 {
		t.Errorf("another name: %d %q %v", answer.Status, answer.Body, answer.Header)
	}
}
