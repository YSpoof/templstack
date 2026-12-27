package ui

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// A URL-encoded body the page's middleware read before the form.

// readingFirst is the edit page behind checkForm (formPost), then behind
// read, a middleware that reads the body and hands the request on, as a
// route tree serves a page with middleware.
func readingFirst(read func(r *http.Request)) http.Handler {
	page := editPage(false)
	return formPost(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		read(r)
		page.ServeHTTP(w, r)
	}))
}

// wrappedBody is a body a middleware wrapped, as one that counts or logs
// what is read.
type wrappedBody struct{ io.ReadCloser }

// A middleware that reads a URL-encoded body (r.FormValue, r.ParseForm, or
// the bytes themselves) leaves the form what the visitor sent: the function
// gets the input of the body, never an empty one, and a body the form
// refuses is refused as without the middleware.
func TestFormBodyReadByMiddleware(t *testing.T) {
	log := captureCallLog(t)
	const target = "/edit?_form=uiFormServe.edit"
	for name, read := range map[string]func(r *http.Request){
		"PostFormValue": func(r *http.Request) { _ = r.PostFormValue("csrf") },
		"ParseForm":     func(r *http.Request) { _ = r.ParseForm() },
		"drained":       func(r *http.Request) { _, _ = io.Copy(io.Discard, r.Body) },
		"partly":        func(r *http.Request) { _, _ = r.Body.Read(make([]byte, 3)) },
		// A middleware that wraps the body, with a bound of its own or to
		// count it, and then reads it.
		"wrapped, drained": func(r *http.Request) {
			r.Body = http.MaxBytesReader(nil, r.Body, 2*render.FormBodyBytes)
			_, _ = io.Copy(io.Discard, r.Body)
		},
		"wrapped, ParseForm": func(r *http.Request) {
			r.Body = &wrappedBody{r.Body}
			_ = r.ParseForm()
		},
	} {
		h := readingFirst(read)
		formRuns.Store(0)
		formSeen = editInput{}
		if rw := submit(h, target, "Email=a%40b&Tags=x&Tags=y&Terms=on", false, nil); rw.Code != http.StatusSeeOther || formRuns.Load() != 1 ||
			formSeen.Email != "a@b" || strings.Join(formSeen.Tags, ",") != "x,y" || !formSeen.Terms {
			t.Errorf("%s: %d, %d runs, the function got %+v", name, rw.Code, formRuns.Load(), formSeen)
		}
		// What the form refuses without the middleware, it refuses behind it.
		formRuns.Store(0)
		for body, status := range map[string]int{
			"Emial=a":         http.StatusBadRequest,
			"Email=a&Email=b": http.StatusBadRequest,
			"Email=%zz":       http.StatusBadRequest,
			"Email=" + strings.Repeat("a", render.FormBodyBytes): http.StatusRequestEntityTooLarge,
		} {
			if rw := submit(h, target, body, false, nil); rw.Code != status {
				t.Errorf("%s: body %.20q: %d, want %d", name, body, rw.Code, status)
			}
		}
		if formRuns.Load() != 0 {
			t.Errorf("%s: a refused body ran the function %d times", name, formRuns.Load())
		}
	}
	if strings.Contains(log.String(), bodyReadMessage) {
		t.Errorf("a middleware of the route tree is told to use the route tree: %q", log)
	}
}

// failsOnce is a body whose first read fails and whose next ones end it.
type failsOnce struct{ failed bool }

func (b *failsOnce) Read([]byte) (int, error) {
	if !b.failed {
		b.failed = true
		return 0, errors.New("connection reset by peer")
	}
	return 0, io.EOF
}

func (*failsOnce) Close() error { return nil }

// A reader a middleware left in the body's place that fails on its first
// read and then ends is no empty body: 400, and the function does not run.
func TestFormBodyReaderFailsOnce(t *testing.T) {
	captureCallLog(t)
	h := readingFirst(func(r *http.Request) { r.Body = &failsOnce{} })
	formRuns.Store(0)
	if rw := submit(h, "/edit?_form=uiFormServe.edit", "Email=a", false, nil); rw.Code != http.StatusBadRequest || formRuns.Load() != 0 {
		t.Errorf("%d, %d runs; want 400 and none", rw.Code, formRuns.Load())
	}
}
