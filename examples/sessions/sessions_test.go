package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// sessionCookie matches the session cookie a sign-in sets: outside
// development mode, with the __Host- prefix and Secure.
var sessionCookie = regexp.MustCompile(`^__Host-session=([A-Za-z0-9_-]{43}); Path=/; Max-Age=604800; HttpOnly; Secure; SameSite=Lax$`)

// TestGuard: a visitor who is not signed in is sent to the sign-in page with
// the page to return to; a document load gets 303 and the runtime's fetch the
// 204 answer it follows in place. No page is sent.
func TestGuard(t *testing.T) {
	const to = "/signin?next=%2F"
	c := uitest.New(t, Handler())
	answer := c.Get("/")
	if answer.Status != http.StatusSeeOther || answer.Redirect() != to || answer.Body != "" {
		t.Errorf("/: %d %v %q", answer.Status, answer.Header, answer.Body)
	}
	answer = c.Navigate("/")
	if answer.Status != http.StatusNoContent || answer.Redirect() != to || answer.Header.Get("X-Templstack-Page") == "" || answer.Body != "" {
		t.Errorf("/ from the runtime: %d %v %q", answer.Status, answer.Header, answer.Body)
	}
	if answer := c.Get("/signin?next=/"); answer.Status != http.StatusOK || !strings.Contains(answer.Body, "<h1>Sign in</h1>") {
		t.Errorf("/signin: %d", answer.Status)
	}
	// A long request URI that fits is carried; one too long to carry as
	// next: sign-in without it.
	if answer := c.Get("/?a=" + strings.Repeat("a", 1500)); answer.Status != http.StatusSeeOther || !strings.HasPrefix(answer.Redirect(), "/signin?next=%2F%3Fa%3Daaa") {
		t.Errorf("long request that fits: %d %.60v", answer.Status, answer.Header)
	}
	if answer := c.Get("/?a=" + strings.Repeat("a", 4100)); answer.Status != http.StatusSeeOther || answer.Redirect() != "/signin" {
		t.Errorf("long request: %d %.60v", answer.Status, answer.Header)
	}
}

// TestViewerResource: the resource the page reads shows the name of who is
// signed in, and redirects anyone else to the sign-in page.
func TestViewerResource(t *testing.T) {
	answer := uitest.New(t, Handler()).Resource(viewer)
	if answer.Redirect() != "/signin?next=%2F" {
		t.Errorf("anonymous: %d %v", answer.Status, answer.Header)
	}
	if name := uitest.Value[Viewer](signInAs(t, "ada").Resource(viewer)).Name; name != "ada" {
		t.Errorf("signed in: viewer %q, want ada", name)
	}
}

// TestReturnTo: the page to return to is the address of a GET or HEAD, the
// path alone of a form's post (its query names the form, _form).
func TestReturnTo(t *testing.T) {
	for _, c := range []struct{ method, target, want string }{
		{http.MethodGet, "/?a=1", "/?a=1"},
		{http.MethodHead, "/?a=1", "/?a=1"},
		{http.MethodPost, "/?_form=members.signOut&a=1", "/"},
		{http.MethodPost, "/caf%C3%A9?_form=x", "/caf%C3%A9"},
		// The browser reads the viewer through the framework's endpoint,
		// which names no page.
		{http.MethodPost, "/_templstack/resource/sessions.viewer", "/"},
	} {
		if got := returnTo(httptest.NewRequest(c.method, c.target, nil)); got != c.want {
			t.Errorf("%s %s: %q, want %q", c.method, c.target, got, c.want)
		}
	}
}

