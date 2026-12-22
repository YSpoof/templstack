package ui

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// resourceShard reads the rows of uiResourceTest.rows for 2.
var resourceShard = NewShard0("uiResourceTest.shard", func() templ.Component {
	return readText(func(ctx context.Context) string { return fmt.Sprint(len(resourceRows.Get(ctx, 2))) })
})

// readText is a component that writes what read returns.
func readText(read func(ctx context.Context) string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, read(ctx))
		return err
	})
}

// markResource is middleware that puts "marked" in the request's context
// under resourceKey.
func markResource(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), resourceKey{}, "marked")))
	})
}

// htmlRequest is a request of method for target that asks for HTML, as a
// browser's document load: Accept: text/html.
func htmlRequest(method, target string) *http.Request {
	r := httptest.NewRequest(method, target, nil)
	r.Header.Set("Accept", "text/html")
	return r
}

// getPage serves a GET of path to h with Accept: text/html, as a browser
// sends it; edit changes the request first.
func getPage(h http.Handler, path string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	r := htmlRequest(http.MethodGet, path)
	if edit != nil {
		edit(r)
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	return rw
}

// Scenarios "Three reads of one set" and "Two sets": a page, its layout
// and a shard placed in it share the render's memo; a shard's render again
// has its own.
func TestResourceReadOncePerRender(t *testing.T) {
	read := func(n int) templ.Component {
		return readText(func(ctx context.Context) string { return fmt.Sprint(len(resourceRows.Get(ctx, n))) })
	}
	layout := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := read(2).Render(ctx, w); err != nil {
			return err
		}
		return templ.GetChildren(ctx).Render(templ.ClearChildren(ctx), w)
	})
	before := resourceRuns.Load()
	rw := getPage(pageOf(Wrap(layout, templ.Join(read(2), read(3), resourceShard.Component(), read(2)))), "/", nil)
	if rw.Code != http.StatusOK || !strings.HasPrefix(rw.Body.String(), "223") {
		t.Fatalf("%d %q", rw.Code, rw.Body)
	}
	if runs := resourceRuns.Load() - before; runs != 2 {
		t.Errorf("%d runs, want 2", runs)
	}
	before = resourceRuns.Load()
	r := httptest.NewRequest(http.MethodPost, shardPath+"uiResourceTest.shard", nil)
	if a, err := renderShardAnswer(r, "uiResourceTest.shard", lookupShard("uiResourceTest.shard"), shardInput{instance: "1"}, ""); err != nil || string(a.html) != "2" {
		t.Fatalf("shard: %q %v", a.html, err)
	}
	if runs := resourceRuns.Load() - before; runs != 1 {
		t.Errorf("shard: %d runs, want 1", runs)
	}
}

