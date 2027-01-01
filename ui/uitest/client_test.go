package uitest

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/other"
)

// Scenarios "Development mode" and "Redirect not followed" of "A client is
// one visitor of one handler", and "Guarded page as a document" and
// "Guarded page in place" of "Loading pages", in both modes.
func TestLoadingPages(t *testing.T) {
	inModes(t, func(t *testing.T) {
		c := New(t, fixture.App())
		if a := c.Get("/"); a.Status != http.StatusOK || !strings.Contains(a.Body, `<p class="name">`) {
			t.Errorf("GET /: %d\n%s", a.Status, a.Body)
		}
		if a := c.Get("/members"); a.Status != http.StatusSeeOther || a.Redirect() != "/signin" {
			t.Errorf("GET /members: %d %q", a.Status, a.Redirect())
		}
		if a := c.Navigate("/members"); a.Status != http.StatusNoContent || a.Redirect() != "/signin" {
			t.Errorf("Navigate /members: %d %q", a.Status, a.Redirect())
		}
	})
}

// Scenario "Another tree": the handler of one tree answers 404 to a name of
// another tree, which its own handler serves.
func TestAnotherTree(t *testing.T) {
	if a := New(t, fixture.App()).Call(other.Ping); a.Status != http.StatusNotFound {
		t.Errorf("a procedure of another tree: %d", a.Status)
	}
	if got := Value[string](New(t, other.Handler()).Call(other.Ping)); got != "pong" {
		t.Errorf("its own tree: %q", got)
	}
}

// Requirement "Failures of a helper": a value of the wrong kind or a path
// that is no path fails naming the helper, before any request; a handler's
// panic fails with its value and the stack; http.ErrAbortHandler passes.
func TestFailures(t *testing.T) {
	s := newSpy()
	mustFail(t, func(ft testing.TB) { New(ft, s).Call(fixture.Results) }, "uitest.Call", "is no procedure")
	mustFail(t, func(ft testing.TB) { New(ft, s).Stream(fixture.Greet) }, "uitest.Stream", "is no stream")
	mustFail(t, func(ft testing.TB) { New(ft, s).Get("members") }, "uitest.Get", `"members"`)
	mustFail(t, func(ft testing.TB) { New(ft, s).Navigate("//evil.example/") }, "uitest.Navigate")
	mustFail(t, func(ft testing.TB) { New(ft, s).Get("/").Refreshes(fixture.Greet) }, "uitest.Refreshes", "is no declared shard")
	mustFail(t, func(ft testing.TB) { New(ft, nil) }, "uitest.New")
	if n := s.count(); n != 1 {
		t.Errorf("%d requests, want 1 (the page Refreshes reads)", n)
	}
	mustFail(t, func(ft testing.TB) { New(ft, s).Get("/panic") }, "broken", "runtime/debug.Stack", "GET /panic")
	defer func() {
		if v := recover(); v != http.ErrAbortHandler {
			t.Errorf("recovered %v, want http.ErrAbortHandler", v)
		}
	}()
	New(t, s).Get("/abort")
	t.Error("the abort did not panic")
}

// Requirement "Subtests": a client of With reports to its t, and so do its
// answers; it shares the cookies of the client it comes from.
func TestSubtests(t *testing.T) {
	c := New(t, fixture.App())
	mustFail(t, func(ft testing.TB) { c.With(ft).Call(fixture.Greet) }, "uitest.Call", "takes 1 argument")
	answer := c.With(t).Call(fixture.Greet, "Ada")
	mustFail(t, func(ft testing.TB) { Value[int](c.With(ft).Call(fixture.Greet, "Ada")) }, "uitest.Value")
	if got := Value[string](answer); got != "Hello, Ada, from the server." {
		t.Errorf("Value = %q", got)
	}
	t.Run("parallel", func(t *testing.T) {
		t.Parallel()
		sub := c.With(t)
		sub.Header.Set("Accept-Language", "pt-BR")
		if c.Header.Get("Accept-Language") != "" {
			t.Error("the subtest's Header changed the parent's")
		}
		if a := sub.Get("/"); a.Status != http.StatusOK {
			t.Errorf("GET /: %d", a.Status)
		}
	})
	// Scenario "Shared visitor".
	if !Value[bool](c.Call(fixture.SignIn, "ana", "secret")) {
		t.Fatal("sign-in refused")
	}
	t.Run("shared visitor", func(t *testing.T) {
		if a := c.With(t).Get("/members"); a.Status != http.StatusOK || !strings.Contains(a.Clean(), `<p class="who">ana</p>`) {
			t.Errorf("GET /members: %d\n%s", a.Status, a.Body)
		}
	})
}

