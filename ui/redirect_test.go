package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// serve sends a request with method to h with Accept: text/html, as a
// browser sends it; navigate adds the header of the runtime's navigation
// in place.
func serve(h http.Handler, method string, navigate bool) *httptest.ResponseRecorder {
	r := htmlRequest(method, "/private")
	if navigate {
		r.Header.Set(navigateHeader, "1")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

// pageOf is a page handler that renders c.
func pageOf(c templ.Component) http.Handler {
	return Page(func(*http.Request) templ.Component { return c })
}

// then renders each component in turn, ignoring their errors, as a parent
// that swallows the error of a child does.
func then(cs ...templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for _, c := range cs {
			_ = c.Render(ctx, w)
		}
		return nil
	})
}

// wrapIn renders open, c and close, and returns c's error, as templ's
// generated code does.
func wrapIn(open string, c templ.Component, close string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, _ = io.WriteString(w, open)
		if err := c.Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, close)
		return err
	})
}

// wantRedirect checks a document redirect to to with status.
func wantRedirect(t *testing.T, what string, rec *httptest.ResponseRecorder, status int, to string) {
	t.Helper()
	if rec.Code != status || rec.Header().Get("Location") != to || rec.Body.Len() != 0 {
		t.Errorf("%s: %d Location %q body %q; want %d to %q", what, rec.Code, rec.Header().Get("Location"), rec.Body, status, to)
	}
	// An error answer varies by Accept too (answersPage), also when its
	// page redirects: that name comes first, and only there.
	vary := rec.Header().Values("Vary")
	if len(vary) == 2 && vary[0] == "Accept" && strings.Contains(what, "error page") {
		vary = vary[1:]
	}
	if !slices.Equal(vary, []string{navigateHeader}) || rec.Header().Get(pageHeader) != "" || rec.Header().Get(redirectHeader) != "" {
		t.Errorf("%s: headers %v", what, rec.Header())
	}
}

func TestRedirectAnswers(t *testing.T) {
	nested := wrapIn("<div>", wrapIn("<section>", wrapIn("<p>", Redirect("/login"), "</p>"), "</section>"), "</div>")
	layout := Wrap(then(text("<header>"), Redirect("/login"), templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return templ.GetChildren(ctx).Render(ctx, w)
	})), text("<p>page</p>"))
	for _, test := range []struct {
		what   string
		h      http.Handler
		status int
		to     string
	}{
		{"nested component", pageOf(nested), 303, "/login"},
		{"layout", pageOf(layout), 303, "/login"},
		{"Go page function", Page(func(*http.Request) templ.Component { return Redirect("/login") }), 303, "/login"},
		{"swallowed error", pageOf(then(text("<p>a</p>"), Redirect("/login"), text("<p>b</p>"))), 303, "/login"},
		{"moved", pageOf(Moved("/new")), 308, "/new"},
		{"query and fragment", pageOf(Redirect("/search?q=a%20b#top")), 303, "/search?q=a%20b#top"},
		{"not found, then redirect", pageOf(then(NotFound(text("gone")), Redirect("/"))), 303, "/"},
		{"last one wins", pageOf(then(Redirect("/a"), Redirect("/b"))), 303, "/b"},
		// A path of this origin: a dot segment does not make it another host.
		{"dot segment", pageOf(Redirect("/.//evil.example")), 303, "/.//evil.example"},
		{"error page", route(func(*http.Request) templ.Component { return noPage }, pages(Redirect("/"))), 303, "/"},
		{"layout around the error page", route(failing("error"), pages(Wrap(then(Redirect("/login")), text("oops")))), 303, "/login"},
	} {
		wantRedirect(t, test.what, serve(test.h, http.MethodGet, false), test.status, test.to)
	}
}

func TestRedirectNotLogged(t *testing.T) {
	var logged strings.Builder
	withLog(t, &logged)
	serve(pageOf(Redirect("/login")), http.MethodGet, false)
	if logged.Len() != 0 {
		t.Errorf("log %q", logged.String())
	}
}

