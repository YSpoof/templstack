package ui

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// bodySeen is what a middleware read of a submission's body: its type, how
// many bytes and the error that ended the read.
type bodySeen struct {
	kind string
	n    int
	err  error
}

// A form's own body type is checked after the page's middleware, which sees
// a body of a type the form does not take, bounded at FormBodyBytes whatever
// the form's upload limit, and cut there with *http.MaxBytesError; the
// submission is then answered 415, without JavaScript as from the runtime.
// A body of the form's own type keeps the form's limit.
func TestFormWrongBodyTypeAfterTheChain(t *testing.T) {
	captureCallLog(t)
	withRouteView(t, viewIndex)
	withPageData(t)
	var seen bodySeen
	record := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			b, err := io.ReadAll(r.Body)
			seen = bodySeen{r.Header.Get("Content-Type"), len(b), err}
			if r.Header.Get("X-Refuse") == "401" {
				http.Error(rw, "Unauthorized", http.StatusUnauthorized)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(b))
			next.ServeHTTP(rw, r)
		})
	}
	chain := &link.Middleware{
		Package:    "example.com/bodytype/open",
		Own:        []func(http.Handler) http.Handler{record},
		ErrorPages: func(*http.Request, int) []func() templ.Component { return nil },
	}
	page := behind(chain, servePage(func(*http.Request) templ.Component { return text("<p>page</p>") }, chain.ErrorPages))
	mux := http.NewServeMux()
	mux.Handle("POST /open/x", formPost(page))
	h := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})

	urlencoded := "application/x-www-form-urlencoded"
	over := strings.Repeat("a", render.FormBodyBytes)
	bigFile := "--x\r\nContent-Disposition: form-data; name=\"F\"; filename=\"a.bin\"\r\nContent-Type: application/octet-stream\r\n\r\n" +
		strings.Repeat("b", 2<<20) + "\r\n--x--\r\n"
	for _, c := range []struct {
		what, form, kind, body string
		want                   int
		cut                    bool
	}{
		{"multipart to a plain form", "uiNamesTest.form", namesMultipartType, namesMultipart, http.StatusUnsupportedMediaType, false},
		{"URL-encoded to a file form", "uiNamesTest.files", urlencoded, "A=1", http.StatusUnsupportedMediaType, false},
		{"multipart over the bound to a plain form", "uiNamesTest.form", namesMultipartType, "--x\r\n" + over, http.StatusUnsupportedMediaType, true},
		{"URL-encoded over the bound to a file form", "uiNamesTest.files", urlencoded, "A=" + over, http.StatusUnsupportedMediaType, true},
		{"a file over FormBodyBytes to a file form", "uiNamesTest.files", namesMultipartType, bigFile, http.StatusSeeOther, false},
	} {
		for _, runtime := range []bool{false, true} {
			r := namesRequest("/open/x?_form="+c.form, c.kind, c.body)
			want := c.want
			if !runtime {
				r.Header.Del(requestHeader)
			} else if want == http.StatusSeeOther {
				want = http.StatusNoContent
			}
			seen = bodySeen{}
			rw := httptest.NewRecorder()
			h.ServeHTTP(rw, r)
			if rw.Code != want || rw.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("%s, runtime %t: %d %q %v, want %d", c.what, runtime, rw.Code, rw.Body, rw.Header(), want)
			}
			_, tooBig := errors.AsType[*http.MaxBytesError](seen.err)
			n := len(c.body)
			if c.cut {
				n = render.FormBodyBytes
			}
			if seen.kind != c.kind || seen.n != n || tooBig != c.cut || !c.cut && seen.err != nil {
				t.Errorf("%s, runtime %t: the middleware saw %q, %d bytes, %v; want %q, %d bytes, cut %t", c.what, runtime, seen.kind, seen.n, seen.err, c.kind, n, c.cut)
			}
		}
	}
	// A guard that reads the body before it refuses sees no more of a body
	// of the wrong type than FormBodyBytes, its answer the visitor's.
	r := namesRequest("/open/x?_form=uiNamesTest.files", urlencoded, "A="+over)
	r.Header.Set("X-Refuse", "401")
	seen = bodySeen{}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	if _, cut := errors.AsType[*http.MaxBytesError](seen.err); rw.Code != http.StatusUnauthorized || !cut || seen.n != render.FormBodyBytes {
		t.Errorf("a refusing guard: %d, it read %d bytes, %v", rw.Code, seen.n, seen.err)
	}
}
