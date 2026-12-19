package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// How often a directory's middleware runs in one HTTP request: the tests
// of docs/middlewareruns.md, "How often a middleware runs". A root directory
// holds the resource uiRunsTest.root, the procedure and the form; its
// directories a and b hold uiRunsTest.a, uiRunsTest.a2 and uiRunsTest.b;
// the page /posts/{id} is in a directory pages under the root. Only the
// root has middleware.

// runsIdentityKey holds, in the context a root middleware of these tests
// hands on, the identity it found.
type runsIdentityKey struct{}

// runsIdentity returns the identity in ctx, "" for none.
func runsIdentity(ctx context.Context) string {
	id, _ := ctx.Value(runsIdentityKey{}).(string)
	return id
}

// runsRead is the function of the resources of these tests: the identity
// the chain handed on.
func runsRead(cx *Cx, n int) (string, error) { return runsIdentity(cx), nil }

var (
	runsRoot = NewResource1("uiRunsTest.root", runsRead)
	_        = NewResource1("uiRunsTest.a", runsRead)
	_        = NewResource1("uiRunsTest.a2", runsRead)
	_        = NewResource1("uiRunsTest.b", runsRead)
	// The live resources of a live connection, with an audience: the
	// identity.
	_ = NewResource0("uiRunsTest.live", func(cx *Cx) (int, error) { return 1, nil }, Live(Audience(runsIdentity)))
	_ = NewResource0("uiRunsTest.liveA", func(cx *Cx) (int, error) { return 1, nil }, Live(Audience(runsIdentity)))

	// A procedure and a form that refresh uiRunsTest.root.
	_ = NewProc0("uiRunsTest.add", func(cx *Cx) int { cx.Refresh(runsRoot); return 1 }, Refreshes(runsRoot))
	_ = NewForm("uiRunsTest.save", func(cx *Cx, in struct{ X string }) error {
		cx.Stay()
		cx.Refresh(runsRoot)
		return nil
	}, Refreshes(runsRoot))
)

// runsTree is the directories of these tests, the root's middleware given.
type runsTree struct{ root, pages, a, b *link.Middleware }

// newRunsTree returns the directories with mw as the root's middleware and
// places the resources, the procedure and the live resources in them for
// the rest of the test.
func newRunsTree(t *testing.T, mw ...func(http.Handler) http.Handler) runsTree {
	root := &link.Middleware{Package: "test runs", Own: mw}
	tree := runsTree{
		root:  root,
		pages: &link.Middleware{Parent: root, Package: "test runs/pages"},
		a:     &link.Middleware{Parent: root, Package: "test runs/a"},
		b:     &link.Middleware{Parent: root, Package: "test runs/b"},
	}
	for name, m := range map[string]*link.Middleware{
		"uiRunsTest.root": root, "uiRunsTest.a": tree.a, "uiRunsTest.a2": tree.a, "uiRunsTest.b": tree.b,
		"uiRunsTest.live": root, "uiRunsTest.liveA": tree.a,
	} {
		withLink(t, resourceEndpoint.key, name, m)
	}
	withLink(t, procEndpoint.key, "uiRunsTest.add", root)
	return tree
}

// withLink places the item name of kind behind m for the rest of the test.
func withLink(t *testing.T, kind, name string, m *link.Middleware) {
	t.Helper()
	guards.Lock()
	defer guards.Unlock()
	it := item{kind, name}
	old := guards.items[it]
	guards.items[it] = &origin{chain: m}
	t.Cleanup(func() {
		guards.Lock()
		defer guards.Unlock()
		guards.items[it] = old
	})
}

// runsLog records what each run of a middleware of these tests saw.
type runsLog struct {
	mu   sync.Mutex
	runs []string
}

func (l *runsLog) add(line string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.runs = append(l.runs, line)
}

// take returns the runs so far and forgets them.
func (l *runsLog) take() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	runs := l.runs
	l.runs = nil
	return runs
}

// tokenOf returns the value of the request's cookie token as it arrived,
// "-" for none.
func tokenOf(r *http.Request) string {
	if c, err := r.Cookie("token"); err == nil {
		return c.Value
	}
	return "-"
}

// counting returns a middleware that adds, for each run, the method, path
// and token cookie of its request to l, and hands on the identity "u".
func counting(l *runsLog) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			l.add(r.Method + " " + r.URL.Path + " " + tokenOf(r))
			next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), runsIdentityKey{}, "u")))
		})
	}
}

