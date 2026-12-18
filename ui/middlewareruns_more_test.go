package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// The gaps of middlewareruns_test.go: a page whose render reads a resource,
// a HEAD, the keys of OncePerRequest, and the failed render.

// readingPage serves GET and HEAD of /posts/{id} behind m, a page whose
// render reads uiRunsTest.root (the identity the chain handed on) and
// writes it, as a route tree's handler does.
func readingPage(m *link.Middleware) http.Handler {
	page := behind(m, Page(func(*http.Request) templ.Component {
		return readText(func(ctx context.Context) string { return "<p>" + runsRoot.Get(ctx, 1) + "</p>" })
	}))
	mux := http.NewServeMux()
	mux.Handle("GET /posts/{id}", page)
	mux.Handle("HEAD /posts/{id}", page)
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// A page's GET whose render reads a resource is one run of the root
// middleware: the read of a render does not pass the resource's chain
// again. A HEAD is one run too, answered as the GET is, with the header
// lines and no body (net/http drops it).
func TestMiddlewareRunsPageRenderReadsAResource(t *testing.T) {
	var log runsLog
	tree := newRunsTree(t, counting(&log))
	server := httptest.NewServer(readingPage(tree.pages))
	t.Cleanup(server.Close)
	do := func(method string) (*http.Response, string) {
		r, _ := http.NewRequest(method, server.URL+"/posts/3", nil)
		withToken(r)
		res, err := server.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		return res, string(body)
	}
	get, getBody := do(http.MethodGet)
	if got, want := log.take(), []string{"GET /posts/3 old"}; !slices.Equal(got, want) {
		t.Errorf("GET: runs %q, want %q", got, want)
	}
	if get.StatusCode != http.StatusOK || !strings.Contains(getBody, "<p>u</p>") {
		t.Errorf("GET: %d %q, want the page that read the identity u", get.StatusCode, getBody)
	}
	head, headBody := do(http.MethodHead)
	if got, want := log.take(), []string{"HEAD /posts/3 old"}; !slices.Equal(got, want) {
		t.Errorf("HEAD: runs %q, want %q", got, want)
	}
	if head.StatusCode != http.StatusOK || headBody != "" {
		t.Errorf("HEAD: %d body %q, want 200 and none", head.StatusCode, headBody)
	}
	for _, name := range []string{"Content-Type", "Cache-Control", pageHeader} {
		if head.Header.Get(name) != get.Header.Get(name) || get.Header.Get(name) == "" {
			t.Errorf("HEAD %s %q, GET %q", name, head.Header.Get(name), get.Header.Get(name))
		}
	}
}

// A connect that lists a live shard, a live resource and a server event
// runs the root middleware once for each item, at the item's own path, as
// the listing of a live resource alone does.
func TestMiddlewareRunsLiveConnectShardAndEvent(t *testing.T) {
	setDev(t, false)
	var log runsLog
	tree := cookieTree(t, counting(&log))
	withLink(t, eventKey, "uiEventTest:public", tree.root)
	conn := connect(t, liveServer(t), `{"shards":{"uiLiveCookieTest.one":0,"uiLiveCookieTest.two":0},"resources":{"uiRunsTest.live":0},"events":["uiEventTest:public"]}`, withToken)
	if line := conn.next(t, 5*time.Second); !strings.HasPrefix(line, `["open"`) {
		t.Fatalf("open frame %s", line)
	}
	got := log.take()
	slices.Sort(got)
	want := []string{
		"POST " + eventPath + "uiEventTest:public old",
		"POST " + resourcePath + "uiRunsTest.live old",
		"POST " + shardPath + "uiLiveCookieTest.one old",
		"POST " + shardPath + "uiLiveCookieTest.two old",
	}
	if !slices.Equal(got, want) {
		t.Errorf("runs\n%q\nwant\n%q", got, want)
	}
}

// identifying returns a middleware that hands on the identity id in the
// context, whatever an earlier run handed on.
func identifying(id string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), runsIdentityKey{}, id)))
		})
	}
}

// The resources of the test below, each showing the identity the chain of
// its run handed on; the procedure refreshes them all.
var (
	gapsRoot  = NewResource1("uiRunsGaps.root", runsRead)
	gapsPages = NewResource1("uiRunsGaps.pages", runsRead)
	gapsMore  = NewResource1("uiRunsGaps.more", runsRead)
	_         = NewProc0("uiRunsGaps.add", func(cx *Cx) int {
		cx.Refresh(gapsRoot, gapsPages, gapsMore)
		return 1
	}, Refreshes(gapsRoot, gapsPages, gapsMore))
)

