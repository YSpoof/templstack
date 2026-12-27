package ui

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"
)

// A body a handler before the page read: a page mounted by hand (ui.Page),
// or a route tree, behind the application's own wrapper.

// A URL-encoded body that reads empty while the request declares a length
// or r.PostForm holds pairs was read by a handler the framework did not see
// (r.FormValue, r.ParseForm, the bytes): 400 before the function, also for
// a body the form would refuse, and the application's mistake is logged,
// never an input decoded from r.PostForm. A submission that is empty stays
// one; a wrapper that gives the body back is decoded as sent.
func TestFormBodyReadBeforeThePage(t *testing.T) {
	page := editPage(false)
	parsed := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = r.PostFormValue("csrf")
			next.ServeHTTP(w, r)
		})
	}
	restored := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		_ = r.ParseForm()
		r.Body = io.NopCloser(bytes.NewReader(body))
		page.ServeHTTP(w, r)
	})
	drained := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			next.ServeHTTP(w, r)
		})
	}
	unknownLength := func(r *http.Request) { r.ContentLength = -1 }
	const target = "/edit?id=7&_form=uiFormServe.edit"
	for _, test := range []struct {
		name   string
		h      http.Handler
		body   string
		status int
		runs   int64
		email  string
		logged bool
		edit   func(r *http.Request)
	}{
		// A parse that kept no pair, and a body read without a parse: its
		// declared length tells that there was one.
		{name: "by hand, no valid pair", h: parsed(page), body: "Email=%zz", status: http.StatusBadRequest, logged: true},
		{name: "by hand, drained", h: drained(page), body: "Email=a", status: http.StatusBadRequest, logged: true},
		{name: "a route tree, drained", h: drained(formPost(page)), body: "Email=a", status: http.StatusBadRequest, logged: true},
		{name: "empty, drained", h: drained(page), body: "", status: http.StatusSeeOther, runs: 1},
		// The limit: a body of unknown length (chunked) read without a
		// parse cannot be told from an empty one.
		{name: "drained, length unknown", h: drained(page), body: "Email=a", status: http.StatusSeeOther, runs: 1, edit: unknownLength},
		{name: "parsed, length unknown", h: parsed(page), body: "Email=a", status: http.StatusBadRequest, logged: true, edit: unknownLength},
		{name: "by hand", h: parsed(page), body: "Email=a", status: http.StatusBadRequest, logged: true},
		{name: "by hand, a body the form refuses", h: parsed(page), body: "Emial=a", status: http.StatusBadRequest, logged: true},
		{name: "by hand, a malformed pair", h: parsed(page), body: "Email=a&Tags=%zz", status: http.StatusBadRequest, logged: true},
		{name: "a route tree", h: parsed(formPost(page)), body: "Email=a", status: http.StatusBadRequest, logged: true},
		{name: "empty", h: parsed(page), body: "", status: http.StatusSeeOther, runs: 1},
		{name: "given back", h: restored, body: "Email=a", status: http.StatusSeeOther, runs: 1, email: "a"},
		{name: "given back, refused", h: restored, body: "Emial=a", status: http.StatusBadRequest},
	} {
		log := captureCallLog(t)
		formRuns.Store(0)
		formSeen = editInput{}
		rw := submit(test.h, target, test.body, false, test.edit)
		if rw.Code != test.status || formRuns.Load() != test.runs || formSeen.Email != test.email {
			t.Errorf("%s: %d, %d runs, the function got %+v; want %d, %d runs, Email %q", test.name, rw.Code, formRuns.Load(), formSeen, test.status, test.runs, test.email)
		}
		line := "level=ERROR msg=\"" + bodyReadMessage + "\" method=POST path=/edit form=uiFormServe.edit"
		if got := strings.Contains(log.String(), line); got != test.logged {
			t.Errorf("%s: logged %v, want %v: %q", test.name, got, test.logged, log)
		}
		if strings.Contains(rw.Body.String(), "handler") {
			t.Errorf("%s: the answer tells the visitor: %q", test.name, rw.Body)
		}
	}
}

// A multipart body has no such hole: the framework decodes with the parser
// a wrapper's r.ParseMultipartForm used, so a parse that succeeded is
// decoded by the form's rules, and a body read any other way is no
// multipart body, 400, never an empty input.
func TestUploadBodyReadBeforeThePage(t *testing.T) {
	captureCallLog(t)
	before := uploaded.runs
	wrapped := func(read func(r *http.Request)) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			read(r)
			uploadPage.ServeHTTP(w, r)
		})
	}
	body, contentType := multipartBody(t, field("Title", "ok"))
	if rw := postThrough(t, wrapped(func(r *http.Request) { _ = r.FormValue("csrf") }), body, contentType); rw.Code != http.StatusNoContent || uploaded.runs != before+1 || uploaded.title != "ok" {
		t.Errorf("parsed: %d, %d runs, title %q", rw.Code, uploaded.runs-before, uploaded.title)
	}
	body, contentType = multipartBody(t, field("Title", "ok"), field("Nothing", "x"))
	if rw := postThrough(t, wrapped(func(r *http.Request) { _ = r.FormValue("csrf") }), body, contentType); rw.Code != http.StatusBadRequest {
		t.Errorf("parsed, a field the form refuses: %d", rw.Code)
	}
	body, contentType = multipartBody(t, field("Title", "ok"))
	if rw := postThrough(t, wrapped(func(r *http.Request) { _, _ = io.Copy(io.Discard, r.Body) }), body, contentType); rw.Code != http.StatusBadRequest {
		t.Errorf("drained: %d", rw.Code)
	}
	if uploaded.runs != before+1 {
		t.Errorf("a refused body ran the function: %d runs", uploaded.runs-before)
	}
}