// withToken sends the cookie token=old.
func withToken(r *http.Request) { r.AddCookie(&http.Cookie{Name: "token", Value: "old"}) }

// runsRead1 is a read of the resource name, [NAME, ["1"]].
func runsRead1(name string) string { return `["` + name + `",["1"]]` }

// The rule: a root middleware runs once for the request's own chain (the
// page's, the endpoint's, the procedure's), then once more for each
// resource a page data request, a view navigation or a mutation's answer
// reads, behind that resource's chain, whatever the number of reads of the
// resource and whether resources share a directory; at a live connection,
// once for each live item listed. Every run gets the request as it
// arrived: its cookies, the method POST, and the path of the page or, for
// a resource's run, of the resource's endpoint.
func TestMiddlewareRunsPerRequest(t *testing.T) {
	var log runsLog
	tree := newRunsTree(t, counting(&log))
	page := "/posts/3"
	res := func(name string) string { return "POST " + resourcePath + name + " old" }
	data := func(reads ...string) func(t *testing.T) *httptest.ResponseRecorder {
		return func(t *testing.T) *httptest.ResponseRecorder {
			return postData(dataHandler(t, tree.pages), page, "["+strings.Join(reads, ",")+"]", withToken)
		}
	}
	for _, c := range []struct {
		name string
		do   func(t *testing.T) *httptest.ResponseRecorder
		want []string
	}{
		{"page GET", func(t *testing.T) *httptest.ResponseRecorder {
			return getPage(dataHandler(t, tree.pages), page, withToken)
		}, []string{"GET " + page + " old"}},
		{"resource endpoint", func(*testing.T) *httptest.ResponseRecorder {
			return postResource("uiRunsTest.root", `[["1"]]`, withToken)
		}, []string{res("uiRunsTest.root")}},
		{"page data, one read", data(runsRead1("uiRunsTest.root")),
			[]string{"POST " + page + " old", res("uiRunsTest.root")}},
		{"page data, two reads of one resource", data(runsRead1("uiRunsTest.root"), `["uiRunsTest.root",["2"]]`),
			[]string{"POST " + page + " old", res("uiRunsTest.root")}},
		{"page data, two resources of one directory", data(runsRead1("uiRunsTest.a"), runsRead1("uiRunsTest.a2")),
			[]string{"POST " + page + " old", res("uiRunsTest.a"), res("uiRunsTest.a2")}},
		{"page data, resources of two directories", data(runsRead1("uiRunsTest.a"), runsRead1("uiRunsTest.b"), runsRead1("uiRunsTest.root")),
			[]string{"POST " + page + " old", res("uiRunsTest.a"), res("uiRunsTest.b"), res("uiRunsTest.root")}},
		{"view navigation", func(t *testing.T) *httptest.ResponseRecorder {
			vh := viewNavHandler(t, tree.pages)
			_, frame := navigation(vh, page, withToken)
			log.take()
			rw := postView(vh, page, "["+runsRead1("uiRunsTest.root")+"]", frame, "", withToken)
			if rw.Header().Get(viewHeader) != "1" {
				t.Errorf("no view navigation: %d %v", rw.Code, rw.Header())
			}
			return rw
		}, []string{"POST " + page + " old", res("uiRunsTest.root")}},
		{"procedure with a riding resource", func(*testing.T) *httptest.ResponseRecorder {
			return postCallTo(Assets(), "uiRunsTest.add", rideBody(`[]`, runsRead1("uiRunsTest.root")), withToken)
		}, []string{"POST " + callPath + "uiRunsTest.add old", res("uiRunsTest.root")}},
		{"form post with a riding resource", func(t *testing.T) *httptest.ResponseRecorder {
			rw := submit(dataHandler(t, tree.pages), page+"?_form=uiRunsTest.save", "X=1&"+resourcesValue(runsRead1("uiRunsTest.root")), true, withToken)
			if rw.Header().Get(stayHeader) != "1" {
				t.Errorf("no stay answer: %d %v %q", rw.Code, rw.Header(), rw.Body)
			}
			return rw
		}, []string{"POST " + page + " old", res("uiRunsTest.root")}},
	} {
		log.take()
		rw := c.do(t)
		if rw.Code != http.StatusOK {
			t.Errorf("%s: %d %q", c.name, rw.Code, rw.Body)
		}
		if got := log.take(); !slices.Equal(got, c.want) {
			t.Errorf("%s: runs\n%q\nwant\n%q", c.name, got, c.want)
		}
	}
	// A live connection: no chain of its own, once per live item listed,
	// at the item's path with an empty body.
	server := liveServer(t)
	conn := connect(t, server, resourcesBody(-1, "u", "uiRunsTest.live", "uiRunsTest.liveA"), withToken)
	if line := conn.next(t, 5*time.Second); !strings.HasPrefix(line, `["open"`) {
		t.Fatalf("open frame %s", line)
	}
	if got, want := log.take(), []string{res("uiRunsTest.live"), res("uiRunsTest.liveA")}; !slices.Equal(got, want) {
		t.Errorf("live connection: runs\n%q\nwant\n%q", got, want)
	}
}

