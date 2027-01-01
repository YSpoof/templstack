package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/examples/own_session/members"
	"github.com/yspoof/templstack/ui/uitest"
)

// The session's plain handlers, what they tell the browser of a change, and
// what the guard says of a missing session.

const (
	goneHeader = "X-Templstack-Session" // ui.SessionGone, and the framework's "changed"
	liveHeader = "X-Templstack-Live"    // ui.SessionChanged, to the runtime
	news       = "__Host-templstack-news"
	cookie     = "__Host-sid" // the application's own, over TLS
)

// visitorTag matches the visitor's tag on the runtime's script element.
var visitorTag = regexp.MustCompile(` data-templstack-visitor="([^"]*)"`)

// messages matches the inbox's text.
var messages = regexp.MustCompile(`(ann|bob): [0-9]+ messages`)

// post posts values to path as a form of the application's own pages does,
// with header added.
func post(c *uitest.Client, path string, values url.Values, header http.Header) *uitest.Answer {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(values.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	for name, value := range header {
		r.Header[name] = value
	}
	return c.Do(r)
}

// setCookies returns the cookies answer sets, by name.
func setCookies(answer *uitest.Answer) map[string]*http.Cookie {
	set := map[string]*http.Cookie{}
	for _, line := range answer.Header.Values("Set-Cookie") {
		if c, err := http.ParseSetCookie(line); err == nil {
			set[c.Name] = c
		}
	}
	return set
}

// signedIn returns a client of App signed in as account.
func signedIn(t *testing.T, account string) *uitest.Client {
	t.Helper()
	c := uitest.New(t, App())
	if answer := post(c, "/login", url.Values{"account": {account}}, nil); answer.Status != http.StatusSeeOther {
		t.Fatalf("sign in as %s: %d %s", account, answer.Status, answer.Body)
	}
	return c
}

// TestSignIn: the plain handler sets the application's cookie and leaves the
// mark of the change, readable by the page's script, and goes to next, but
// only to a path of this site.
func TestSignIn(t *testing.T) {
	for next, want := range map[string]string{"/?from=mail": "/?from=mail", "": "/", "//evil.example": "/", "https://evil.example/": "/"} {
		c := uitest.New(t, App())
		answer := post(c, "/login", url.Values{"account": {"ann"}, "next": {next}}, nil)
		if answer.Status != http.StatusSeeOther || answer.Redirect() != want {
			t.Errorf("next %q: %d to %q, want %q", next, answer.Status, answer.Redirect(), want)
		}
		set := setCookies(answer)
		if sid := set[cookie]; sid == nil || !sid.HttpOnly || !sid.Secure {
			t.Errorf("the session's cookie: %v", sid)
		}
		if mark := set[news]; mark == nil || mark.Value != "1" || mark.HttpOnly || mark.MaxAge != 600 {
			t.Errorf("the mark of the change: %v", mark)
		}
		if page := c.Get("/"); page.Status != http.StatusOK || !strings.Contains(page.Clean(), "ann: ") {
			t.Errorf("the inbox: %d\n%s", page.Status, page.Clean())
		} else if got := page.Header.Get("Cache-Control"); got != "private, no-store" {
			t.Errorf("the inbox's Cache-Control: %q", got)
		}
	}
	if answer := post(uitest.New(t, App()), "/login", url.Values{"account": {"eve"}}, nil); answer.Status != http.StatusUnprocessableEntity || len(setCookies(answer)) != 0 {
		t.Errorf("an unknown account: %d %v", answer.Status, answer.Header)
	}
}

// TestSignOut: the plain handler deletes the cookie, forgets the session and
// leaves the mark, wherever it lands.
func TestSignOut(t *testing.T) {
	for then, want := range map[string]string{"": "/signedout", "login": "/login", "/elsewhere": "/signedout"} {
		c := uitest.New(t, App())
		sid := setCookies(post(c, "/login", url.Values{"account": {"ann"}}, nil))[cookie]
		old := uitest.New(t, App())
		old.Header = http.Header{"Cookie": {cookie + "=" + sid.Value}}
		if page := old.Get("/"); page.Status != http.StatusOK {
			t.Fatalf("the token before the sign-out: %d", page.Status)
		}
		answer := post(c, "/logout", url.Values{"then": {then}}, nil)
		if answer.Status != http.StatusSeeOther || answer.Redirect() != want {
			t.Errorf("then %q: %d to %q, want %q", then, answer.Status, answer.Redirect(), want)
		}
		if set := setCookies(answer); set[cookie] == nil || set[cookie].MaxAge >= 0 || set[news] == nil {
			t.Errorf("then %q: cookies %v", then, set)
		}
		if again := old.Get("/"); again.Status != http.StatusSeeOther {
			t.Errorf("the old token still opens the inbox: %d", again.Status)
		}
	}
}

// TestChangeToldToTheRuntime: to a request of the runtime the change goes
// in the header it reads, without a mark.
func TestChangeToldToTheRuntime(t *testing.T) {
	answer := post(signedIn(t, "ann"), "/logout", nil, http.Header{"X-Templstack-Request": {"1"}})
	if answer.Header.Get(liveHeader) != "reconnect" || setCookies(answer)[news] != nil {
		t.Errorf("%v", answer.Header)
	}
}

// TestCrossSitePostsRefused: another site's page can neither sign a visitor
// in nor out.
func TestCrossSitePostsRefused(t *testing.T) {
	c := signedIn(t, "ann")
	for _, path := range []string{"/login", "/logout"} {
		answer := post(c, path, url.Values{"account": {"bob"}}, http.Header{"Sec-Fetch-Site": {"cross-site"}})
		if answer.Status != http.StatusForbidden || len(setCookies(answer)) != 0 {
			t.Errorf("%s: %d %v", path, answer.Status, answer.Header)
		}
	}
}

// TestGuardSaysGone: without a session the guard says gone, and asks for a
// refresh only when the browser still sent one, on a page, on a navigation
// in place and on the live shard's request; with a session it says nothing.
// The page's answers lead to the login with its address, the shard's is a
// 401: a redirect there would take an open tab along, and without an address.
func TestGuardSaysGone(t *testing.T) {
	c := signedIn(t, "ann")
	page := c.Get("/?from=mail")
	if got := page.Header.Get(goneHeader); page.Status != http.StatusOK || got != "" {
		t.Fatalf("signed in: %d, %s: %q", page.Status, goneHeader, got)
	}
	inbox := page.Shard(members.Inbox, 1)
	members.Forget()
	for _, visitor := range []struct {
		name string
		c    *uitest.Client
		want string
	}{
		{"the browser sent none", uitest.New(t, App()), "gone"},
		{"an unknown session, as after a restart", c, "gone refresh"},
	} {
		c := visitor.c
		for what, got := range map[string]struct {
			answer *uitest.Answer
			to     string
		}{
			"document":   {c.Get("/?from=mail"), "/login?next=%2F%3Ffrom%3Dmail"},
			"navigation": {c.Navigate("/?from=mail"), "/login?next=%2F%3Ffrom%3Dmail"},
			"shard":      {c.Refresh(inbox), ""},
		} {
			if part := got.to == ""; part != (got.answer.Status == http.StatusUnauthorized) {
				t.Errorf("%s, %s: status %d", visitor.name, what, got.answer.Status)
			}
			if said := got.answer.Header.Get(goneHeader); said != visitor.want || got.answer.Redirect() != got.to {
				t.Errorf("%s, %s: %d %q to %q, want %q to %q", visitor.name, what, got.answer.Status, said, got.answer.Redirect(), visitor.want, got.to)
			}
		}
	}
}

// TestSignedOutIsNotLost: a request that still carries the cookie of a
// session ended here, by a sign-out or a sign-in as another account, as one
// already under way does, is told gone without a refresh: only a session this
// program lost asks for one.
func TestSignedOutIsNotLost(t *testing.T) {
	carrying := func(sid string) *uitest.Client {
		c := uitest.New(t, App())
		c.Header = http.Header{"Cookie": {cookie + "=" + sid}}
		return c
	}
	for path, values := range map[string]url.Values{"/logout": nil, "/login": {"account": {"bob"}}} {
		c := uitest.New(t, App())
		sid := setCookies(post(c, "/login", url.Values{"account": {"ann"}}, nil))[cookie].Value
		if page := carrying(sid).Get("/"); page.Status != http.StatusOK {
			t.Fatalf("before %s: %d", path, page.Status)
		}
		post(c, path, values, nil)
		if answer := carrying(sid).Get("/"); answer.Status != http.StatusSeeOther || answer.Header.Get(goneHeader) != "gone" {
			t.Errorf("ended by %s: %d %q, want gone", path, answer.Status, answer.Header.Get(goneHeader))
		}
	}
	if answer := carrying("never-ended-here").Get("/"); answer.Header.Get(goneHeader) != "gone refresh" {
		t.Errorf("a session never ended here: %q, want gone refresh", answer.Header.Get(goneHeader))
	}
}

// TestVisitorTag: a page names its session's visitor, by a digest, so that
// nothing of one stays for the next (ui.SnapshotVisitor); each sign-in is
// another. A public page names the same one, or a navigation between the two
// would be one between visitors; without a session it names no one.
func TestVisitorTag(t *testing.T) {
	tag := func(c *uitest.Client, path string) string {
		found := visitorTag.FindStringSubmatch(c.Get(path).Body)
		if found == nil {
			return ""
		}
		return found[1]
	}
	c := signedIn(t, "ann")
	first := tag(c, "/")
	if first == "" || tag(c, "/") != first {
		t.Errorf("one session: %q then %q", first, tag(c, "/"))
	}
	if second := tag(signedIn(t, "ann"), "/"); second == "" || second == first {
		t.Errorf("another session of the account: %q, the first %q", second, first)
	}
	if got := tag(c, "/login"); got != first {
		t.Errorf("the login names %q, the inbox %q", got, first)
	}
	members.Forget()
	for name, c := range map[string]*uitest.Client{"no session": uitest.New(t, App()), "an unknown session": c} {
		if got := tag(c, "/login"); got != "" {
			t.Errorf("%s: the login names %q", name, got)
		}
	}
}

// TestPageOfAnotherVisitor: ann's page, still open after bob signed in from
// another tab of the browser, no longer acts: its message is refused before
// the function runs, so bob gets none. Its inbox is bob's, and says that the
// page is of another visitor. ann's own page and bob's act, and a client that
// names no page, as one of uitest, is not checked. The page holds the text and
// the button that the layout's styles show for it.
func TestPageOfAnotherVisitor(t *testing.T) {
	members.Forget()
	c := signedIn(t, "ann")
	anns := c.Get("/")
	// send calls the page's procedure as the runtime does, naming the visitor
	// of page.
	send := func(page *uitest.Answer) *uitest.Answer {
		found := visitorTag.FindStringSubmatch(page.Body)
		if found == nil {
			t.Fatalf("the page names no visitor:\n%s", page.Body)
		}
		r := httptest.NewRequest(http.MethodPost, "/_templstack/call/ownSession.send", strings.NewReader("[]"))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("X-Templstack-Visitor", found[1])
		return c.Do(r)
	}
	inbox := func() string { return messages.FindString(c.Get("/").Clean()) }

	before := inbox()
	if answer := send(anns); answer.Status != http.StatusOK || inbox() == before {
		t.Fatalf("ann's own page: %d %q, the inbox %q after %q", answer.Status, answer.Body, inbox(), before)
	}
	if answer := post(c, "/login", url.Values{"account": {"bob"}}, nil); answer.Status != http.StatusSeeOther {
		t.Fatalf("sign in as bob: %d", answer.Status)
	}
	before = inbox()
	if !strings.HasPrefix(before, "bob: ") {
		t.Fatalf("bob's inbox: %q", before)
	}
	answer := send(anns)
	if answer.Status != http.StatusPreconditionFailed || answer.Header.Get(goneHeader) != "changed" {
		t.Errorf("ann's page as bob: %d, %s: %q", answer.Status, goneHeader, answer.Header.Get(goneHeader))
	}
	if got := inbox(); got != before {
		t.Errorf("the refused message arrived: %q after %q", got, before)
	}
	if answer := send(c.Get("/")); answer.Status != http.StatusOK || answer.Header.Get(goneHeader) != "" || inbox() == before {
		t.Errorf("bob's own page: %d %q, the inbox %q", answer.Status, answer.Header.Get(goneHeader), inbox())
	}
	for _, want := range []string{`<p class="changed">`, `<button class="refresh"`, `html[data-templstack-session="changed"] .changed { display: block; }`} {
		if !strings.Contains(anns.Body, want) {
			t.Errorf("the page has no %s", want)
		}
	}
}

// TestCookieForms: on plain HTTP, as this program is run, the cookie is sid
// without Secure; over TLS a sid, which another host of the site may plant,
// signs no one in.
func TestCookieForms(t *testing.T) {
	plain := uitest.NewPlain(t, App(), "127.0.0.1:8080")
	sid := setCookies(post(plain, "/login", url.Values{"account": {"ann"}}, nil))["sid"]
	if sid == nil || sid.Secure || !sid.HttpOnly {
		t.Fatalf("on plain HTTP: %v", sid)
	}
	if page := plain.Get("/"); page.Status != http.StatusOK {
		t.Errorf("on plain HTTP: %d", page.Status)
	}
	planted := uitest.New(t, App())
	planted.Header = http.Header{"Cookie": {"sid=" + sid.Value}}
	if page := planted.Get("/"); page.Status != http.StatusSeeOther || page.Header.Get(goneHeader) != "gone" {
		t.Errorf("sid over TLS: %d %q", page.Status, page.Header.Get(goneHeader))
	}
}

// TestPublicPages: the login keeps next for its form; the signed-out page
// loads the script of the news and no runtime.
func TestPublicPages(t *testing.T) {
	c := uitest.New(t, App())
	if page := c.Get("/login?next=%2F%3Ffrom%3Dmail"); page.Status != http.StatusOK || !strings.Contains(page.Clean(), `value="/?from=mail"`) {
		t.Errorf("/login: %d\n%s", page.Status, page.Clean())
	}
	page := c.Get("/signedout")
	if page.Status != http.StatusOK || strings.Count(page.Body, "<script") != 1 || !strings.Contains(page.Body, "/sessionNewsScript.js") {
		t.Errorf("/signedout: %d\n%s", page.Status, page.Body)
	}
}
