package ui

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// boundSeen is what boundReader read of the last body.
var boundSeen bodySeen

// boundReader reads the whole body before it hands the request on, as a
// middleware that checks a signature does, and hands on what it read
// followed by the error that ended the read.
func boundReader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		boundSeen = bodySeen{r.Header.Get("Content-Type"), len(b), err}
		rest := io.Reader(bytes.NewReader(nil))
		if err != nil {
			rest = iotest.ErrReader(err)
		}
		r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(b), rest))
		next.ServeHTTP(rw, r)
	})
}

// The body of a call, shard, stream or resource request is bounded before
// the declaration's chain: a middleware that reads it whole is cut at
// maxBody with *http.MaxBytesError, and the answer is the 413 of an
// oversized body.
func TestEndpointBodyBoundedBeforeTheChain(t *testing.T) {
	captureCallLog(t)
	chain := &link.Middleware{
		Package:    "example.com/bound/reader",
		Own:        []func(http.Handler) http.Handler{boundReader},
		ErrorPages: func(*http.Request, int) []func() templ.Component { return nil },
	}
	for _, c := range []struct{ kind, path, name string }{
		{procEndpoint.key, callPath, "uiNamesTest.proc"},
		{shardEndpoint.key, shardPath, "uiNamesTest.shard"},
		{streamEndpoint.key, streamPath, "uiNamesTest.stream"},
		{resourceEndpoint.key, resourcePath, "uiResourceTest.how"},
	} {
		withGuard(t, c.kind, c.name, chain)
		boundSeen = bodySeen{}
		rw := httptest.NewRecorder()
		Assets().ServeHTTP(rw, namesRequest(c.path+c.name, "application/json", strings.Repeat(" ", 2*maxBody)))
		if rw.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("%s: %d %q, want 413", c.kind, rw.Code, rw.Body)
		}
		if _, cut := errors.AsType[*http.MaxBytesError](boundSeen.err); !cut || boundSeen.n != maxBody {
			t.Errorf("%s: the middleware read %d bytes, %v; want %d, cut", c.kind, boundSeen.n, boundSeen.err, maxBody)
		}
	}
}

// The body of any request to a page's address or to a path that names no
// page, of any method, is bounded at maxBody before the chain, as a form
// post's and a page data request's are: a middleware that reads it whole is
// cut there; an endpoint's body is its own.
func TestPageBodyBoundedBeforeTheChain(t *testing.T) {
	captureCallLog(t)
	chain := &link.Middleware{
		Package:    "example.com/bound/page",
		Own:        []func(http.Handler) http.Handler{boundReader},
		ErrorPages: func(*http.Request, int) []func() templ.Component { return nil },
	}
	page := behind(chain, route(func(*http.Request) templ.Component { return text("<p>page</p>") }, nil))
	endpoint := behind(chain, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	for _, c := range []struct {
		name   string
		h      http.Handler
		method string
		cut    bool
	}{
		{"a page's PUT", page, http.MethodPut, true},
		{"a page's DELETE", page, http.MethodDelete, true},
		{"a page's POST without _form", page, http.MethodPost, true},
		{"no page", behind(chain, routeNotFound(nil)), http.MethodPatch, true},
		{"an endpoint", endpoint, http.MethodPost, false},
	} {
		boundSeen = bodySeen{}
		r := httptest.NewRequest(c.method, "/x", strings.NewReader(strings.Repeat(" ", 2*maxBody)))
		rw := httptest.NewRecorder()
		rw2, r := install(rw, r)
		c.h.ServeHTTP(rw2, r)
		_, cut := errors.AsType[*http.MaxBytesError](boundSeen.err)
		if c.cut && (!cut || boundSeen.n != maxBody) || !c.cut && (cut || boundSeen.n != 2*maxBody) {
			t.Errorf("%s: the middleware read %d bytes, %v", c.name, boundSeen.n, boundSeen.err)
		}
	}
}
