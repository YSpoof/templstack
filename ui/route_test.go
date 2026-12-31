package ui

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// text is a component that writes s.
func text(s string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, s)
		return err
	})
}

func failing(how string) func(*http.Request) templ.Component {
	return func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
			_, _ = io.WriteString(w, "<p>secret</p>")
			if how == "panic" {
				panic("boom")
			}
			return errors.New("boom")
		})
	}
}

// pages returns the error pages for route: each component in order,
// nil for one that is passed over.
func pages(list ...templ.Component) func(*http.Request, int) []func() templ.Component {
	return func(_ *http.Request, status int) []func() templ.Component {
		var out []func() templ.Component
		for _, c := range list {
			out = append(out, func() templ.Component { return c })
		}
		return out
	}
}

// get serves a request with method for /x to h with Accept: text/html, as
// a browser sends it.
func get(h http.Handler, method string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, htmlRequest(method, "/x"))
	return rec
}

func failingComponent(how string) templ.Component { return failing(how)(nil) }

// TestRoutePageErrorPage: a page that fails gets the error page with status
// 500 and the page header, none of the failed page, and the failure logged.
func TestRoutePageErrorPage(t *testing.T) {
	for _, how := range []string{"error", "panic"} {
		var logged strings.Builder
		withLog(t, &logged)
		rec := get(route(failing(how), pages(text("<h1>oops</h1>"))), http.MethodGet)
		if rec.Code != http.StatusInternalServerError || rec.Body.String() != "<h1>oops</h1>" {
			t.Errorf("%s: %d %q", how, rec.Code, rec.Body.String())
		}
		if rec.Header().Get(pageHeader) == "" || rec.Header().Get("Content-Type") != "text/html; charset=utf-8" {
			t.Errorf("%s: headers %v", how, rec.Header())
		}
		if !strings.Contains(logged.String(), "page render failed") || !strings.Contains(logged.String(), "boom") {
			t.Errorf("%s: log %q", how, logged.String())
		}
	}
}

// TestRoutePageFallsBack: when the nearest error page fails, the next one up
// renders, with the same status; each failure is logged once.
func TestRoutePageFallsBack(t *testing.T) {
	for name, c := range map[string]struct {
		page   func(*http.Request) templ.Component
		status int
	}{
		"failed page": {failing("panic"), http.StatusInternalServerError},
		"no page":     {func(*http.Request) templ.Component { return noPage }, http.StatusNotFound},
	} {
		var logged strings.Builder
		withLog(t, &logged)
		h := route(c.page, pages(failingComponent("error"), nil, failingComponent("panic"), text("<h1>root</h1>"), text("never")))
		rec := get(h, http.MethodGet)
		if rec.Code != c.status || rec.Body.String() != "<h1>root</h1>" || rec.Header().Get(pageHeader) == "" {
			t.Errorf("%s: %d %q %v", name, rec.Code, rec.Body.String(), rec.Header())
		}
		if n := strings.Count(logged.String(), "error page render failed"); n != 2 {
			t.Errorf("%s: %d error page failures logged, want 2:\n%s", name, n, logged.String())
		}
	}
}

// TestRoutePagePlainAnswers: without error pages, or when none renders, the
// answer is the plain 500 for a failed page and the plain 404 for no page,
// without the page header.
func TestRoutePagePlainAnswers(t *testing.T) {
	for name, c := range map[string]struct {
		h      http.Handler
		status int
	}{
		"none":            {route(failing("error"), nil), 500},
		"all fail":        {route(failing("error"), pages(failingComponent("panic"), failingComponent("error"))), 500},
		"passed over":     {route(failing("error"), pages(nil)), 500},
		"no page":         {route(func(*http.Request) templ.Component { return noPage }, nil), 404},
		"no page failing": {route(func(*http.Request) templ.Component { return noPage }, pages(failingComponent("panic"))), 404},
		"not found":       {routeNotFound(pages(failingComponent("error"))), 404},
		"not found, none": {routeNotFound(nil), 404},
	} {
		var logged strings.Builder
		withLog(t, &logged)
		rec := get(c.h, http.MethodGet)
		if rec.Code != c.status || strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("%s: %d %q", name, rec.Code, rec.Body.String())
		}
		if _, ok := rec.Header()[pageHeader]; ok {
			t.Errorf("%s: a plain answer carries %s", name, pageHeader)
		}
	}
}

// TestRouteNotFound renders the first error page with 404; the page header
// is sent for HEAD and not for POST.
func TestRouteNotFound(t *testing.T) {
	h := routeNotFound(pages(nil, text("<h1>missing</h1>")))
	if rec := get(h, http.MethodGet); rec.Code != 404 || rec.Body.String() != "<h1>missing</h1>" || rec.Header().Get(pageHeader) == "" {
		t.Errorf("GET: %d %q %v", rec.Code, rec.Body.String(), rec.Header())
	}
	if rec := get(h, http.MethodHead); rec.Code != 404 || rec.Header().Get(pageHeader) == "" {
		t.Errorf("HEAD: %d %v", rec.Code, rec.Header())
	}
	if rec := get(h, http.MethodPost); rec.Code != 404 || rec.Header().Get(pageHeader) != "" {
		t.Errorf("POST: %d %v", rec.Code, rec.Header())
	}
}

// TestRoutePageSuccess: a page that renders is served as Page serves it.
func TestRoutePageSuccess(t *testing.T) {
	rec := get(route(func(*http.Request) templ.Component { return NotFound(text("gone")) }, pages(failingComponent("panic"))), http.MethodGet)
	if rec.Code != http.StatusNotFound || rec.Body.String() != "gone" || rec.Header().Get(pageHeader) == "" {
		t.Errorf("%d %q %v", rec.Code, rec.Body.String(), rec.Header())
	}
}

// oneErrorPage returns the error pages for route: the component of page,
// for any status.
func oneErrorPage(page func(*http.Request) templ.Component) func(*http.Request, int) []func() templ.Component {
	return func(r *http.Request, _ int) []func() templ.Component {
		return []func() templ.Component{func() templ.Component { return page(r) }}
	}
}

// A page answered with 200 gets Cache-Control: private, no-cache, so no
// shared cache stores one visitor's render, or keeps the one the application
// set before; an error page, the plain error and a page that is not found
// are no-store whatever was set.
func TestPageCacheControl(t *testing.T) {
	withLog(t, io.Discard)
	const set = "public, max-age=60"
	for name, c := range map[string]struct {
		h            http.Handler
		unset, given string
	}{
		"page":        {route(pageFn(text("<p>page</p>")), nil), "private, no-cache", set},
		"error page":  {route(failing("error"), pages(text("<h1>oops</h1>"))), "no-store", "no-store"},
		"plain error": {route(failing("error"), nil), "no-store", "no-store"},
		"not found":   {routeNotFound(pages(text("<h1>gone</h1>"))), "no-store", "no-store"},
	} {
		if got := get(c.h, http.MethodGet).Header().Values("Cache-Control"); len(got) != 1 || got[0] != c.unset {
			t.Errorf("%s: Cache-Control %q, want %s", name, got, c.unset)
		}
		around := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			rw.Header().Set("Cache-Control", set)
			c.h.ServeHTTP(rw, r)
		})
		if got := get(around, http.MethodGet).Header().Values("Cache-Control"); len(got) != 1 || got[0] != c.given {
			t.Errorf("%s behind %q: Cache-Control %q, want %s", name, set, got, c.given)
		}
	}
}
