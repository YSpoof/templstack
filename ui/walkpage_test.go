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

	"github.com/yspoof/templstack/internal/render"
)

// announcing is a component that announces its render's token, as the
// script element does, and then fails: it returns the token it saw in seen,
// so a test can look for it in what the framework logs.
func announcing(seen *string, how string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := Scripts().Render(ctx, w); err != nil {
			return err
		}
		// A marker too: the form every shard's content is made of.
		if _, err := io.WriteString(w, render.CommentStart(ctx, "ts$", "0000000a.1 []")); err != nil {
			return err
		}
		*seen = render.From(ctx).Token()
		if how == "panic" {
			panic("boom")
		}
		return errors.New("boom")
	})
}

// The token is never logged: a failed page render, with or without an error
// page, and a failed shard render are logged by the framework, and no
// record holds the token of the render that failed. It switches
// render.MarkerTokens and the default logger, so it must not run in
// parallel.
func TestWalkTokenNotLogged(t *testing.T) {
	withTokens(t, true)
	check := func(what, token string, log *strings.Builder) {
		t.Helper()
		if len(token) != 26 {
			t.Fatalf("%s: token %q: the render announced none", what, token)
		}
		if !strings.Contains(log.String(), "boom") {
			t.Errorf("%s: nothing logged about the failure: %q", what, log)
		}
		if strings.Contains(log.String(), token) {
			t.Errorf("%s: the log holds the token: %s", what, log)
		}
	}
	for _, how := range []string{"error", "panic"} {
		var token string
		var log strings.Builder
		debugLog(t, &log)
		Page(func(*http.Request) templ.Component { return announcing(&token, how) }).
			ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil))
		check("page "+how, token, &log)

		// With an error page that fails the same way: both failures are logged.
		var errorToken string
		log.Reset()
		route(
			func(*http.Request) templ.Component { return announcing(&token, how) },
			oneErrorPage(func(*http.Request) templ.Component { return announcing(&errorToken, how) }),
		).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil))
		check("route page "+how, token, &log)
		check("route page error page "+how, errorToken, &log)

		// A failed shard render.
		var shardToken string
		name := uniqueShardName("walkToken")
		NewShard0(name, func() templ.Component { return announcing(&shardToken, how) })
		log.Reset()
		rw := postShard(name, `{"instance":"1","args":[],"signals":{}}`, nil)
		if rw.Code != http.StatusInternalServerError || strings.Contains(rw.Body.String(), shardToken) {
			t.Errorf("shard %s: status %d, body %q", how, rw.Code, rw.Body)
		}
		check("shard "+how, shardToken, &log)
	}
}

// The empty not-found answer: a route handler without an error page answers
// an unknown path with ui.NotFound(nil), status 404 and no body, and the
// page header for GET and HEAD, not for POST.
func TestWalkEmptyNotFoundHeader(t *testing.T) {
	h := Page(func(*http.Request) templ.Component { return NotFound(nil) })
	for _, c := range []struct {
		method string
		header bool
	}{{http.MethodGet, true}, {http.MethodHead, true}, {http.MethodPost, false}, {http.MethodDelete, false}} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(c.method, "/nowhere", nil))
		header, has := rec.Header()[pageHeader]
		if rec.Code != http.StatusNotFound || rec.Body.Len() != 0 || has != c.header || (has && header[0] != currentBuild()) {
			t.Errorf("%s: %d, body %q, %s %v; want 404, no body, header %v", c.method, rec.Code, rec.Body, pageHeader, header, c.header)
		}
	}
}

// errorDocument is an error page with a head that loads the runtime, as the
// application's layout writes it.
var errorDocument = func(r *http.Request) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "<!DOCTYPE html><html><head>"); err != nil {
			return err
		}
		if err := Scripts().Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "</head><body><h1>Something went wrong</h1></body></html>")
		return err
	})
}

// A route page whose render fails, with an error page: status 500, the error
// page, the page header, nothing of the failure in the body, and the header
// names the build that the error page's own script element announces, so
// the response is one the browser's in-place navigation accepts.
func TestWalkErrorPageIsAPage(t *testing.T) {
	for _, how := range []string{"error", "panic"} {
		var log strings.Builder
		withLog(t, &log)
		var token string
		h := route(func(*http.Request) templ.Component { return announcing(&token, how) }, oneErrorPage(errorDocument))
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(method, "/x", nil))
			body, header := rec.Body.String(), rec.Header().Get(pageHeader)
			if rec.Code != http.StatusInternalServerError || header == "" || header != currentBuild() {
				t.Errorf("%s %s: status %d, %s %q", how, method, rec.Code, pageHeader, header)
			}
			if method == http.MethodHead {
				continue
			}
			if !strings.Contains(body, "<h1>Something went wrong</h1>") || strings.Contains(body, "boom") || strings.Contains(body, token) {
				t.Errorf("%s: body %s", how, body)
			}
			if m := scriptBuild.FindStringSubmatch(body); m == nil || m[1] != header {
				t.Errorf("%s: header %q, the error page's script element %q: %s", how, header, m, body)
			}
		}
	}
}
