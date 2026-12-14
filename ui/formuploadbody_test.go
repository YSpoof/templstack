package ui

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// The body of an upload on its way through the page's middleware, and a
// body that stops in the middle.

// throughMiddleware is the upload page behind checkForm (formPost), then
// behind mw, as a route tree serves a page with middleware.
func throughMiddleware(mw func(http.ResponseWriter, *http.Request) bool) http.Handler {
	return formPost(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if mw(w, r) {
			uploadPage.ServeHTTP(w, r)
		}
	}))
}

// postThrough posts parts as the runtime to the upload form through h.
func postThrough(t *testing.T, h http.Handler, body io.Reader, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/forms/upload?_form=formsUpload", body)
	r.Header.Set("Content-Type", contentType)
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	r.Header.Set("X-Templstack-Request", "1")
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	return rw
}

// A middleware that reads the form itself reads a body bounded by the
// form's limit: over it, the standard library's parse fails and stores
// nothing, and the submission is 413; under it, the form is decoded from
// the middleware's parse, and the files it stored are removed.
func TestUploadThroughMiddleware(t *testing.T) {
	captureCallLog(t)
	listed := ownTemp(t)
	// A CSRF middleware reads a token from the body when its header is
	// absent, and goes on whatever it found.
	csrf := throughMiddleware(func(_ http.ResponseWriter, r *http.Request) bool {
		_ = r.PostFormValue("Title")
		return true
	})
	before := uploaded.runs
	body, contentType := multipartBody(t, field("Title", "x"), attach("Avatar", "big.bin", 9<<20))
	if rw := postThrough(t, csrf, body, contentType); rw.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("over the limit: %d", rw.Code)
	}
	// One that answers itself when the parse fails.
	strict := throughMiddleware(func(w http.ResponseWriter, r *http.Request) bool {
		if err := r.ParseMultipartForm(0); err != nil {
			http.Error(w, "400 bad form", http.StatusBadRequest)
			return false
		}
		return true
	})
	body, contentType = multipartBody(t, field("Title", "x"), attach("Avatar", "big.bin", 9<<20))
	if rw := postThrough(t, strict, body, contentType); rw.Code != http.StatusBadRequest {
		t.Errorf("over the limit, the middleware's answer: %d", rw.Code)
	}
	if names := listed(); len(names) > 0 || uploaded.runs != before {
		t.Errorf("over the limit: left %v, runs %d", names, uploaded.runs-before)
	}
	// Under the limit: ParseMultipartForm(0) stores the file on disk; the
	// function reads it, and it is removed with the answer.
	var stored []string
	parsing := throughMiddleware(func(w http.ResponseWriter, r *http.Request) bool {
		if err := r.ParseMultipartForm(0); err != nil {
			t.Error(err)
		}
		stored = listed()
		return true
	})
	body, contentType = multipartBody(t, field("Title", "ok"), attach("Avatar", "big.bin", 4<<20))
	if rw := postThrough(t, parsing, body, contentType); rw.Code != http.StatusNoContent || uploaded.runs != before+1 || uploaded.files[0] != 4<<20 {
		t.Errorf("parsed by the middleware: %d, runs %d, read %v", rw.Code, uploaded.runs-before, uploaded.files)
	}
	if len(stored) == 0 {
		t.Error("the middleware's parse stored nothing on disk")
	}
	// Refused by the decoding after the middleware's parse: removed too.
	body, contentType = multipartBody(t, field("Avatar", "x"), attach("Photos", "big.bin", 4<<20))
	if rw := postThrough(t, parsing, body, contentType); rw.Code != http.StatusBadRequest {
		t.Errorf("refused after the middleware's parse: %d", rw.Code)
	}
	if names := listed(); len(names) > 0 {
		t.Errorf("left after the middleware's parse: %v", names)
	}
	// A file name over 255 bytes, after the middleware's parse: 400,
	// removed; at 255 bytes, decoded.
	runs := uploaded.runs
	for _, test := range []struct {
		name   string
		status int
	}{
		{strings.Repeat("n", render.FormFileNameBytes+1), http.StatusBadRequest},
		{strings.Repeat("é", 128), http.StatusBadRequest},
		{strings.Repeat("é", 127) + "x", http.StatusNoContent},
	} {
		body, contentType = multipartBody(t, field("Title", "ok"), attach("Avatar", "big.bin", 4<<20), attach("Photos", test.name, 1))
		if rw := postThrough(t, parsing, body, contentType); rw.Code != test.status {
			t.Errorf("file name of %d bytes after the middleware's parse: %d", len(test.name), rw.Code)
		}
		if names := listed(); len(names) > 0 {
			t.Errorf("file name of %d bytes: left %v", len(test.name), names)
		}
	}
	if uploaded.runs != runs+1 {
		t.Errorf("file names: runs %d", uploaded.runs-runs)
	}
	// A middleware that consumed the body some other way: not decoded as
	// empty, but refused.
	drained := throughMiddleware(func(_ http.ResponseWriter, r *http.Request) bool {
		_, _ = io.Copy(io.Discard, r.Body)
		return true
	})
	body, contentType = multipartBody(t, field("Title", "ok"))
	if rw := postThrough(t, drained, body, contentType); rw.Code != http.StatusBadRequest || uploaded.runs != runs+1 {
		t.Errorf("drained: %d, runs %d", rw.Code, uploaded.runs-runs)
	}
}

// failingBody gives its body until after bytes, then fails, as a client
// that went away in the middle of an upload.
type failingBody struct {
	r     io.Reader
	after int
}

func (b *failingBody) Read(p []byte) (int, error) {
	if b.after <= 0 {
		return 0, errors.New("connection reset by peer")
	}
	n, err := b.r.Read(p[:min(len(p), b.after)])
	b.after -= n
	return n, err
}

// A client that disconnects in the middle of the body: 400, the function
// does not run, nothing stays in the temporary directory.
func TestUploadClientGone(t *testing.T) {
	captureCallLog(t)
	listed := ownTemp(t)
	before := uploaded.runs
	body, contentType := multipartBody(t, field("Title", "ok"), attach("Avatar", "big.bin", 6<<20))
	cut := &failingBody{r: bytes.NewReader(body.Bytes()), after: 4 << 20}
	if rw := postThrough(t, throughMiddleware(func(http.ResponseWriter, *http.Request) bool { return true }), cut, contentType); rw.Code != http.StatusBadRequest {
		t.Errorf("status %d", rw.Code)
	}
	if names := listed(); len(names) > 0 || uploaded.runs != before {
		t.Errorf("left %v, runs %d", names, uploaded.runs-before)
	}
}