// TestSignIn: a wrong password answers false and sets nothing; the right one
// sets the session cookie and redirects to the page asked for. With the
// cookie the page shows the visitor, and no cache keeps it.
func TestSignIn(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Call(signInProc, "ada", "wrong", "/")
	if answer.Status != http.StatusOK || uitest.Value[bool](answer) || len(answer.Header.Values("Set-Cookie")) != 0 {
		t.Errorf("wrong password: %d %q %v", answer.Status, answer.Body, answer.Header)
	}
	answer = c.Call(signInProc, "ada", "secret", "/")
	if answer.Status != http.StatusNoContent || answer.Redirect() != "/" || answer.Header.Get("Cache-Control") != "no-store" || answer.Body != "" {
		t.Errorf("sign in: %d %v %q", answer.Status, answer.Header, answer.Body)
	}
	visitor := signInAs(t, "ada")
	answer = visitor.Get("/")
	if page := answer.Clean(); answer.Status != http.StatusOK || !strings.Contains(page, `Signed in as <b class="who">ada</b>.`) {
		t.Errorf("the page after the sign-in: %d\n%s", answer.Status, page)
	}
	// A page that read the session is kept by no cache, the back-forward
	// cache included.
	if got := answer.Header.Get("Cache-Control"); got != "private, no-store" {
		t.Errorf("Cache-Control %q", got)
	}
	// Another visitor, without the cookie, is not signed in.
	if answer := uitest.New(t, Handler()).Get("/"); answer.Status != http.StatusSeeOther {
		t.Errorf("without the cookie: %d", answer.Status)
	}
}

// TestSignInReplacesTheSession: a session cookie the visitor had before the
// sign-in, as one an attacker planted, is replaced and signs no one in.
func TestSignInReplacesTheSession(t *testing.T) {
	visitor := signInAs(t, "ada")
	planted := visitor.Cookie("session")
	answer := visitor.Call(signInProc, "ada", "secret", "/")
	set := answer.Header.Values("Set-Cookie")
	if len(set) != 1 || strings.Contains(set[0], "="+planted+";") {
		t.Fatalf("Set-Cookie %q, want a new token", set)
	}
	before := uitest.New(t, Handler())
	before.SetCookie("session", planted)
	if answer := before.Get("/"); answer.Status != http.StatusSeeOther {
		t.Errorf("the session before the sign-in still signs in: %d", answer.Status)
	}
	if answer := visitor.Get("/"); answer.Status != http.StatusOK {
		t.Errorf("the new session: %d", answer.Status)
	}
}

// TestSignInNextIsChecked: a next value that is not a path of this site goes
// to "/", never to the visitor's choice and never to a 500.
func TestSignInNextIsChecked(t *testing.T) {
	for _, next := range []string{"//evil.example", "https://evil.example/", `/\evil.example`, "javascript:alert(1)", ""} {
		answer := uitest.New(t, Handler()).Call(signInProc, "ada", "secret", next)
		if answer.Status != http.StatusNoContent || answer.Redirect() != "/" {
			t.Errorf("next %q: %d %v", next, answer.Status, answer.Header)
		}
	}
}

// TestSignOut: the procedure deletes the cookie, forgets the session and
// sends the browser to the sign-in page; the cookie, sent again, signs no
// one in. Signing out is a call, not a page: GET /signout names no page.
func TestSignOut(t *testing.T) {
	visitor := signInAs(t, "ada")
	session := visitor.Cookie("session")
	answer := visitor.Call(signOutProc)
	set := answer.Header.Values("Set-Cookie")
	if answer.Status != http.StatusNoContent || answer.Redirect() != "/signin" ||
		len(set) != 1 || set[0] != "__Host-session=; Path=/; Max-Age=0; HttpOnly; Secure; SameSite=Lax" {
		t.Errorf("sign out: %d %v, Set-Cookie %q", answer.Status, answer.Header, set)
	}
	old := uitest.New(t, Handler())
	old.SetCookie("session", session)
	if answer := old.Get("/"); answer.Status != http.StatusSeeOther {
		t.Errorf("the old cookie after the sign-out: %d", answer.Status)
	}
	if answer := visitor.Get("/signout"); answer.Status != http.StatusNotFound {
		t.Errorf("GET /signout: %d, want 404", answer.Status)
	}
}

// signInAs signs name in through the procedure and returns the client of the
// visitor, which keeps the session.
func signInAs(t *testing.T, name string) *uitest.Client {
	t.Helper()
	c := uitest.New(t, Handler())
	answer := c.Call(signInProc, name, "secret", "/")
	set := answer.Header.Values("Set-Cookie")
	if answer.Status != http.StatusNoContent || len(set) != 1 || !sessionCookie.MatchString(set[0]) {
		t.Fatalf("sign in: %d, Set-Cookie %q", answer.Status, set)
	}
	return c
}