// What one resource's chain puts in the context stays with that resource's
// run: the next resource of the batch (a page data request, the riders of
// a mutation's answer) gets the context of its own chain, not the earlier
// one's. A page may read only resources behind a start of its own chain,
// so the page's directory holds two resources and the root one: the
// identity of the root's run is the root middleware's, wherever it stands
// in the batch.
func TestMiddlewareRunsContextValueStaysWithItsRun(t *testing.T) {
	var log runsLog
	tree := newRunsTree(t, counting(&log))
	tree.pages.Own = []func(http.Handler) http.Handler{identifying("fromPages")}
	for name, m := range map[string]*link.Middleware{"uiRunsGaps.root": tree.root, "uiRunsGaps.pages": tree.pages, "uiRunsGaps.more": tree.pages} {
		withLink(t, resourceEndpoint.key, name, m)
	}
	withLink(t, procEndpoint.key, "uiRunsGaps.add", tree.root)
	read := func(name string) string { return runsRead1("uiRunsGaps." + name) }
	for _, c := range []struct {
		name  string
		reads []string
		want  string
	}{
		{"pages, root, more", []string{read("pages"), read("root"), read("more")}, `[["t","fromPages"],["t","u"],["t","fromPages"]]`},
		{"root, pages", []string{read("root"), read("pages")}, `[["t","u"],["t","fromPages"]]`},
	} {
		rw := postData(dataHandler(t, tree.pages), "/posts/3", "["+strings.Join(c.reads, ",")+"]", nil)
		if got := rw.Body.String(); rw.Code != http.StatusOK || got != c.want {
			t.Errorf("page data %s: %d %s, want %s", c.name, rw.Code, got, c.want)
		}
		rw = postCallTo(Assets(), "uiRunsGaps.add", rideBody(`[]`, c.reads...), nil)
		if _, items, _ := rideAnswer(t, rw); "["+strings.Join(items, ",")+"]" != c.want {
			t.Errorf("riders %s: %s, want %s", c.name, rw.Body, c.want)
		}
	}
}

// onceNested is a key of the tests of a call of OncePerRequest from inside
// its own fn.
type (
	onceNested struct{}
	onceInside struct{}
)

// fn may call OncePerRequest for another key: it works, and each key keeps
// its own value.
func TestOncePerRequestOtherKeyInsideFn(t *testing.T) {
	serveRecorded(localRequest("GET", "/"), func(_ http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		outer := OncePerRequest(ctx, onceNested{}, func() string {
			return "outer " + OncePerRequest(ctx, onceInside{}, func() string { return "inner" })
		})
		if outer != "outer inner" || OncePerRequest(ctx, onceInside{}, func() string { return "again" }) != "inner" {
			t.Errorf("outer %q", outer)
		}
	})
}

// A page render that fails (a component panics) after the middleware set
// cookies, one inside OncePerRequest and one straight, answers 500 with
// the kept one only: it belongs to a value no later run sets again, the
// straight one is dropped as any of a failed answer; the same page that
// renders sends both, the kept one once.
func TestMiddlewareRunsFailedRenderCookies(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	var calls int
	mw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			OncePerRequest(ctx, onceNested{}, func() int {
				calls++
				SetCookie(ctx, "kept", "1", time.Hour)
				return 1
			})
			SetCookie(ctx, "direct", "1", time.Hour)
			next.ServeHTTP(rw, r)
		})
	}
	for _, c := range []struct {
		name   string
		render func(ctx context.Context) string
		status int
		want   []string
	}{
		{"renders", func(context.Context) string { return "<p>ok</p>" }, http.StatusOK, []string{
			"__Host-kept=1; Path=/; Max-Age=3600; HttpOnly; Secure; SameSite=Lax",
			"__Host-direct=1; Path=/; Max-Age=3600; HttpOnly; Secure; SameSite=Lax",
		}},
		{"panics", func(context.Context) string { panic("component broke") }, http.StatusInternalServerError, []string{
			"__Host-kept=1; Path=/; Max-Age=3600; HttpOnly; Secure; SameSite=Lax",
		}},
	} {
		calls = 0
		m := &link.Middleware{Package: "test failed render", Own: []func(http.Handler) http.Handler{mw}}
		page := behind(m, Page(func(*http.Request) templ.Component { return readText(c.render) }))
		rw := serveRecorded(localRequest("GET", "/posts/3"), page.ServeHTTP)
		if got := setCookies(rw); rw.Code != c.status || !slices.Equal(got, c.want) || calls != 1 {
			t.Errorf("%s: %d, Set-Cookie %q, calls %d; want %d, %q, 1", c.name, rw.Code, got, calls, c.status, c.want)
		}
	}
}
