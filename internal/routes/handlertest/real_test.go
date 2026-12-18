package handlertest_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/dotted"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/endpoints"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/realguard"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/realplain"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/realui"
	"github.com/yspoof/templstack/internal/routes/testdata/support"
	"github.com/yspoof/templstack/ui"
)

// The generated handlers of the golden trees that import the real package
// ui, and the cross-origin protection of endpoints.

// TestCrossOrigin: an endpoint that answers an unsafe method is behind the
// cross-origin protection, one marked open is not; safe methods and
// requests from programs other than browsers pass.
func TestCrossOrigin(t *testing.T) {
	for name, h := range map[string]http.Handler{"stand-in": endpoints.Handler(), "real ui": realui.Handler()} {
		paths := map[string]string{"protected": "/upload", "open": "/api/hook", "safe": "/health"}
		if name == "real ui" {
			paths = map[string]string{"protected": "/submit", "open": "/hook"}
		}
		for _, c := range []struct {
			path, method string
			header       []string
			status       int
		}{
			{paths["protected"], "POST", []string{"Sec-Fetch-Site", "cross-site"}, 403},
			{paths["protected"], "POST", []string{"Sec-Fetch-Site", "same-origin"}, 200},
			{paths["protected"], "POST", []string{"Sec-Fetch-Site", "same-site"}, 403},
			{paths["protected"], "POST", []string{"Origin", "https://evil.example"}, 403},
			{paths["protected"], "POST", nil, 200}, // a program, not a browser
			{paths["open"], "POST", []string{"Sec-Fetch-Site", "cross-site"}, 200},
			{paths["safe"], "GET", []string{"Sec-Fetch-Site", "cross-site"}, 200},
		} {
			if c.path == "" {
				continue
			}
			if rec := request(h, c.method, c.path, c.header...); rec.Code != c.status {
				t.Errorf("%s: %s %s %v: %d, want %d", name, c.method, c.path, c.header, rec.Code, c.status)
			}
		}
	}
	// open without methods: every method, from any site. Safe methods
	// reach an endpoint without a method list from any site.
	for _, c := range []struct{ method, path, body string }{
		{"DELETE", "/api/open", "open DELETE"},
		{"POST", "/api/open", "open POST"},
		{"OPTIONS", "/api/stats", "stats OPTIONS"},
		{"HEAD", "/api/stats", ""},
	} {
		rec := request(endpoints.Handler(), c.method, c.path, "Sec-Fetch-Site", "cross-site")
		if rec.Code != 200 || c.body != "" && rec.Body.String() != c.body {
			t.Errorf("%s %s cross-site: %d %q, want 200 %q", c.method, c.path, rec.Code, rec.Body.String(), c.body)
		}
	}
	// ui.TrustOrigin admits a cross-site request from the trusted origin.
	if err := ui.TrustOrigin("https://trusted.example"); err != nil {
		t.Fatal(err)
	}
	if rec := request(realui.Handler(), "POST", "/submit", "Sec-Fetch-Site", "cross-site", "Origin", "https://trusted.example"); rec.Code != 200 {
		t.Errorf("POST /submit from a trusted origin: %d, want 200", rec.Code)
	}
	if rec := request(realui.Handler(), "POST", "/submit", "Sec-Fetch-Site", "cross-site", "Origin", "https://other.example"); rec.Code != 403 {
		t.Errorf("POST /submit from another origin: %d, want 403", rec.Code)
	}
	// Every unsafe endpoint of the stand-in tree is protected.
	for _, c := range []struct{ method, path string }{{"DELETE", "/api/stats"}, {"POST", "/api/users/7"}} {
		if rec := request(endpoints.Handler(), c.method, c.path, "Sec-Fetch-Site", "cross-site"); rec.Code != 403 {
			t.Errorf("%s %s cross-site: %d, want 403", c.method, c.path, rec.Code)
		}
	}
}

// TestRealUI runs a generated handler on the real package ui: a failing page,
// the error pages for 404 and 500, and the page header.
func TestRealUI(t *testing.T) {
	h := realui.Handler()
	for _, c := range []struct {
		method, path string
		status       int
		body         string
		header       bool
	}{
		{"GET", "/", 200, "<main>[home]</main>", true},
		{"GET", "/fail", 500, "<main>[oops 500]</main>", true},
		{"GET", "/abc", 404, "<main>[oops 404]</main>", true},
		{"GET", "/1/nothing", 404, "<main>[oops 404]</main>", true},
		{"HEAD", "/1/nothing", 404, "", true},
		// A request that reads no page gets the plain 404, as from a guard's ui.ErrorPage.
		{"POST", "/1/nothing", 404, "404 page not found\n", false},
		// A page's URL answers POST for forms only: without _form, 405.
		{"POST", "/1", 405, "405 method not allowed\n", false},
	} {
		rec := request(h, c.method, c.path)
		_, header := rec.Header()["X-Templstack-Page"]
		if rec.Code != c.status || c.method != "HEAD" && regions(rec.Body.String()) != c.body || header != c.header {
			t.Errorf("%s %s: %d %q, page header %v; want %d %q, %v", c.method, c.path, rec.Code, regions(rec.Body.String()), header, c.status, c.body, c.header)
		}
	}
}

