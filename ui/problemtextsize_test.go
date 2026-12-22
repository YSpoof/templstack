package ui

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

// englishTooLarge is the 413 body without the application's words.
const englishTooLarge = "413 request body too large\n"

// oversize is a submission over its form's limits: the form, the page it
// is posted to, its body and the body's content type.
type oversize struct {
	name, form, page, body, contentType string
}

// post submits s to h, as the runtime when runtime is set, with edit.
func (s oversize) post(h http.Handler, runtime bool, edit func(*http.Request)) (int, string, http.Header) {
	rw := submit(h, s.page+"_form="+s.form, s.body, runtime, func(r *http.Request) {
		r.Header.Set("Content-Type", s.contentType)
		if edit != nil {
			edit(r)
		}
	})
	return rw.Code, rw.Body.String(), rw.Header()
}

// oversizes returns, with its page, each way a submission is over its
// form's limits: a URL-encoded body above 1 MiB or with more than 1000
// fields (edit form of formserve_test.go); a multipart body above the
// form's upload limit (8 MiB), with more than 1000 parts, text values
// above 1 MiB together, or one text value above what mime/multipart keeps
// of text (1 MiB + 10 MiB) under a raised limit (upload forms of
// formupload_test.go).
func oversizes(t *testing.T) []struct {
	oversize
	h http.Handler
} {
	t.Helper()
	encoded := func(name, body string) oversize {
		return oversize{name, "uiFormServe.edit", "/edit?id=7&", body, "application/x-www-form-urlencoded"}
	}
	multi := func(name, form string, parts ...upload) oversize {
		body, contentType := multipartBody(t, parts...)
		return oversize{name, form, "/forms/upload?", body.String(), contentType}
	}
	many := make([]upload, 1001)
	for i := range many {
		many[i] = field("Tags", "x")
	}
	edit := editPage(false)
	return []struct {
		oversize
		h http.Handler
	}{
		{encoded("body", "Email="+strings.Repeat("a", 1<<20)), edit},
		{encoded("fields", strings.Repeat("Tags=a&", 1000)+"Tags=a"), edit},
		{multi("multipart body", "formsUpload", attach("Avatar", "big.bin", 9<<20)), uploadPage},
		{multi("multipart parts", "formsUpload", many...), uploadPage},
		{multi("multipart text", "formsUpload", upload{name: "Title", size: 600 << 10}, upload{name: "Tags", size: 600 << 10}), uploadPage},
		{multi("multipart text part", "formsUploadBig", upload{name: "Title", size: 12 << 20}), uploadPage},
	}
}

// wantTooLarge reports what differs from a 413 of the plain text body
// want, the function not run.
func wantTooLarge(t *testing.T, what string, h http.Handler, s oversize, runtime bool, edit func(*http.Request), want string) {
	t.Helper()
	formRuns.Store(0)
	before := uploaded.runs
	code, body, header := s.post(h, runtime, edit)
	if code != http.StatusRequestEntityTooLarge || body != want || formRuns.Load() != 0 || uploaded.runs != before {
		t.Errorf("%s %s (runtime %v): %d %.80q, %d+%d runs; want 413 %q", s.name, what, runtime, code, body, formRuns.Load(), uploaded.runs-before, want)
	}
	if got := header.Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("%s %s: Content-Type %q", s.name, what, got)
	}
	if got := header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("%s %s: Cache-Control %q", s.name, what, got)
	}
}

// A submission over the form's limits is the problem FormTooLarge of the
// whole form, field "": the 413 of a document submission and of the
// runtime alike carries the application's text, plain; without it, or
// for "" from the function, the English line as before.
func TestProblemTextWordsFormTooLarge(t *testing.T) {
	captureCallLog(t)
	cases := oversizes(t)
	for _, c := range cases {
		for _, runtime := range []bool{false, true} {
			wantTooLarge(t, "without a function", c.h, c.oversize, runtime, inPortuguese, englishTooLarge)
		}
	}
	calls := setWords(t)
	var want []worded
	for _, c := range cases {
		for _, runtime := range []bool{false, true} {
			wantTooLarge(t, "in Portuguese", c.h, c.oversize, runtime, inPortuguese, portuguese[FormTooLarge]+"\n")
			wantTooLarge(t, "in English", c.h, c.oversize, runtime, nil, englishTooLarge)
			once := worded{c.form, "", FormTooLarge}
			want = append(want, once, once)
		}
	}
	if !slices.Equal(*calls, want) {
		t.Errorf("calls %v, want %v", *calls, want)
	}
}

// Text with markup is written as it is, plain text, never HTML.
func TestProblemTextFormTooLargePlain(t *testing.T) {
	captureCallLog(t)
	ProblemText(func(*Cx, string, Problem) string { return "<b>grande</b>" })
	t.Cleanup(func() { ProblemText(nil) })
	c := oversizes(t)[0]
	wantTooLarge(t, "markup", c.h, c.oversize, false, nil, "<b>grande</b>\n")
}

// A panic of the function is reported as the form's failure, 413, and
// the English line answers.
func TestProblemTextPanicFormTooLarge(t *testing.T) {
	captureCallLog(t)
	told := recordFailures(t)
	setPanicking(t)
	c := oversizes(t)[1]
	wantTooLarge(t, "panic", c.h, c.oversize, false, nil, englishTooLarge)
	wantFailures(t, "one panic", told(), Failure{Kind: "form", Name: "uiFormServe.edit", Status: http.StatusRequestEntityTooLarge})
	for _, f := range told() {
		if f.Panic != "no words" || f.Stack == "" {
			t.Errorf("panic %v, stack %q", f.Panic, f.Stack)
		}
	}
}
