package ui_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/internal/mwtest"
	"github.com/yspoof/templstack/ui/internal/mwtest/admin"
	"github.com/yspoof/templstack/ui/internal/mwtest/late"
	_ "github.com/yspoof/templstack/ui/internal/mwtest/late/caller" // for its procedure
	_ "github.com/yspoof/templstack/ui/internal/mwtest/open"        // for its shard
	"github.com/yspoof/templstack/ui/internal/mwtest/shared"
)

const mwPkg = "github.com/yspoof/templstack/ui/internal/mwtest"

// What the tests create after the chains were registered exists once in
// the test binary, whatever the order and the count of the tests' runs
// (-count=2 -shuffle=on): a name is created once in a program.
var (
	// lateProcedure is mw.admin.late, created after the chain of admin.
	lateProcedure = sync.OnceValue(admin.Late)
	// twoChainsPanic is what creating mw.admin.twochains panicked with.
	twoChainsPanic = sync.OnceValue(func() any { return recovered(admin.TwoChains) })
	// lateChainPanic is what registering the chain of late panicked with,
	// after the chain of late/caller.
	lateChainPanic = sync.OnceValue(func() any {
		gen.Chain(nil, mwPkg+"/late/caller", logRequests)
		return recovered(func() { gen.Chain(nil, mwPkg+"/late", requireUser) })
	})
)

// recovered runs f and returns what it panicked with, nil for no panic.
func recovered(f func()) (v any) {
	defer func() { v = recover() }()
	f()
	return nil
}

// orderRuns counts the runs of TestChainOrder.
var orderRuns atomic.Int64

// middlewareRuns counts the runs of requireUser.
var middlewareRuns atomic.Int64

// requireUser stands for a sign-in check. It reads the user from the
// header X-User: none is redirected to /signin, "forbidden" gets 403, "evil"
// is redirected to a destination the rule refuses, "refused" gets a page
// that places the guarded shard admin.Stats, as a "not allowed" page in the
// directory's layout would, any other name is handed on in the request's
// context.
func requireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		middlewareRuns.Add(1)
		switch u := r.Header.Get("X-User"); u {
		case "":
			http.Redirect(w, r, "/signin", http.StatusSeeOther)
		case "forbidden":
			http.Error(w, "forbidden", http.StatusForbidden)
		case "refused":
			ui.Page(func(*http.Request) templ.Component { return admin.Stats.Component() }).ServeHTTP(w, r)
		case "evil":
			http.Redirect(w, r, "//evil.example", http.StatusSeeOther)
		default:
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), mwtest.UserKey{}, u)))
		}
	})
}

// logRequests stands for the middleware of another directory.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("X-Log", "1")
		next.ServeHTTP(w, r)
	})
}

// The chains of the fixture tree, as a generated handler registers them:
// after the fixtures' initialization created their procedures and shards.
var (
	adminChain  = gen.Chain(nil, mwPkg+"/admin", requireUser)
	usersChain  = gen.Chain(adminChain, mwPkg+"/admin/users")
	publicChain = gen.Chain(nil, mwPkg+"/public", logRequests)
)

// post sends body to path through h with the headers of the browser
// runtime and the user, if any.
func post(h http.Handler, path, body, user string, edit func(*http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if user != "" {
		r.Header.Set("X-User", user)
	}
	if edit != nil {
		edit(r)
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	return rw
}

func call(name, user string) *httptest.ResponseRecorder {
	return post(assets, "/_templstack/call/"+name, "[]", user, nil)
}

const shardBody = `{"instance": "1", "args": [], "signals": {}}`

func shardRequest(name, user string) *httptest.ResponseRecorder {
	return post(assets, "/_templstack/shard/"+name, shardBody, user, nil)
}

// wantRedirectAnswer checks the 204 answer of a call or shard request.
func wantRedirectAnswer(t *testing.T, what string, rw *httptest.ResponseRecorder, to string) {
	t.Helper()
	h := rw.Header()
	if rw.Code != http.StatusNoContent || rw.Body.Len() != 0 || h.Get("X-Templstack-Redirect") != to || h.Get("Cache-Control") != "no-store" ||
		h.Get("Location") != "" || h.Get("Content-Type") != "" {
		t.Errorf("%s: %d %q %v; want 204 to %q", what, rw.Code, rw.Body, h, to)
	}
}

var (
	assets  = ui.Assets()
	handled = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("handled")) })
)