// TestFormSubmissions: a page's URL answers POST for a registered form,
// behind the cross-origin checks; the routing scenarios of add-forms.
func TestFormSubmissions(t *testing.T) {
	h := realui.Handler()
	post := func(target, body string, header ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", target, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		for i := 0; i+1 < len(header); i += 2 {
			r.Header.Set(header[i], header[i+1])
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec
	}
	// A guarded form, on its page behind RequireAdmin: the guard's redirect
	// is the 204 answer for the runtime, a 303 for a document, with its
	// cookie; its refusal keeps its status; the form runs once let in. On
	// a page outside the guard it is not there.
	guarded := realguard.Handler()
	for _, c := range []struct {
		target   string
		header   []string
		status   int
		redirect string
	}{
		{"/admin?_form=realguard.rename", []string{"X-Templstack-Request", "1"}, 204, "/signin"},
		{"/admin?_form=realguard.rename", nil, 303, "/signin"},
		{"/admin?_form=realguard.rename", []string{"X-Admin", "blocked", "X-Templstack-Request", "1"}, 403, ""},
		{"/admin?_form=realguard.rename", []string{"X-Admin", "ana", "X-Templstack-Request", "1"}, 204, "/admin"},
		{"/admin?_form=realguard.rename", []string{"X-Admin", "ana"}, 303, "/admin"},
		{"/?_form=realguard.rename", []string{"X-Admin", "ana"}, 404, ""},
	} {
		r := httptest.NewRequest("POST", c.target, strings.NewReader("Name=x"))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		for i := 0; i+1 < len(c.header); i += 2 {
			r.Header.Set(c.header[i], c.header[i+1])
		}
		rec := httptest.NewRecorder()
		guarded.ServeHTTP(rec, r)
		to := rec.Header().Get("Location")
		if rec.Code == 204 {
			to = rec.Header().Get("X-Templstack-Redirect")
		}
		if rec.Code != c.status || to != c.redirect {
			t.Errorf("guarded POST %s %v: %d %v, want %d %q", c.target, c.header, rec.Code, rec.Header(), c.status, c.redirect)
		}
		if c.redirect == "/signin" && len(rec.Result().Header.Values("Set-Cookie")) != 1 {
			t.Errorf("guarded POST %v: the guard's cookie is missing: %v", c.header, rec.Header())
		}
	}
	for _, c := range []struct {
		target, body string
		header       []string
		status       int
		location     string
	}{
		{"/1?_form=realui.probe", "Next=%2Fdone", nil, 303, "/done"},
		{"/?_form=realui.probe&q=1", "Next=%2F", nil, 303, "/"},
		{"/1?_form=nothing", "Next=%2F", nil, 404, ""},
		{"/1", "Next=%2F", nil, 405, ""},
		{"/abc?_form=realui.probe", "Next=%2F", nil, 404, ""}, // the path names no page
		{"/1/nothing?_form=realui.probe", "Next=%2F", nil, 404, ""},
		{"/1?_form=realui.probe", "Next=%2F", []string{"Sec-Fetch-Site", "cross-site"}, 403, ""},
		{"/1?_form=realui.probe", "Next=%2F", []string{"Content-Type", "multipart/form-data; boundary=x"}, 415, ""},
	} {
		rec := post(c.target, c.body, c.header...)
		if rec.Code != c.status || rec.Header().Get("Location") != c.location {
			t.Errorf("POST %s %v: %d %v, want %d %q", c.target, c.header, rec.Code, rec.Header(), c.status, c.location)
		}
	}
}

// TestDottedNames: a file's URL segment is its name without its last
// extension, so a dotted name keeps its dots.
func TestDottedNames(t *testing.T) {
	serve(t, dotted.Handler(), []exchange{
		{"GET", "/todos", 200, "todos"},
		{"GET", "/todos.json", 200, "todos.json"},
		{"GET", "/feed.xml", 200, "feed.xml"},
		{"GET", "/feed", 404, ""},
		{"GET", "/about.v2", 200, "about.v2"},
		{"GET", "/about", 404, ""},
	})
	if got := support.Pages("/golden/dotted/"); !slices.Equal(got, []string{"/", "/about.v2", "/todos"}) {
		t.Errorf("page list %q", got)
	}
}

// TestRealPlainAnswers: without any error page, the real package ui answers
// a path that names no page and a failed page with the plain 404 and 500,
// text without the page header; its page, without a layout, renders in the
// default document.
func TestRealPlainAnswers(t *testing.T) {
	h := realplain.Handler()
	if rec := request(h, "GET", "/"); rec.Code != 200 || !strings.HasPrefix(rec.Body.String(), "<!DOCTYPE html>") || !strings.Contains(rec.Body.String(), " page-->home<!--/ts&") || rec.Header().Get("X-Templstack-Page") == "" {
		t.Errorf("GET /: %d %q %v", rec.Code, rec.Body.String(), rec.Header())
	}
	for _, c := range []struct {
		path   string
		status int
		body   string
	}{
		{"/nothing", 404, "404 page not found\n"},
		{"/fail", 500, "Internal Server Error\n"},
	} {
		rec := request(h, "GET", c.path)
		_, header := rec.Header()["X-Templstack-Page"]
		if rec.Code != c.status || rec.Body.String() != c.body || header || rec.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
			t.Errorf("GET %s: %d %q, headers %v; want %d %q in plain text, no page header", c.path, rec.Code, rec.Body.String(), rec.Header(), c.status, c.body)
		}
	}
}