func TestRedirectByRequestKind(t *testing.T) {
	h := pageOf(Redirect("/login?next=/private"))
	rec := serve(h, http.MethodGet, true)
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 || rec.Header().Get("Location") != "" {
		t.Errorf("navigation: %d %q %v", rec.Code, rec.Body, rec.Header())
	}
	if rec.Header().Get(redirectHeader) != "/login?next=/private" || rec.Header().Get(pageHeader) != currentBuild() || rec.Header().Get("Vary") != navigateHeader {
		t.Errorf("navigation headers %v", rec.Header())
	}
	wantRedirect(t, "HEAD", serve(h, http.MethodHead, false), 303, "/login?next=/private")
	if rec := serve(h, http.MethodHead, true); rec.Code != http.StatusNoContent || rec.Body.Len() != 0 || rec.Header().Get(redirectHeader) != "/login?next=/private" || rec.Header().Get(pageHeader) != currentBuild() || rec.Header().Get("Location") != "" {
		t.Errorf("HEAD, navigation: %d %v", rec.Code, rec.Header())
	}
	for _, navigate := range []bool{false, true} {
		wantRedirect(t, "POST", serve(h, http.MethodPost, navigate), 303, "/login?next=/private")
	}
	if rec := serve(pageOf(Moved("/new")), http.MethodGet, true); rec.Code != http.StatusNoContent || rec.Header().Get(redirectHeader) != "/new" {
		t.Errorf("moved, navigation: %d %v", rec.Code, rec.Header())
	}
}

func TestRedirectIsNotAPanic(t *testing.T) {
	var logged strings.Builder
	withLog(t, &logged)
	for what, c := range map[string]templ.Component{
		"panic":                 failingComponent("panic"),
		"error":                 failingComponent("error"),
		"panic after redirect":  then(Redirect("/login"), failingComponent("panic")),
		"redirect inside panic": then(Redirect("/login"), templ.ComponentFunc(func(context.Context, io.Writer) error { panic("x") })),
	} {
		rec := serve(pageOf(c), http.MethodGet, false)
		if rec.Code != http.StatusInternalServerError || rec.Header().Get("Location") != "" || strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("%s: %d %v %q", what, rec.Code, rec.Header(), rec.Body)
		}
	}
}

func TestRedirectRefused(t *testing.T) {
	for _, to := range []string{"//evil.example/x", `/\evil.example`, "login", "javascript:alert(1)", "/a b", "/café", "https://other.example/", "/a\r\nSet-Cookie: x", "/a\rb"} {
		for _, navigate := range []bool{false, true} {
			var logged strings.Builder
			withLog(t, &logged)
			rec := serve(pageOf(wrapIn("<p>secret</p>", Redirect(to), "")), http.MethodGet, navigate)
			if rec.Code != http.StatusInternalServerError || rec.Header().Get("Location") != "" || rec.Header().Get(redirectHeader) != "" || rec.Header().Get(pageHeader) != "" {
				t.Errorf("%q: %d %v", to, rec.Code, rec.Header())
			}
			if strings.Contains(rec.Body.String(), "secret") || strings.Contains(rec.Body.String(), "evil") {
				t.Errorf("%q: body %q", to, rec.Body)
			}
			if !strings.Contains(logged.String(), "redirect destination refused") || !strings.Contains(logged.String(), "destination=") {
				t.Errorf("%q: log %q", to, logged.String())
			}
		}
	}
}

