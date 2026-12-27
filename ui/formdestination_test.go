package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The default destination of a submission, the page's own URL, is the
// visitor's: one the destination rule refuses (a path that starts with two
// slashes, which a handler without a mux does not clean) is answered 400
// before the body is read or the function runs, unlogged, as one too long
// is answered 414; never a 500 after the function ran.
func TestFormPageURLNoDestination(t *testing.T) {
	log := captureCallLog(t)
	page := editPage(false)
	for _, runtime := range []bool{false, true} {
		formRuns.Store(0)
		rw := submit(page, "//evil.example/edit?_form=uiFormServe.edit", "Email=a", runtime, nil)
		if rw.Code != http.StatusBadRequest || formRuns.Load() != 0 || rw.Header().Get("Location") != "" || rw.Header().Get(redirectHeader) != "" {
			t.Errorf("runtime %v: %d %v, %d runs; want 400 before the function", runtime, rw.Code, rw.Header(), formRuns.Load())
		}
	}
	if strings.Contains(log.String(), "evil.example") {
		t.Errorf("the visitor's address was logged as the application's mistake: %q", log)
	}
}

// A page whose URL has no path, as one mounted by hand behind
// http.StripPrefix, names no other origin: its submissions are served, and
// only the default destination, which no redirect can hold, is the
// application's mistake, a 500 logged after the function as for any
// destination the rule refuses.
func TestFormPageWithoutAPath(t *testing.T) {
	log := captureCallLog(t)
	page := http.StripPrefix("/edit", editPage(false))
	for _, test := range []struct {
		name, target, body string
		runtime            bool
		status             int
		location, contains string
		runs               int64
	}{
		{name: "a failure", target: "/edit?_form=uiFormServe.edit", body: "Email=taken", status: 422, contains: "<p>is taken|taken||init</p>", runs: 1},
		{name: "a failure in place", target: "/edit?_form=uiFormServe.edit", body: "Email=taken", runtime: true, status: 422, contains: `{"errors":{"Email":"is taken"}}`, runs: 1},
		{name: "cx.Redirect", target: "/edit?_form=uiFormServe.edit", body: "Email=redirect+and+invalid", status: 303, location: "/done", runs: 1},
		{name: "cx.Stay", target: "/edit?_form=uiFormServe.emit", body: "To=stay", runtime: true, status: 204},
		{name: "no destination", target: "/edit?_form=uiFormServe.edit", body: "Email=a", status: 500, runs: 1},
	} {
		formRuns.Store(0)
		rw := submit(page, test.target, test.body, test.runtime, nil)
		if rw.Code != test.status || rw.Header().Get("Location") != test.location || !strings.Contains(rw.Body.String(), test.contains) || formRuns.Load() != test.runs {
			t.Errorf("%s: %d Location %q body %q, %d runs; want %d %q %q, %d runs", test.name, rw.Code, rw.Header().Get("Location"), rw.Body, formRuns.Load(), test.status, test.location, test.contains, test.runs)
		}
	}
	if !strings.Contains(log.String(), "redirect destination refused") {
		t.Errorf("the destination without a path is not logged: %q", log)
	}
}

// What a browser would take to another origin is refused before the
// function, whatever the handler made of the path: two slashes (a
// backslash counts as one, though a path's is escaped), an absolute http
// or https URL. A colon alone makes no scheme: such a path is served, and
// its default destination refused after the function, as any the rule
// refuses, so nothing leaves as a destination.
func TestFormPageURLOfAnotherOrigin(t *testing.T) {
	captureCallLog(t)
	page := editPage(false)
	for path, served := range map[string]bool{"//evil.example/edit": false, "https://evil.example/edit": false, "http://evil.example": false,
		"javascript:alert(1)": true, "x:y": true, "12:30": true} {
		r := httptest.NewRequest(http.MethodPost, "/edit?_form=uiFormServe.edit", strings.NewReader("Email=a"))
		r.URL.Path, r.URL.RawPath = path, path // as a handler that rewrites the path leaves it
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		formRuns.Store(0)
		rw := httptest.NewRecorder()
		page.ServeHTTP(rw, r)
		status, runs := http.StatusBadRequest, int64(0)
		if served {
			status, runs = http.StatusInternalServerError, 1
		}
		if rw.Code != status || formRuns.Load() != runs || rw.Header().Get("Location") != "" || rw.Header().Get(redirectHeader) != "" {
			t.Errorf("%q: %d %v, %d runs; want %d, %d runs and no destination", path, rw.Code, rw.Header(), formRuns.Load(), status, runs)
		}
	}
	// A relative path with a colon behind http.StripPrefix: served.
	items := http.StripPrefix("/items/", page)
	for target, body := range map[string]string{"/items/12:30": "Email=taken", "/items/a:b": "Email=taken"} {
		formRuns.Store(0)
		if rw := submit(items, target+"?_form=uiFormServe.edit", body, false, nil); rw.Code != http.StatusUnprocessableEntity || formRuns.Load() != 1 {
			t.Errorf("%s: %d, %d runs; want 422", target, rw.Code, formRuns.Load())
		}
	}
	if rw := submit(items, "/items/12:30?_form=uiFormServe.edit", "Email=redirect+and+invalid", false, nil); rw.Code != http.StatusSeeOther || rw.Header().Get("Location") != "/done" {
		t.Errorf("cx.Redirect at /items/12:30: %d %v", rw.Code, rw.Header())
	}
	for to, want := range map[string]bool{"": false, "?id=7": false, "/edit": false, "edit/x?next=http://a": false, "/a?b=//c": false, "a/b:c": false,
		"x:y": false, "12:30": false, "javascript:alert(1)": false,
		"//a": true, `/\a`: true, `\/a`: true, "https://a/": true, "http://a": true, "https://a:8443/x?y": true} {
		if got := leavesOrigin(to); got != want {
			t.Errorf("leavesOrigin(%q) = %v", to, got)
		}
	}
}

// A request line in absolute form without a path (POST http://host?_form=NAME),
// which only a page served without a mux gets, has no page URL a
// destination can hold: 400 before the function, unlogged, as the other
// page URLs the rule refuses.
func TestFormAbsoluteFormWithoutAPath(t *testing.T) {
	log := captureCallLog(t)
	page := editPage(false)
	for _, runtime := range []bool{false, true} {
		formRuns.Store(0)
		rw := submit(page, "http://example.com?_form=uiFormServe.edit", "Email=a", runtime, func(r *http.Request) {
			if r.URL.Path != "" || r.URL.Host == "" {
				t.Fatalf("the request is not in absolute form without a path: %+v", r.URL)
			}
		})
		if rw.Code != http.StatusBadRequest || formRuns.Load() != 0 {
			t.Errorf("runtime %v: %d, %d runs; want 400 before the function", runtime, rw.Code, formRuns.Load())
		}
	}
	if log.Len() > 0 {
		t.Errorf("logged: %q", log)
	}
}