// Scenarios of "Statuses of a page whose resource fails": a read ends the
// render at the Get, as ui.Redirect and ui.Fail do, at any depth, in the
// page function too; the order panic, redirect, chosen status, error.
func TestResourcePageStatuses(t *testing.T) {
	var after atomic.Int64
	counted := templ.ComponentFunc(func(context.Context, io.Writer) error { after.Add(1); return nil })
	page := func(how string) http.Handler {
		return pageOf(templ.Join(text("<p>"), readText(func(ctx context.Context) string { return resourceHow.Get(ctx, how) }), counted))
	}
	failures := recordFailures(t)
	for _, c := range []struct {
		how      string
		status   int
		location string
		logged   string // the text the failure told holds, "" for none
	}{
		{"fine", http.StatusOK, "", ""},
		{"redirect", http.StatusSeeOther, "/signin", ""},
		{"fail", http.StatusNotFound, "", ""},
		{"fail then redirect", http.StatusSeeOther, "/signin", ""},
		{"fail and error", http.StatusGone, "", ""},
		{"error", http.StatusInternalServerError, "", `ui: resource "uiResourceTest.how": store down`},
		{"bad status", http.StatusInternalServerError, "", "status 200 is not from 400 to 599"},
		{"panic", http.StatusInternalServerError, "", "secret resource panic"},
		{"redirect and panic", http.StatusInternalServerError, "", "after the redirect"},
	} {
		seen := len(failures())
		after.Store(0)
		rw := getPage(page(c.how), "/", nil)
		if rw.Code != c.status || rw.Header().Get("Location") != c.location {
			t.Errorf("%s: %d %q, want %d %q", c.how, rw.Code, rw.Header().Get("Location"), c.status, c.location)
		}
		if ran := after.Load(); (c.status == http.StatusOK) != (ran == 1) {
			t.Errorf("%s: the component after the read ran %d times", c.how, ran)
		}
		told := failures()[seen:]
		switch {
		case c.logged == "" && len(told) != 0:
			t.Errorf("%s: told %+v", c.how, told)
		case c.logged != "" && (len(told) != 1 || told[0].Kind != "page" || !strings.Contains(fmt.Sprint(told[0].Err), c.logged)):
			t.Errorf("%s: told %+v, want kind page with %q", c.how, told, c.logged)
		}
	}
	// A panic keeps its value and stack for the hook.
	seen := len(failures())
	getPage(page("panic"), "/", nil)
	if told := failures()[seen:]; len(told) != 1 || told[0].Panic != "secret resource panic" || told[0].Stack == "" {
		t.Errorf("panic told %+v", told)
	}
	// A navigation in place gets the redirect answer.
	rw := getPage(page("redirect"), "/", func(r *http.Request) { r.Header.Set(navigateHeader, "1") })
	if rw.Code != http.StatusNoContent || rw.Header().Get(redirectHeader) != "/signin" {
		t.Errorf("navigation: %d %v", rw.Code, rw.Header())
	}
	// A read in the page function stops it the same way.
	h := Page(func(r *http.Request) templ.Component { return text(resourceHow.Get(r.Context(), "redirect")) })
	if rw := getPage(h, "/", nil); rw.Code != http.StatusSeeOther || rw.Header().Get("Location") != "/signin" {
		t.Errorf("page function: %d %v", rw.Code, rw.Header())
	}
}

// A read that stopped stops again, without running, when a component
// swallowed the panic and read the same set again.
func TestResourceStopRemembered(t *testing.T) {
	ctx := NewContext(context.Background())
	before := resourceRuns.Load()
	for range 2 {
		func() {
			defer func() {
				if s, ok := recover().(stopRender); !ok || !contains(s.err, "store down") {
					t.Errorf("stop %v", s.err)
				}
			}()
			resourceHow.Get(ctx, "error")
		}()
	}
	if runs := resourceRuns.Load() - before; runs != 1 {
		t.Errorf("%d runs, want 1", runs)
	}
}

// A shard's render again that a resource stops answers as the shard's own
// redirect or failure.
func TestResourceStopsAShard(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, shardPath+"uiResourceTest.shardHow", nil)
	sh := lookupShard("uiResourceTest.shardHow")
	input := func(how string) shardInput {
		return shardInput{instance: "1", args: []shardArg{{value: reflect.ValueOf(how)}}}
	}
	if a, err := renderShardAnswer(r, "uiResourceTest.shardHow", sh, input("redirect"), ""); err != nil || a.redirect.Redirect != "/signin" {
		t.Errorf("redirect: %+v %v", a.redirect, err)
	}
	if _, err := renderShardAnswer(r, "uiResourceTest.shardHow", sh, input("fail"), ""); err != failStatus(http.StatusNotFound) {
		t.Errorf("fail: %v", err)
	}
	if _, err := renderShardAnswer(r, "uiResourceTest.shardHow", sh, input("error"), ""); !contains(err, "store down") {
		t.Errorf("error: %v", err)
	}
}

// resourceShardHow reads uiResourceTest.how in its function, for how.
var resourceShardHow = NewShard1("uiResourceTest.shardHow", func(how string) templ.Component {
	return readText(func(ctx context.Context) string { return resourceHow.Get(ctx, how) })
})

// Scenarios "A cookie inline" and the other writes: each fails the page
// with a 500 naming the resource, and the answer sends no cookie.
func TestResourceReadOnlyInline(t *testing.T) {
	failures := recordFailures(t)
	for what := range resourceWrites {
		seen := len(failures())
		rw := getPage(pageOf(readText(func(ctx context.Context) string { return resourceHow.Get(ctx, what) })), "/", nil)
		told := failures()[seen:]
		if rw.Code != http.StatusInternalServerError || len(rw.Result().Cookies()) != 0 ||
			len(told) != 1 || !strings.Contains(fmt.Sprint(told[0].Err), `resource "uiResourceTest.how" only reads`) {
			t.Errorf("%s: %d %v, told %+v", what, rw.Code, rw.Header(), told)
		}
	}
}