// An empty destination is a redirect asked for, refused as any other: also
// when a parent swallowed the error, and against a later Fail.
func TestRedirectEmpty(t *testing.T) {
	for what, c := range map[string]templ.Component{
		"redirect":        Redirect(""),
		"moved":           Moved(""),
		"swallowed error": then(text("<p>secret</p>"), Redirect(""), text("<p>b</p>")),
		"later failure":   then(Redirect(""), Fail(http.StatusNotFound)),
		"last one wins":   then(Redirect("/a"), Redirect("")),
	} {
		for _, navigate := range []bool{false, true} {
			var logged strings.Builder
			withLog(t, &logged)
			rec := serve(pageOf(c), http.MethodGet, navigate)
			if rec.Code != http.StatusInternalServerError || rec.Header().Get("Location") != "" || rec.Header().Get(redirectHeader) != "" || strings.Contains(rec.Body.String(), "secret") {
				t.Errorf("%s: %d %v %q", what, rec.Code, rec.Header(), rec.Body)
			}
			if !strings.Contains(logged.String(), "redirect destination refused") || !strings.Contains(logged.String(), `destination=""`) {
				t.Errorf("%s: log %q", what, logged.String())
			}
		}
	}
}

// A guard that sends the visitor to sign in with the request URI as next
// turns a long request into a destination over the limit: 414, never a
// header that browsers or proxies refuse.
func TestRedirectTooLong(t *testing.T) {
	guard := Page(func(r *http.Request) templ.Component { return Redirect("/signin?next=" + r.URL.RequestURI()) })
	if rec := serve(guard, http.MethodGet, false); rec.Code != http.StatusSeeOther {
		t.Fatalf("short: %d", rec.Code)
	}
	withLog(t, io.Discard)
	long := httptest.NewRequest(http.MethodGet, "/private?q="+strings.Repeat("a", render.MaxDestination), nil)
	for _, navigate := range []bool{false, true} {
		if navigate {
			long.Header.Set(navigateHeader, "1")
		}
		rec := httptest.NewRecorder()
		guard.ServeHTTP(rec, long)
		if rec.Code != http.StatusRequestURITooLong || rec.Header().Get("Location") != "" || rec.Header().Get(redirectHeader) != "" {
			t.Errorf("long, navigate %v: %d, Location %d bytes, %s %d bytes", navigate, rec.Code, len(rec.Header().Get("Location")), redirectHeader, len(rec.Header().Get(redirectHeader)))
		}
	}
	if LocalPath("/" + strings.Repeat("a", render.MaxDestination)) {
		t.Error("LocalPath accepts a path over the limit")
	}
}

// admit admits origin for the test.
func admit(t *testing.T, origin string) {
	t.Helper()
	if err := AllowRedirect(origin); err != nil {
		t.Fatal(err)
	}
	o, _ := render.Origin(origin)
	t.Cleanup(func() { allowed.Delete(o) })
}

func TestAllowRedirect(t *testing.T) {
	admit(t, "https://pay.example")
	admit(t, "http://localhost:3000")
	wantRedirect(t, "admitted", serve(pageOf(Redirect("https://pay.example/checkout?id=1")), http.MethodGet, false), 303, "https://pay.example/checkout?id=1")
	wantRedirect(t, "case", serve(pageOf(Redirect("https://PAY.example/")), http.MethodGet, false), 303, "https://PAY.example/")
	wantRedirect(t, "http", serve(pageOf(Redirect("http://localhost:3000/x")), http.MethodGet, false), 303, "http://localhost:3000/x")
	rec := serve(pageOf(Redirect("https://pay.example/x")), http.MethodGet, true)
	if rec.Code != http.StatusNoContent || rec.Header().Get(redirectHeader) != "https://pay.example/x" {
		t.Errorf("admitted, navigation: %d %v", rec.Code, rec.Header())
	}
	withLog(t, io.Discard)
	for _, to := range []string{"https://other.example/", "https://pay.example:443/", "http://localhost:3001/", "https://pay.example.evil/", "https://pay.example.evil.example/", "https://pay.example:99999/"} {
		if rec := serve(pageOf(Redirect(to)), http.MethodGet, false); rec.Code != http.StatusInternalServerError {
			t.Errorf("%q: %d", to, rec.Code)
		}
	}
	for _, origin := range []string{"https://pay.example/checkout", "https://pay.example/", "https://pay.example?q", "https://pay.example#f", "https://u@pay.example", "ftp://pay.example", "pay.example", "https://pay.example:99999", "https://pay.example:65536", ""} {
		if err := AllowRedirect(origin); err == nil {
			t.Errorf("AllowRedirect(%q) admitted it", origin)
		}
	}
	if rec := serve(pageOf(Redirect("https://pay.example/checkout")), http.MethodGet, false); rec.Code != 303 {
		t.Errorf("a refused AllowRedirect changed the admitted origins: %d", rec.Code)
	}
}