func TestChainOrder(t *testing.T) {
	var order []string
	mark := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				next.ServeHTTP(w, r)
			})
		}
	}
	a, b, c := mark("a"), mark("b"), mark("c")
	// A package path of this run's own: a chain registered again with the
	// same functions is the chain of the first run, whose closures write to
	// that run's order (-count=2).
	root := "example.com/order" + strconv.Itoa(int(orderRuns.Add(1))) + "/a"
	outer := gen.Chain(nil, root, a)
	middle := gen.Chain(outer, root+"/b", b)
	inner := gen.Chain(middle, root+"/b/c", c)
	gen.Behind(inner, handled).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if strings.Join(order, " ") != "a b c" {
		t.Errorf("order %v, want a b c", order)
	}
	rw := httptest.NewRecorder()
	gen.Behind(nil, handled).ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "/", nil))
	if rw.Body.String() != "handled" {
		t.Errorf("nil chain: %q", rw.Body)
	}
	// The same package with the same middleware is one chain; with other
	// middleware it panics. Middleware compare as functions, and the
	// closures of mark share theirs, so the other one is a declared
	// function, as the generated handler passes.
	if again := gen.Chain(nil, root, a); again != outer {
		t.Error("the same chain registered again is another chain")
	}
	defer func() {
		if v := recover(); v == nil || !strings.Contains(v.(string), root+" is registered twice") {
			t.Errorf("panic %v", v)
		}
	}()
	gen.Chain(nil, root, logRequests)
}

func TestProceduresBehindMiddleware(t *testing.T) {
	// Created directly, through a wrapper outside the tree, from a function
	// literal, a generic function, with a built name, through a package of
	// the same chain, and after the chain was registered.
	lateProcedure()
	for _, name := range []string{"mw.admin.direct", "mw.admin.wrapped", "mw.admin.literal", "mw.admin.generic", "mw.admin.built", "mw.admin.both", "mw.admin.late"} {
		wantRedirectAnswer(t, name+" signed out", call(name, ""), "/signin")
		if rw := call(name, "ana"); rw.Code != http.StatusOK {
			t.Errorf("%s signed in: %d %q", name, rw.Code, rw.Body)
		}
	}
	// The values of the middleware reach the procedure.
	if rw := call("mw.admin.direct", "ana"); !strings.Contains(rw.Body.String(), `"ana"`) {
		t.Errorf("user in the procedure: %q", rw.Body)
	}
	// Outside the tree: no middleware.
	before := middlewareRuns.Load()
	if rw := call("mw.shared.public", ""); rw.Code != http.StatusOK || middlewareRuns.Load() != before {
		t.Errorf("public procedure: %d %q", rw.Code, rw.Body)
	}
	// A second mount of the browser files runs the chain too.
	mux := http.NewServeMux()
	mux.Handle("/_templstack/", ui.Assets())
	wantRedirectAnswer(t, "second mount", post(mux, "/_templstack/call/mw.admin.direct", "[]", "", nil), "/signin")
}

func TestCallChecksBeforeMiddleware(t *testing.T) {
	before := middlewareRuns.Load()
	for what, edit := range map[string]func(*http.Request){
		"cross-site":   func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") },
		"no header":    func(r *http.Request) { r.Header.Del("X-Templstack-Request") },
		"other method": func(r *http.Request) { r.Method = http.MethodPut },
		"not JSON":     func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") },
		"cross-origin": func(r *http.Request) { r.Header.Del("Sec-Fetch-Site"); r.Header.Set("Origin", "https://evil.example") },
		"unknown name": func(r *http.Request) { r.URL.Path = "/_templstack/call/mw.admin.nothing" },
		"shard forged": func(r *http.Request) {
			r.URL.Path = "/_templstack/shard/mw.admin.stats"
			r.Header.Del("X-Templstack-Request")
		},
		"shard sideways": func(r *http.Request) {
			r.URL.Path = "/_templstack/shard/mw.admin.stats"
			r.Header.Set("Sec-Fetch-Site", "cross-site")
		},
		// A page of another build (add-build-check): 412 before the chain.
		"stale call": func(r *http.Request) { r.Header.Set("X-Templstack-Page", "000000000000000000000000") },
		"stale shard": func(r *http.Request) {
			r.URL.Path = "/_templstack/shard/mw.admin.stats"
			r.Header.Set("X-Templstack-Page", "000000000000000000000000")
		},
	} {
		if rw := post(assets, "/_templstack/call/mw.admin.direct", "[]", "", edit); rw.Code < 400 {
			t.Errorf("%s: %d", what, rw.Code)
		}
	}
	if middlewareRuns.Load() != before {
		t.Errorf("the middleware ran %d times for refused requests", middlewareRuns.Load()-before)
	}
	// A refusal comes before the body: a body that does not decode gets the
	// middleware's answer, not 400.
	wantRedirectAnswer(t, "refused call", post(assets, "/_templstack/call/mw.admin.decoded", "not json", "", nil), "/signin")
	wantRedirectAnswer(t, "refused shard", post(assets, "/_templstack/shard/mw.admin.stats", "not json", "", nil), "/signin")
	if rw := post(assets, "/_templstack/call/mw.admin.decoded", "not json", "ana", nil); rw.Code != http.StatusBadRequest {
		t.Errorf("passed call with a bad body: %d", rw.Code)
	}
}