// Requirements "What each request carries" and "No build header".
func TestRequestHeaders(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	c.Header.Set("Accept-Language", "pt-BR")
	c.Header.Set("Sec-Fetch-Site", "cross-site") // the helper's own replaces it
	c.Get("/")
	r := s.last()
	if r.Header.Get("Accept-Language") != "pt-BR" || r.Header.Get("Sec-Fetch-Site") != "none" || r.Host != "localhost" || r.TLS == nil {
		t.Errorf("GET: %s %v", r.Host, r.Header)
	}
	c.Navigate("/")
	if r := s.last(); r.Header.Get("X-Templstack-Navigate") != "1" || r.Header.Get("Sec-Fetch-Site") != "same-origin" || r.Header.Get("Accept") != "text/html" {
		t.Errorf("Navigate: %v", r.Header)
	}
	if c.Get("/"); s.last().Header.Get("Accept") != "text/html" {
		t.Errorf("GET: %v", s.last().Header)
	}
	// Get sends the Accept the test set instead; Do adds none.
	own := c.With(t)
	own.Header.Set("Accept", "application/json")
	if own.Get("/"); !slices.Equal(s.last().Header.Values("Accept"), []string{"application/json"}) {
		t.Errorf("GET, the test's Accept: %v", s.last().Header)
	}
	if c.Do(httptest.NewRequest(http.MethodGet, "/", nil)); s.last().Header.Values("Accept") != nil {
		t.Errorf("Do: %v", s.last().Header)
	}
	a := c.Call(fixture.Greet, "Ada")
	r = s.last()
	if r.Method != http.MethodPost || r.Header.Get("Sec-Fetch-Site") != "same-origin" || r.Header.Get("Origin") != "https://localhost" ||
		r.Header.Get("X-Templstack-Request") != "1" || r.Header.Get("Accept-Language") != "pt-BR" {
		t.Errorf("Call: %s %v", r.Method, r.Header)
	}
	if r.Header.Values("X-Templstack-Page") != nil || a.Status != http.StatusOK {
		t.Errorf("Call: %d with %v", a.Status, r.Header)
	}
}

// A client's requests name no visitor's page, so none is refused as another
// visitor's; ViewNavigate alone sends the tag of the page it is given.
func TestNoVisitorTag(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	for name, send := range map[string]func(){
		"Call":     func() { c.Call(fixture.Greet, "Ada") },
		"Stream":   func() { c.Stream(fixture.Ticks, 1) },
		"Submit":   func() { c.Submit("/signup", fixture.SignUp, url.Values{"Name": {"linus"}}, InPlace()) },
		"Resource": func() { c.Resource(fixture.Posts, 1) },
		"Navigate": func() { c.Navigate("/") },
	} {
		send()
		if got := s.last().Header.Values("X-Templstack-Visitor"); got != nil {
			t.Errorf("%s: X-Templstack-Visitor %q", name, got)
		}
	}
}

// Requirement "Cookies between requests", in both modes: a session started
// by a call reaches the next page, its __Host- cookie outside development
// mode, and its deletion; a planted cookie; another visitor carries none.
func TestCookies(t *testing.T) {
	inModes(t, func(t *testing.T) {
		s := newSpy()
		c := New(t, s)
		if !Value[bool](c.Call(fixture.SignIn, "ana", "secret")) {
			t.Fatal("sign-in refused")
		}
		if a := c.Get("/members"); a.Status != http.StatusOK || !strings.Contains(a.Clean(), `<p class="who">ana</p>`) {
			t.Errorf("GET /members: %d\n%s", a.Status, a.Body)
		}
		wire := "__Host-session="
		if strings.HasSuffix(t.Name(), "development") {
			wire = "session="
		}
		if cookie := s.last().Header.Get("Cookie"); !strings.HasPrefix(cookie, wire) || c.Cookie("session") == "" {
			t.Errorf("the session's cookie: %q %q", cookie, c.Cookie("session"))
		}
		other := New(t, s)
		if a := other.Get("/members"); a.Status != http.StatusSeeOther || s.last().Header.Values("Cookie") != nil {
			t.Errorf("another visitor: %d %v", a.Status, s.last().Header)
		}
		if a := c.Call(fixture.SignOut); a.Redirect() != "/" || c.Cookie("session") != "" {
			t.Errorf("sign-out: %d %q, session %q", a.Status, a.Redirect(), c.Cookie("session"))
		}
		if a := c.Get("/members"); a.Status != http.StatusSeeOther {
			t.Errorf("after the sign-out: %d", a.Status)
		}
		c.SetCookie("theme", "dark")
		if a := c.Get("/theme"); !strings.Contains(a.Clean(), `<p class="theme">dark</p>`) || c.Cookie("theme") != "dark" {
			t.Errorf("theme: %s", a.Body)
		}
	})
	mustFail(t, func(ft testing.TB) { New(ft, newSpy()).SetCookie("__Host-theme", "x") }, "uitest.SetCookie")
	mustFail(t, func(ft testing.TB) { New(ft, newSpy()).Cookie("a b") }, "uitest.Cookie")
}

