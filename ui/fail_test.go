package ui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// statusPages returns the error pages for route, nearest first: each one
// made for the request's status.
func statusPages(list ...func(status int) templ.Component) func(*http.Request, int) []func() templ.Component {
	return func(_ *http.Request, status int) []func() templ.Component {
		var out []func() templ.Component
		for _, page := range list {
			out = append(out, func() templ.Component { return page(status) })
		}
		return out
	}
}

// showStatus is an error page that shows its name and status.
func showStatus(name string) func(int) templ.Component {
	return func(status int) templ.Component { return text(fmt.Sprintf("<h1>%s %d</h1>", name, status)) }
}

// failWith is an error page that fails with status.
func failWith(status int) func(int) templ.Component {
	return func(int) templ.Component { return Fail(status) }
}

// pageFn is a page function that returns c.
func pageFn(c templ.Component) func(*http.Request) templ.Component {
	return func(*http.Request) templ.Component { return c }
}

// guarded is a layout that renders secret, then c, then the page.
func guarded(c, page templ.Component) templ.Component {
	return Wrap(then(text("<header>secret</header>"), c, templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return templ.GetChildren(ctx).Render(ctx, w)
	})), page)
}

// wantFailure checks an answer with status and body, with or without the
// page header, holding nothing secret.
func wantFailure(t *testing.T, what string, rec *httptest.ResponseRecorder, status int, body string, header bool) {
	t.Helper()
	if rec.Code != status || rec.Body.String() != body || strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("%s: %d %q; want %d %q", what, rec.Code, rec.Body, status, body)
	}
	if got := rec.Header().Get(pageHeader) != ""; got != header {
		t.Errorf("%s: page header %v, want %v", what, got, header)
	}
	if rec.Header().Get("Location") != "" || rec.Header().Get(redirectHeader) != "" || rec.Header().Get("Cache-Control") != "private, no-cache" {
		t.Errorf("%s: headers %v", what, rec.Header())
	}
}

func TestFailErrorPage(t *testing.T) {
	nested := wrapIn("<div>secret", wrapIn("<section>", wrapIn("<p>", Fail(403), "</p>"), "</section>"), "</div>")
	near, root := showStatus("near"), showStatus("root")
	for _, test := range []struct {
		what   string
		page   templ.Component
		pages  []func(int) templ.Component
		status int
		body   string
	}{
		{"nested component", nested, nil, 403, "<h1>near 403</h1>"},
		{"layout", guarded(Fail(401), text("<p>secret</p>")), nil, 401, "<h1>near 401</h1>"},
		{"Go page function", Fail(410), nil, 410, "<h1>near 410</h1>"},
		{"swallowed error", then(text("<p>secret</p>"), Fail(403), text("<p>secret</p>")), nil, 403, "<h1>near 403</h1>"},
		{"unregistered status", Fail(499), nil, 499, "<h1>near 499</h1>"},
		{"lowest and highest", then(Fail(400), Fail(599)), nil, 599, "<h1>near 599</h1>"},
		{"not found, then failure", then(NotFound(text("secret")), Fail(403)), nil, 403, "<h1>near 403</h1>"},
		{"last one wins", then(Fail(401), Fail(403)), nil, 403, "<h1>near 403</h1>"},
		{"404", Fail(404), nil, 404, "<h1>near 404</h1>"},
		{"error page that fails with a status", Fail(403), []func(int) templ.Component{failWith(500), root}, 403, "<h1>root 403</h1>"},
		{"guard in the layout around the error page", guarded(Fail(401), text("<p>secret</p>")), []func(int) templ.Component{
			func(status int) templ.Component { return guarded(Fail(401), near(status)) }, root,
		}, 401, "<h1>root 401</h1>"},
	} {
		list := test.pages
		if list == nil {
			list = []func(int) templ.Component{near, root}
		}
		wantFailure(t, test.what, get(route(pageFn(test.page), statusPages(list...)), http.MethodGet), test.status, test.body, true)
	}
}

func TestFailPlainAnswer(t *testing.T) {
	for _, test := range []struct {
		what   string
		h      http.Handler
		status int
		body   string
	}{
		{"Page", pageOf(Fail(503)), 503, "Service Unavailable\n"},
		{"status without a text", pageOf(Fail(499)), 499, "499\n"},
		{"no error page", route(pageFn(Fail(403)), nil), 403, "Forbidden\n"},
		{"every error page fails", route(pageFn(Fail(403)), statusPages(failWith(401), failWith(403))), 403, "Forbidden\n"},
	} {
		rec := get(test.h, http.MethodGet)
		wantFailure(t, test.what, rec, test.status, test.body, false)
		if rec.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
			t.Errorf("%s: Content-Type %q", test.what, rec.Header().Get("Content-Type"))
		}
	}
}