func TestMiddlewareRefusals(t *testing.T) {
	// Another refusal passes unchanged: a failed call or shard request.
	for _, rw := range []*httptest.ResponseRecorder{call("mw.admin.direct", "forbidden"), shardRequest("mw.admin.stats", "forbidden")} {
		if rw.Code != http.StatusForbidden || rw.Header().Get("X-Templstack-Redirect") != "" || !strings.Contains(rw.Body.String(), "forbidden") {
			t.Errorf("forbidden: %d %v %q", rw.Code, rw.Header(), rw.Body)
		}
	}
	// A destination the rule refuses is a 500 without it, logged.
	log := captureLog(t)
	for _, rw := range []*httptest.ResponseRecorder{call("mw.admin.direct", "evil"), shardRequest("mw.admin.stats", "evil")} {
		if rw.Code != http.StatusInternalServerError || strings.Contains(rw.Body.String(), "evil") || rw.Header().Get("Location") != "" {
			t.Errorf("refused destination: %d %v %q", rw.Code, rw.Header(), rw.Body)
		}
	}
	if !strings.Contains(log.String(), "//evil.example") {
		t.Errorf("log %q does not name the destination", log)
	}
}

func TestShardsBehindMiddleware(t *testing.T) {
	wantRedirectAnswer(t, "signed out", shardRequest("mw.admin.stats", ""), "/signin")
	if rw := shardRequest("mw.admin.stats", "ana"); rw.Code != http.StatusOK || rw.Body.String() != "stats of ana" {
		t.Errorf("signed in: %d %q", rw.Code, rw.Body)
	}
	// A shard placed in a shard request whose middleware ran renders.
	if rw := shardRequest("mw.admin.outer", "ana"); rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "stats of ana") {
		t.Errorf("nested: %d %q", rw.Code, rw.Body)
	}
	if rw := shardRequest("mw.shared.open", ""); rw.Code != http.StatusOK || rw.Body.String() != "open" {
		t.Errorf("outside the tree: %d %q", rw.Code, rw.Body)
	}
}

func TestTwoChains(t *testing.T) {
	v, _ := twoChainsPanic().(string)
	for _, want := range []string{`"mw.admin.twochains"`, mwPkg + "/public", mwPkg + "/admin", "at package level"} {
		if !strings.Contains(v, want) {
			t.Errorf("panic %q does not name %s", v, want)
		}
	}
	// Had the panic been recovered, the procedure is refused.
	captureLog(t)
	if rw := call("mw.admin.twochains", "ana"); rw.Code != http.StatusInternalServerError {
		t.Errorf("procedure of two chains: %d %q", rw.Code, rw.Body)
	}
}

// A chain whose registration finds a procedure of two chains panics after
// it resolved every procedure of its package: none is left public.
func TestTwoChainsWhenRegistering(t *testing.T) {
	v, _ := lateChainPanic().(string)
	for _, want := range []string{`"mw.late.both"`, mwPkg + "/late/caller", mwPkg + "/late"} {
		if !strings.Contains(v, want) {
			t.Errorf("panic %q does not name %s", v, want)
		}
	}
	for i := range late.Own {
		wantRedirectAnswer(t, "own procedure "+strconv.Itoa(i), call("mw.late.own"+strconv.Itoa(i), ""), "/signin")
	}
	captureLog(t)
	if rw := call("mw.late.both", "ana"); rw.Code != http.StatusInternalServerError {
		t.Errorf("procedure of two chains: %d %q", rw.Code, rw.Body)
	}
}