// Requirement "Cookies of a handler declared plain HTTP": a client's
// requests are HTTPS, so ui.PlainHTTP answers them with the cookies of the
// secure form, which Cookie, SetCookie and Flash read and write.
func TestPlainHTTPHandler(t *testing.T) {
	inModes(t, func(t *testing.T) {
		c := New(t, ui.PlainHTTP(fixture.App(), "localhost"))
		if !Value[bool](c.Call(fixture.SignIn, "ana", "secret")) || c.Cookie("session") == "" {
			t.Fatal("sign-in: no session")
		}
		if a := c.Get("/members"); a.Status != http.StatusOK {
			t.Errorf("GET /members: %d", a.Status)
		}
		c.SetCookie("theme", "dark")
		if a := c.Get("/theme"); !strings.Contains(a.Clean(), `<p class="theme">dark</p>`) || c.Cookie("theme") != "dark" {
			t.Errorf("theme: %s", a.Body)
		}
		a := c.Submit("/signup", fixture.SignUp, url.Values{"Name": {"linus"}, "Age": {"42"}})
		if kind, text := a.Flash(); kind != "success" || text != "Saved" {
			t.Errorf("flash: %q %q", kind, text)
		}
		if page := c.Get("/welcome"); !strings.Contains(page.Clean(), `<p class="flash flash-success">Saved</p>`) {
			t.Errorf("the destination's flash:\n%s", page.Body)
		}
	})
}

// Requirement "Any other request": Do sends the request as it is, the
// client's cookies unless it has its own.
func TestDo(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	c.SetCookie("theme", "dark")
	r := httptest.NewRequest(http.MethodPost, "/_templstack/call/fixture.greet", strings.NewReader(`["Ada"]`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if a := c.Do(r); a.Status != http.StatusForbidden {
		t.Errorf("a call without the runtime's header: %d", a.Status)
	}
	if got := s.last().Header.Get("Cookie"); !strings.Contains(got, "theme=dark") {
		t.Errorf("the jar's cookies: %q", got)
	}
	r = httptest.NewRequest(http.MethodGet, "http://example.com/theme", nil)
	r.Header.Set("Cookie", "planted=1")
	a := c.Do(r)
	if got := s.last(); got.Header.Values("Cookie")[0] != "planted=1" || len(got.Header.Values("Cookie")) != 1 || got.Host != "localhost" {
		t.Errorf("planted cookie: %s %v", got.Host, got.Header)
	}
	if a.Status != http.StatusOK || strings.Contains(a.Body, "dark") {
		t.Errorf("planted cookie: %d\n%s", a.Status, a.Body)
	}
}

// Requirement "Fake time" for the client: inside a synctest bubble a client
// gets pages and keeps cookies.
func TestClientInBubble(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New(t, fixture.App())
		c.SetCookie("theme", "dark")
		if a := c.Get("/theme"); a.Status != http.StatusOK || !strings.Contains(a.Clean(), `<p class="theme">dark</p>`) {
			t.Errorf("GET /theme: %d\n%s", a.Status, a.Body)
		}
		if !Value[bool](c.Call(fixture.SignIn, "ana", "secret")) || c.Get("/members").Status != http.StatusOK {
			t.Error("the session did not reach the page")
		}
	})
}

// Cookies go with the requests their path matches: one set with
// Path=/admin is sent below /admin only, one set without a path has the
// default path of the request that set it.
func TestCookiePaths(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/admin/set", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "a", Value: "1", Path: "/admin"})
		w.Header().Add("Set-Cookie", "b=2")
	})
	echo := func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(r.Header.Get("Cookie"))) }
	mux.HandleFunc("/admin/echo", echo)
	mux.HandleFunc("/echo", echo)
	c := New(t, mux)
	c.Get("/admin/set")
	if got := c.Get("/admin/echo").Body; got != "a=1; b=2" {
		t.Errorf("below /admin: %q", got)
	}
	if got := c.Get("/echo").Body; got != "" {
		t.Errorf("at the root: %q", got)
	}
}

// A path a browser would send percent-encoded fails the test, before any
// request.
func TestPathAsSent(t *testing.T) {
	s := newSpy()
	mustFail(t, func(ft testing.TB) { New(ft, s).Get("/a b") }, "uitest.Get", `"/a b"`)
	mustFail(t, func(ft testing.TB) { New(ft, s).Navigate("/é") }, "uitest.Navigate")
	mustFail(t, func(ft testing.TB) { New(ft, s).Submit("/sign up", fixture.SignUp, nil) }, "uitest.Submit")
	if s.count() != 0 {
		t.Errorf("%d requests sent", s.count())
	}
	if a := New(t, s).Get("/a%20b?q=x%20y"); a.Status != http.StatusNotFound {
		t.Errorf("an encoded path: %d", a.Status)
	}
}

// A navigation in place and a document load of the same page give the same
// Clean output.
func TestNavigationCleanEqualsDocument(t *testing.T) {
	inModes(t, func(t *testing.T) {
		c := New(t, fixture.App())
		doc, nav := c.Get("/"), c.Navigate("/")
		if doc.Status != http.StatusOK || nav.Status != http.StatusOK || doc.Clean() != nav.Clean() {
			t.Errorf("document %d\n%s\nnavigation %d\n%s", doc.Status, doc.Clean(), nav.Status, nav.Clean())
		}
	})
}