// stating returns a middleware that adds, for each run, what it sees of
// the earlier runs of the request to l: the request's record (the same
// one as the first run's or another), the cookie seen as ui.Cookie reads
// it and as the request carried it, the session; then the first run of a
// request (no cookie seen set) sets the cookie seen and starts a session.
func stating(l *runsLog) func(http.Handler) http.Handler {
	var first *render.Request
	var started string
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			rec := render.RequestFrom(ctx)
			raw := "-"
			if c, err := r.Cookie(wireName(rec.PlainCookies(), "seen")); err == nil {
				raw = c.Value
			}
			set := Cookie(ctx, "seen")
			if set == "" {
				first = rec
				SetCookie(ctx, "seen", "1", time.Hour)
				started = StartSession(ctx, time.Hour)
				l.add("first")
			} else {
				same := map[bool]string{true: "same", false: "other"}
				l.add("record " + same[rec == first] + ", seen " + set + ", carried " + raw + ", session " + same[Session(ctx) == started])
			}
			next.ServeHTTP(rw, r)
		})
	}
}

// What a later run of one request sees of an earlier one: the same
// request record, so the cookies the earlier run set (ui.Cookie) and the
// session it started (ui.Session), while the request's own cookies
// (r.Cookie) stay as they arrived; a live connection's checks too.
func TestMiddlewareRunsShareTheRecord(t *testing.T) {
	var log runsLog
	tree := newRunsTree(t, stating(&log))
	later := "record same, seen 1, carried -, session same"
	for _, c := range []struct {
		name string
		do   func(t *testing.T) *httptest.ResponseRecorder
		want []string
	}{
		{"page data", func(t *testing.T) *httptest.ResponseRecorder {
			return postData(dataHandler(t, tree.pages), "/posts/3", "["+runsRead1("uiRunsTest.a")+","+runsRead1("uiRunsTest.b")+"]", nil)
		}, []string{"first", later, later}},
		{"procedure with a riding resource", func(*testing.T) *httptest.ResponseRecorder {
			return postCallTo(Assets(), "uiRunsTest.add", rideBody(`[]`, runsRead1("uiRunsTest.root")), nil)
		}, []string{"first", later}},
		{"form post with a riding resource", func(t *testing.T) *httptest.ResponseRecorder {
			return submit(dataHandler(t, tree.pages), "/posts/3?_form=uiRunsTest.save", "X=1&"+resourcesValue(runsRead1("uiRunsTest.root")), true, nil)
		}, []string{"first", later}},
	} {
		log.take()
		rw := c.do(t)
		if rw.Code != http.StatusOK {
			t.Errorf("%s: %d %q", c.name, rw.Code, rw.Body)
		}
		if got := log.take(); !slices.Equal(got, c.want) {
			t.Errorf("%s: runs\n%q\nwant\n%q", c.name, got, c.want)
		}
	}
	server := liveServer(t)
	conn := connect(t, server, resourcesBody(-1, "", "uiRunsTest.live", "uiRunsTest.liveA"), nil)
	if line := conn.next(t, 5*time.Second); !strings.HasPrefix(line, `["open"`) {
		t.Fatalf("open frame %s", line)
	}
	if got, want := log.take(), []string{"first", later}; !slices.Equal(got, want) {
		t.Errorf("live connection: runs %q, want %q", got, want)
	}
}