func TestFailPrecedence(t *testing.T) {
	errorPages := statusPages(showStatus("near"))
	for what, c := range map[string]templ.Component{
		"failure, then redirect":      then(Fail(401), Redirect("/login")),
		"redirect, then failure":      then(Redirect("/login"), Fail(401)),
		"out of range, then redirect": then(Fail(302), Redirect("/login")),
	} {
		wantRedirect(t, what, serve(route(pageFn(c), errorPages), http.MethodGet, false), 303, "/login")
	}
	withLog(t, io.Discard)
	panics := templ.ComponentFunc(func(context.Context, io.Writer) error { panic("secret") })
	if rec := get(route(pageFn(then(Fail(403), panics)), errorPages), http.MethodGet); rec.Code != 500 || rec.Body.String() != "<h1>near 500</h1>" {
		t.Errorf("panic after failure: %d %q", rec.Code, rec.Body)
	}
}

func TestFailStatusOutOfRange(t *testing.T) {
	for _, status := range []int{0, 200, 302, 399, 600} {
		var logged strings.Builder
		withLog(t, &logged)
		rec := get(route(pageFn(wrapIn("<p>secret</p>", Fail(status), "")), statusPages(showStatus("near"))), http.MethodGet)
		wantFailure(t, fmt.Sprint(status), rec, 500, "<h1>near 500</h1>", true)
		if !strings.Contains(logged.String(), "page render failed") || !strings.Contains(logged.String(), fmt.Sprintf("status %d is not from 400 to 599", status)) {
			t.Errorf("%d: log %q", status, logged.String())
		}
	}
	withLog(t, io.Discard)
	wantFailure(t, "Page", get(pageOf(Fail(200)), http.MethodGet), 500, "Internal Server Error\n", false)
	var logged strings.Builder
	withLog(t, &logged)
	rec := get(route(pageFn(Fail(403)), statusPages(failWith(302), showStatus("root"))), http.MethodGet)
	wantFailure(t, "error page", rec, 403, "<h1>root 403</h1>", true)
	if !strings.Contains(logged.String(), "error page render failed") || !strings.Contains(logged.String(), "status 302") {
		t.Errorf("error page: log %q", logged.String())
	}
}

func TestFailNotLogged(t *testing.T) {
	var logged strings.Builder
	withLog(t, &logged)
	get(route(pageFn(Fail(403)), statusPages(failWith(401), showStatus("root"))), http.MethodGet)
	get(route(pageFn(Fail(403)), nil), http.MethodGet)
	get(pageOf(Fail(401)), http.MethodGet)
	if logged.Len() != 0 {
		t.Errorf("log %q", logged.String())
	}
}

// The page header goes with a rendered error page for GET and HEAD only.
func TestFailByMethod(t *testing.T) {
	h := route(pageFn(Fail(403)), statusPages(showStatus("near")))
	for method, header := range map[string]bool{http.MethodGet: true, http.MethodHead: true, http.MethodPost: false} {
		rec := get(h, method)
		if rec.Code != 403 || (rec.Header().Get(pageHeader) == currentBuild()) != header {
			t.Errorf("%s: %d %v", method, rec.Code, rec.Header())
		}
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	head, _ := http.NewRequest(http.MethodHead, srv.URL, nil)
	head.Header.Set("Accept", "text/html") // as a browser's
	res, err := http.DefaultClient.Do(head)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != 403 || len(body) != 0 || res.Header.Get(pageHeader) == "" {
		t.Errorf("HEAD: %d %q %v", res.StatusCode, body, res.Header)
	}
	// The navigation in place gets the same answer as a document load.
	if rec := serve(h, http.MethodGet, true); rec.Code != 403 || rec.Body.String() != "<h1>near 403</h1>" || rec.Header().Get(pageHeader) == "" {
		t.Errorf("navigation: %d %q %v", rec.Code, rec.Body, rec.Header())
	}
}

// Fail needs a render context, as every component that writes to it does.
func TestFailOutsideARender(t *testing.T) {
	mustPanic(t, "Fail", func() { _ = Fail(403).Render(context.Background(), io.Discard) }, "ui.Fail")
}