func TestTrustOriginDoesNotAdmitRedirects(t *testing.T) {
	if err := TrustOrigin("https://trusted-only.example"); err != nil {
		t.Fatal(err)
	}
	withLog(t, io.Discard)
	if rec := serve(pageOf(Redirect("https://trusted-only.example/x")), http.MethodGet, false); rec.Code != http.StatusInternalServerError {
		t.Errorf("%d", rec.Code)
	}
}

func TestNavigationPanicsOnTheServer(t *testing.T) {
	mustPanic(t, "Go", func() { Go("/x") }, "ui.Go", "browser")
	mustPanic(t, "Replace", func() { Replace("/x") }, "ui.Replace")
	mustPanic(t, "Back", Back, "ui.Back")
	mustPanic(t, "BackOr", func() { BackOr("/a") }, "ui.BackOr")
}

// The redirect components need a render context, as every component that
// writes to it does.
func TestRedirectOutsideARender(t *testing.T) {
	mustPanic(t, "Redirect", func() { _ = Redirect("/").Render(context.Background(), io.Discard) }, "ui.Redirect")
	mustPanic(t, "Moved", func() { _ = Moved("/").Render(context.Background(), io.Discard) }, "ui.Moved")
}

// The server's verdict over browser/testdata/redirects.json, with the
// table's origins admitted: every path, and an absolute URL of an admitted
// origin. The form alone is checked in internal/render.
func TestSharedRedirectVerdicts(t *testing.T) {
	var table struct {
		MaxBytes     int      `json:"maxBytes"`
		Admitted     []string `json:"admitted"`
		Destinations []struct {
			Value string `json:"value"`
			Form  string `json:"form"`
		} `json:"destinations"`
	}
	readShared(t, "redirects.json", &table)
	for _, origin := range table.Admitted {
		admit(t, origin)
	}
	accepted := 0
	for _, c := range table.Destinations {
		_, origin := render.RedirectForm(c.Value)
		admitted := false
		for _, o := range table.Admitted {
			admitted = admitted || strings.EqualFold(o, origin)
		}
		want := c.Form == "path" || (c.Form == "absolute" && admitted)
		if got := redirectAllowed(c.Value); got != want {
			t.Errorf("%q: the server says %v, want %v", c.Value, got, want)
		}
		// LocalPath does not depend on the admitted origins.
		if got := LocalPath(c.Value); got != (c.Form == "path") {
			t.Errorf("%q: LocalPath says %v, the table's form is %s", c.Value, got, c.Form)
		}
		if want {
			accepted++
		}
	}
	if accepted < 10 || accepted == len(table.Destinations) {
		t.Errorf("%d of %d accepted", accepted, len(table.Destinations))
	}
}

func TestLocalPath(t *testing.T) {
	admit(t, "https://pay.example")
	for to, want := range map[string]bool{
		"/":                     true,
		"/account?tab=1#top":    true,
		"":                      false,
		"//evil.example":        false,
		`/\evil.example`:        false,
		"https://pay.example/x": false,
		"account":               false,
		"/a b":                  false,
	} {
		if got := LocalPath(to); got != want {
			t.Errorf("LocalPath(%q) = %v", to, got)
		}
	}
}