// Scenario "Path of the request": the page's request inline, the
// endpoint's on the wire; each sees the values of the chain that ran.
func TestResourceRequestSeen(t *testing.T) {
	path := readText(func(ctx context.Context) string { return resourceHow.Get(ctx, "path") })
	if rw := getPage(pageOf(path), "/posts?page=2", nil); rw.Body.String() != "/posts" {
		t.Errorf("inline: %q", rw.Body)
	}
	if rw := postResource("uiResourceTest.how", `[["path"]]`, nil); rw.Body.String() != `[["t","`+resourcePath+`uiResourceTest.how"]]` {
		t.Errorf("endpoint: %q", rw.Body)
	}
	value := readText(func(ctx context.Context) string { return resourceHow.Get(ctx, "value") })
	m := &link.Middleware{Package: "test page", Own: []func(http.Handler) http.Handler{markResource}}
	if rw := getPage(behind(m, pageOf(value)), "/", nil); rw.Body.String() != "marked" {
		t.Errorf("inline behind the page's chain: %q", rw.Body)
	}
	withResourceChain(t, "uiResourceTest.how", markResource)
	if rw := postResource("uiResourceTest.how", `[["value"]]`, nil); rw.Body.String() != `[["t","marked"]]` {
		t.Errorf("endpoint behind the resource's chain: %q", rw.Body)
	}
}

// Scenarios "Chain of the page" and "Another guarded package": a read runs
// only where the resource's chain ran, as the start of the page's.
func TestResourcePlacement(t *testing.T) {
	read := pageOf(readText(func(ctx context.Context) string { return fmt.Sprint(len(resourceRows.Get(ctx, 1))) }))
	m := withResourceChain(t, "uiResourceTest.rows", passOn)
	failures := recordFailures(t)
	for _, c := range []struct {
		name   string
		h      http.Handler
		status int
	}{
		{"the resource's chain", behind(m, read), http.StatusOK},
		{"a chain that starts with it", behind(&link.Middleware{Parent: m, Package: "test child", Own: []func(http.Handler) http.Handler{markResource}}, read), http.StatusOK},
		{"no chain", read, http.StatusInternalServerError},
		{"another chain", behind(&link.Middleware{Package: "test other", Own: []func(http.Handler) http.Handler{markResource}}, read), http.StatusInternalServerError},
	} {
		seen := len(failures())
		rw := getPage(c.h, "/", nil)
		if rw.Code != c.status {
			t.Errorf("%s: %d, want %d", c.name, rw.Code, c.status)
		}
		if told := failures()[seen:]; c.status != http.StatusOK && (len(told) != 1 ||
			!strings.Contains(fmt.Sprint(told[0].Err), `resource "uiResourceTest.rows" is behind the middleware of test uiResourceTest.rows, which did not run for this request: read it on a page`)) {
			t.Errorf("%s: told %+v", c.name, told)
		}
	}
}

// An argument that is not UTF-8 (?q=%ff passed on) fails the read as the
// endpoint refuses it: the page answers 400, unlogged, and the function
// does not run.
func TestResourceArgumentNotUTF8(t *testing.T) {
	failures := recordFailures(t)
	before := resourceRuns.Load()
	h := Page(func(r *http.Request) templ.Component {
		return text(resourceHow.Get(r.Context(), r.URL.Query().Get("q")))
	})
	if rw := getPage(h, "/?q=%ff", nil); rw.Code != http.StatusBadRequest {
		t.Errorf("%d %q", rw.Code, rw.Body)
	}
	if runs := resourceRuns.Load() - before; runs != 0 || len(failures()) != 0 {
		t.Errorf("%d runs, told %+v", runs, failures())
	}
	// One warning for the author, naming the resource and the argument's
	// position, never the value.
	var logs strings.Builder
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	getPage(h, "/?q=a%ffsecret", nil)
	if got := logs.String(); strings.Count(got, "level=WARN") != 1 || !strings.Contains(got, "uiResourceTest.how") ||
		!strings.Contains(got, "argument 1") || strings.Contains(got, "secret") {
		t.Errorf("log %q", got)
	}
}