// earlyHints sends 103 Early Hints before the middleware after it decides.
func earlyHints(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Link", "</app.css>; rel=preload")
		w.WriteHeader(http.StatusEarlyHints)
		next.ServeHTTP(w, r)
	})
}

// hintsRecorder records informational answers apart, as a server sends
// them before the final one.
type hintsRecorder struct {
	*httptest.ResponseRecorder
	hints []int
}

func (w *hintsRecorder) WriteHeader(status int) {
	if status < 200 {
		w.hints = append(w.hints, status)
		return
	}
	w.ResponseRecorder.WriteHeader(status)
}

// A 1xx answer is not the decision: a redirect after it is translated.
func TestEarlyHintsBeforeARedirect(t *testing.T) {
	m := gen.Chain(nil, "example.com/hints", earlyHints, requireUser)
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Templstack-Navigate", "1")
	rw := &hintsRecorder{ResponseRecorder: httptest.NewRecorder()}
	gen.Behind(m, handled).ServeHTTP(rw, r)
	if !slices.Equal(rw.hints, []int{http.StatusEarlyHints}) {
		t.Errorf("hints %v", rw.hints)
	}
	wantRedirectAnswer(t, "after early hints", rw.ResponseRecorder, "/signin")
}

func TestPageFetchRedirect(t *testing.T) {
	page := gen.Behind(adminChain, ui.Page(func(*http.Request) templ.Component { return raw("admin page") }))
	get := func(navigate bool, user string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/admin", nil)
		if navigate {
			r.Header.Set("X-Templstack-Navigate", "1")
		}
		if user != "" {
			r.Header.Set("X-User", user)
		}
		rw := httptest.NewRecorder()
		page.ServeHTTP(rw, r)
		return rw
	}
	rw := get(true, "")
	h := rw.Header()
	if rw.Code != http.StatusNoContent || h.Get("X-Templstack-Redirect") != "/signin" || h.Get("X-Templstack-Page") == "" ||
		h.Get("Vary") != "X-Templstack-Navigate" || h.Get("Cache-Control") != "no-store" || h.Get("Location") != "" || rw.Body.Len() != 0 {
		t.Errorf("page fetch: %d %v %q", rw.Code, h, rw.Body)
	}
	if rw := get(false, ""); rw.Code != http.StatusSeeOther || rw.Header().Get("Location") != "/signin" || rw.Header().Get("X-Templstack-Redirect") != "" {
		t.Errorf("document load: %d %v", rw.Code, rw.Header())
	}
	if rw := get(true, "ana"); rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "admin page") {
		t.Errorf("signed in: %d %q", rw.Code, rw.Body)
	}
	log := captureLog(t)
	if rw := get(true, "evil"); rw.Code != http.StatusInternalServerError || strings.Contains(rw.Body.String(), "evil") || !strings.Contains(log.String(), "//evil.example") {
		t.Errorf("refused destination: %d %q, log %q", rw.Code, rw.Body, log)
	}
	if rw := get(true, "forbidden"); rw.Code != http.StatusForbidden {
		t.Errorf("forbidden: %d", rw.Code)
	}
}

func TestPlacingAGuardedShard(t *testing.T) {
	stats := ui.Page(func(*http.Request) templ.Component { return admin.Stats.Component() })
	serve := func(h http.Handler) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.Header.Set("X-User", "ana")
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		return rw
	}
	for what, h := range map[string]http.Handler{
		"its directory":    gen.Behind(adminChain, stats),
		"below it":         gen.Behind(usersChain, stats),
		"outside the tree": gen.Behind(nil, ui.Page(func(*http.Request) templ.Component { return shared.Open.Component() })),
	} {
		if rw := serve(h); rw.Code != http.StatusOK {
			t.Errorf("%s: %d %q", what, rw.Code, rw.Body)
		}
	}
	for what, h := range map[string]http.Handler{
		"no middleware":    stats,
		"other middleware": gen.Behind(publicChain, stats),
	} {
		log := captureLog(t)
		rw := serve(h)
		if rw.Code != http.StatusInternalServerError || strings.Contains(rw.Body.String(), "stats of") ||
			!strings.Contains(log.String(), "mw.admin.stats") || !strings.Contains(log.String(), mwPkg+"/admin") {
			t.Errorf("%s: %d %q, log %q", what, rw.Code, rw.Body, log)
		}
	}
	// A public shard request that places a guarded shard fails too.
	captureLog(t)
	if rw := shardRequest("mw.open.placing", "ana"); rw.Code != http.StatusInternalServerError {
		t.Errorf("placed in a public shard: %d %q", rw.Code, rw.Body)
	}
}

// constructions counts the calls of countConstructions.
var constructions atomic.Int64

// countConstructions stands for a middleware that holds state built when
// it is constructed, as a rate limiter or a metric does.
func countConstructions(next http.Handler) http.Handler {
	constructions.Add(1)
	return next
}

// A chain's middleware is constructed once, whatever the number of routes
// behind it and of requests for paths that name no page, which the
// generated handler puts behind the chain on each request.
func TestOneCompositionPerChain(t *testing.T) {
	m := gen.Chain(nil, "example.com/count", countConstructions)
	routes := []http.Handler{gen.Behind(m, handled), gen.Behind(m, handled)}
	for range 3 {
		for _, h := range append(routes, gen.Behind(m, handled)) {
			rw := httptest.NewRecorder()
			h.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "/", nil))
			if rw.Body.String() != "handled" {
				t.Fatalf("answer %d %q", rw.Code, rw.Body)
			}
		}
	}
	if n := constructions.Load(); n != 1 {
		t.Errorf("constructed %d times, want once", n)
	}
}

// panicOnConstruction stands for a middleware whose constructor fails.
func panicOnConstruction(http.Handler) http.Handler { panic("cannot construct") }

// procOnConstruction stands for a middleware whose constructor creates a
// procedure.
func procOnConstruction(next http.Handler) http.Handler {
	ui.NewProc0("mw.construct.proc", func(*ui.Cx) string { return "made" })
	return next
}

// within fails the test when f does not return within a few seconds: a
// lock left held makes it wait forever.
func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s hangs", what)
	}
}

// A constructor that panics or creates a procedure leaves no lock held:
// later requests, other chains and placement checks go on.
func TestCompositionOutsideTheLock(t *testing.T) {
	serve := func(m *gen.Middleware) (panicked any) {
		defer func() { panicked = recover() }()
		gen.Behind(m, handled).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
		return nil
	}
	broken := gen.Chain(nil, "example.com/construct/broken", panicOnConstruction)
	within(t, "a panicking constructor", func() {
		for range 2 {
			if v := serve(broken); v != "cannot construct" {
				t.Errorf("panic %v", v)
			}
		}
		if rw := call("mw.admin.direct", "ana"); rw.Code != http.StatusOK {
			t.Errorf("call after it: %d %q", rw.Code, rw.Body)
		}
	})
	within(t, "a constructor that creates a procedure", func() {
		if v := serve(gen.Chain(nil, "example.com/construct/proc", procOnConstruction)); v != nil {
			t.Errorf("panic %v", v)
		}
	})
	if rw := call("mw.construct.proc", ""); rw.Code != http.StatusOK {
		t.Errorf("procedure of the constructor: %d %q", rw.Code, rw.Body)
	}
}

// handOnTwice hands every request on twice, as a retry would.
func handOnTwice(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		next.ServeHTTP(w, r)
	})
}

// The target runs once: a second hand-on answers 500, logged.
func TestHandedOnTwice(t *testing.T) {
	var runs atomic.Int64
	h := gen.Behind(gen.Chain(nil, "example.com/twice", handOnTwice), http.HandlerFunc(func(http.ResponseWriter, *http.Request) { runs.Add(1) }))
	log := captureLog(t)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", strings.NewReader("body")))
	if runs.Load() != 1 || !strings.Contains(log.String(), "twice") {
		t.Errorf("target ran %d times, log %q", runs.Load(), log)
	}
}

// A middleware that refuses by rendering a page of its own has not handed
// the request on: a guarded shard placed in that page does not render.
func TestRefusalPlacingAGuardedShard(t *testing.T) {
	captureLog(t)
	r := httptest.NewRequest(http.MethodGet, "/admin", nil)
	r.Header.Set("X-User", "refused")
	page := httptest.NewRecorder()
	gen.Behind(adminChain, handled).ServeHTTP(page, r)
	for what, rw := range map[string]*httptest.ResponseRecorder{
		"page": page, "call": call("mw.admin.direct", "refused"), "shard request": shardRequest("mw.admin.stats", "refused"),
	} {
		if rw.Code != http.StatusInternalServerError || strings.Contains(rw.Body.String(), "stats of") {
			t.Errorf("%s: %d %q", what, rw.Code, rw.Body)
		}
	}
}
