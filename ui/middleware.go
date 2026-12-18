package ui

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/yspoof/templstack/ui/internal/link"
)

// The middleware of route trees. The generated handler registers a chain
// for each directory at or below one with middleware (gen.Chain) and puts
// its pages and endpoints behind it (gen.Behind). Procedures, streams,
// resources, shards, forms, server events, expression tables (code.go) and
// page views (view.go) are not part of a tree: each is attributed to the
// packages of the code that created it, read from the stack when it is
// created, and served behind the chain of one of them: its own or that of
// the nearest registered package above it (chainFor).

// chainKey is the key of the request context that holds the chain the
// request ran behind.
type chainKey struct{}

// targetKey is the key of the request context that holds what a request
// behind a chain serves once the chain handed it on (target).
type targetKey struct{}

// item names what a chain guards: its kind, an endpoint's key (as
// procEndpoint.key or formEndpoint.key), eventKey, scriptKind or viewKind,
// and its name.
type item struct{ kind, name string }

// origin is what created an item: the packages of the code on the creating
// stack, and the chain it is served behind, nil for none.
type origin struct {
	pkgs  []string
	chain *link.Middleware
}

// guards holds the registered chains by package and the origin of every
// item.
var guards struct {
	sync.RWMutex
	byPkg map[string]*link.Middleware
	items map[item]*origin
	// composed holds, by chain, what returns the chain's middleware around
	// the handler that serves a request's target, built once, so a
	// middleware is constructed once per chain and not per route or
	// request.
	composed map[*link.Middleware]func() http.Handler
}

// conflicted is the chain of an item whose creating code belongs to
// packages of two chains: every request gets 500, as the framework cannot
// tell which middleware guards it. The program panicked when it was
// created; this only matters when the panic was recovered.
var conflicted = &link.Middleware{Package: "two chains", Own: []func(http.Handler) http.Handler{
	func(http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			logFailure(r, requestFailure(r, nil), "ui: refused: created by code of packages behind two chains", "path", r.URL.Path)
			http.Error(rw, "500 internal server error", http.StatusInternalServerError)
		})
	},
}}

// uiPkg is the import path of this package, as the runtime names its
// functions.
const uiPkg = "github.com/yspoof/templstack/ui"

func init() {
	link.Chain = registerChain
	link.PublicCodeChain = registerPublicCodeChain
	link.Behind = behind
	link.RootPackage = rootPackage
}

// registerChain returns the chain of a directory, parent's middleware then
// own, and registers it for the directory's package pkg: the items created
// by code of pkg are served behind it. A package registered again with
// other middleware, or with its code grouped otherwise, panics.
func registerChain(parent *link.Middleware, pkg string, own ...func(http.Handler) http.Handler) *link.Middleware {
	return register(&link.Middleware{Parent: parent, Package: pkg, Own: slices.Clone(own)})
}

// registerPublicCodeChain is registerChain for a directory whose own
// middleware does not guard the code of its packages (codeGroupOf).
func registerPublicCodeChain(parent *link.Middleware, pkg string, own ...func(http.Handler) http.Handler) *link.Middleware {
	return register(&link.Middleware{Parent: parent, Package: pkg, Own: slices.Clone(own), PublicCode: true})
}

// register registers m for its package, or returns the chain registered
// for it before when that is the same.
func register(m *link.Middleware) *link.Middleware {
	pkg := m.Package
	guards.Lock()
	defer guards.Unlock()
	if old := guards.byPkg[pkg]; old != nil {
		if !sameChain(old, m) {
			panic(fmt.Sprintf("ui: package %s is registered twice with other middleware: two route trees cannot share a package", pkg))
		}
		if !sameGroup(codeGroupOf(old), codeGroupOf(m)) {
			panic(fmt.Sprintf("ui: package %s is registered twice with the same middleware, once marked publiccode and once not: two route trees cannot share a package", pkg))
		}
		return old
	}
	if conflict := addChain(pkg, m); conflict != "" {
		panic(conflict)
	}
	return m
}

// addChain registers m for pkg and resolves again the items created
// before, in the initialization of the packages the root imports, by code
// of pkg or below it. Each one is resolved before a
// conflict is returned, so none is left without its chain. The caller holds
// guards.
func addChain(pkg string, m *link.Middleware) (conflict string) {
	if guards.byPkg == nil {
		guards.byPkg = map[string]*link.Middleware{}
	}
	guards.byPkg[pkg] = m
	chainsVersion.Add(1) // a table may have changed group (code.go)
	for it, o := range guards.items {
		if slices.ContainsFunc(o.pkgs, func(p string) bool { return within(p, pkg) }) {
			conflict = cmp.Or(conflict, resolve(it, o))
		}
	}
	return conflict
}

// rootPackage proves that attribution works in this binary, for the root
// package of a tree, registered as name and found at path: ui's functions
// carry ui's import path, and the caller's, the root's, carry name or
// path. A build that rewrites function names fails this and would
// attribute nothing, serving every guarded procedure, shard and form
// without middleware: it panics instead. The chain registered as main is
// registered for path too: a test binary names a package main by its import
// path, and a package below the root that the generator did not see takes
// the root's chain through it (chainFor).
func rootPackage(name, path string) {
	names := callerPackages()
	caller := ""
	if i := slices.IndexFunc(names, func(p string) bool { return p != uiPkg && p != uiPkg+"/gen" }); i >= 0 {
		caller = names[i]
	}
	if !slices.Contains(names, uiPkg) || caller != name && caller != path {
		panic(fmt.Sprintf("ui: the route handler of %s runs as package %q: this build rewrites function names (an obfuscator?), "+
			"so the framework cannot tell which middleware guards a procedure, shard or form; build without rewriting names", path, caller))
	}
	guards.Lock()
	defer guards.Unlock()
	if m := guards.byPkg["main"]; name == "main" && m != nil && guards.byPkg[path] == nil {
		if conflict := addChain(path, m); conflict != "" {
			panic(conflict)
		}
	}
}

// attribute records the packages of the code that is creating the
// procedure, stream, shard, form or server event it, and finds its chain
// and its route tree (tree.go). Called from registerProc, registerShard
// and NewEvent, among others. An item refused for two chains gets no tree
// either: no handler serves it.
func attribute(kind, name string) {
	pkgs, inits, _ := callerOrigin()
	guardItem(item{kind, name}, pkgs)
	trees.add(item{kind, name}, pkgs, inits)
}

// guardItem records pkgs, the packages of the code creating it, and finds
// its chain. An expression table registered again keeps its first record,
// as its tree does.
func guardItem(it item, pkgs []string) {
	o := &origin{pkgs: pkgs}
	guards.Lock()
	defer guards.Unlock()
	if it.kind == scriptKind && guards.items[it] != nil {
		return
	}
	if guards.items == nil {
		guards.items = map[item]*origin{}
	}
	guards.items[it] = o
	if conflict := resolve(it, o); conflict != "" {
		panic(conflict)
	}
}

// resolve sets the chain of o: the one chain of its packages, by chainFor,
// or none. Two different chains, or equal chains that group code
// otherwise, refuse the item and return the message to panic with, naming
// the item and both packages; otherwise it returns "". The caller holds
// guards.
func resolve(it item, o *origin) string {
	var found *link.Middleware
	for _, p := range o.pkgs {
		m := chainFor(p)
		switch {
		case m == nil:
		case found == nil:
			found = m
		case !sameChain(found, m) || !sameGroup(codeGroupOf(found), codeGroupOf(m)):
			o.chain = conflicted
			return fmt.Sprintf("ui: %s %q is created by code of package %s and of package %s, which are behind other middleware or group their code otherwise, "+
				"so it is not served: create it at package level in the package whose middleware should guard it", it.kind, it.name, found.Package, m.Package)
		}
	}
	o.chain = found
	return ""
}

// chainFor returns the chain registered for pkg or, without one, that of
// the nearest registered package above it by path segments: a package
// below a guarded directory is behind that guard, whether or not the
// generator saw it (a file for another system or behind a build tag, a
// directory its walk skips, a nested module). The caller holds guards.
func chainFor(pkg string) *link.Middleware {
	for {
		if m := guards.byPkg[pkg]; m != nil {
			return m
		}
		i := strings.LastIndexByte(pkg, '/')
		if i < 0 {
			return nil
		}
		pkg = pkg[:i]
	}
}

// within reports whether pkg is dir or below it, by path segments.
func within(pkg, dir string) bool {
	rest, ok := strings.CutPrefix(pkg, dir)
	return ok && (rest == "" || rest[0] == '/')
}

// chainOf returns the chain the item name of kind (a procedure, stream,
// shard, form or server event) is served behind, or nil.
func chainOf(kind, name string) *link.Middleware {
	guards.RLock()
	defer guards.RUnlock()
	if o := guards.items[item{kind, name}]; o != nil {
		return o.chain
	}
	return nil
}

// flatten lists the middleware of m, outermost first.
func flatten(m *link.Middleware) []func(http.Handler) http.Handler {
	var out []func(http.Handler) http.Handler
	for ; m != nil; m = m.Parent {
		out = append(slices.Clone(m.Own), out...)
	}
	return out
}

// sameChain reports whether a and b hold the same middleware in the same
// order. Middleware compare as functions: the generated handler passes
// declared functions, never closures.
func sameChain(a, b *link.Middleware) bool {
	fa, fb := flatten(a), flatten(b)
	return len(fa) == len(fb) && startsWith(fa, fb)
}

// startsWith reports whether the middleware list ran starts with need.
func startsWith(ran, need []func(http.Handler) http.Handler) bool {
	if len(need) > len(ran) {
		return false
	}
	for i, f := range need {
		if reflect.ValueOf(f).Pointer() != reflect.ValueOf(ran[i]).Pointer() {
			return false
		}
	}
	return true
}

// guardOf names the package whose middleware is the innermost of m, for
// messages; "" when m holds no middleware.
func guardOf(m *link.Middleware) string {
	for ; m != nil; m = m.Parent {
		if len(m.Own) > 0 {
			return m.Package
		}
	}
	return ""
}

// codeGroupOf returns the link of m that groups the code behind m
// (code.go): the innermost whose own middleware guards code, which a
// PublicCode link's does not; nil for none. A PublicCode link below a
// guarding one leaves the code to that guard: what a guard keeps is never
// made public from below it.
func codeGroupOf(m *link.Middleware) *link.Middleware {
	for ; m != nil; m = m.Parent {
		if len(m.Own) > 0 && !m.PublicCode {
			return m
		}
	}
	return nil
}

// sameGroup reports whether a and b, code groups or nil, group code
// alike.
func sameGroup(a, b *link.Middleware) bool {
	return a == nil && b == nil || a != nil && b != nil && sameChain(a, b)
}

// checkPlacement refuses to place the shard name in a render whose request
// did not run every middleware of the shard's chain, as the start of its
// own chain: the content would show what a request for the shard refuses.
func checkPlacement(ctx context.Context, name string) error {
	return checkPlacementOf(ctx, shardEndpoint, name, "place it")
}

// checkPlacementOf is checkPlacement for an item of the endpoint e, a
// shard, a resource or a form (formPlaced); use says what to do with it on
// a page, for the message.
func checkPlacementOf(ctx context.Context, e endpoint, name, use string) error {
	if err := notServedHere(ctx, e.key, name); err != nil {
		return err
	}
	need := chainOf(e.key, name)
	if need == nil {
		return nil
	}
	ran, _ := ctx.Value(chainKey{}).(*link.Middleware)
	if ran != nil && startsWith(flatten(ran), flatten(need)) {
		return nil
	}
	return fmt.Errorf("ui: %s %q is behind the middleware of %s, which did not run for this request: %s on a page behind that middleware", e.key, name, guardOf(need), use)
}

// callerPackages returns the packages of the functions on the calling
// goroutine's stack, inlined ones included, each once.
func callerPackages() []string {
	pkgs, _, _ := callerOrigin()
	return pkgs
}

// callerOrigin returns callerPackages and, each once, the packages of the
// package initializers on the stack (P.init, P.init.N): what runs during
// package initialization has one, and nothing started later does, not even
// a function literal or goroutine started by one (P.init.func1); and the
// innermost frame of a package other than the framework's (ui, ui/gen,
// ui/internal/link), the caller that registers, zero without one.
func callerOrigin() (pkgs, inits []string, caller runtime.Frame) {
	pcs := make([]uintptr, 64)
	for {
		n := runtime.Callers(1, pcs)
		if n < len(pcs) {
			pcs = pcs[:n]
			break
		}
		pcs = make([]uintptr, 2*len(pcs))
	}
	frames := runtime.CallersFrames(pcs)
	for more := true; more; {
		var frame runtime.Frame
		frame, more = frames.Next()
		p := funcPackage(frame.Function)
		if p != "" && !slices.Contains(pkgs, p) {
			pkgs = append(pkgs, p)
		}
		if p != "" && isInitializer(frame.Function) && !slices.Contains(inits, p) {
			inits = append(inits, p)
		}
		if caller.Function == "" && p != "" && !slices.Contains([]string{uiPkg, uiPkg + "/gen", uiPkg + "/internal/link"}, p) {
			caller = frame
		}
	}
	return pkgs, inits, caller
}

// isInitializer reports whether the function named fn, as the runtime
// names it, is a package initializer: P.init, or P.init.N for the N-th
// init function of P.
func isInitializer(fn string) bool {
	slash := strings.LastIndexByte(fn, '/')
	dot := strings.IndexByte(fn[slash+1:], '.')
	if dot < 0 {
		return false
	}
	rest := fn[slash+1+dot+1:]
	if rest == "init" {
		return true
	}
	n, ok := strings.CutPrefix(rest, "init.")
	return ok && n != "" && strings.Trim(n, "0123456789") == ""
}

// funcPackage returns the import path of the package of the function named
// fn as the runtime names it: up to the first dot after the last slash,
// before any type arguments, with the escapes of the last element (a dot
// is %2e) undone. "main.init" is in main; "example.com/a.(*T).M" and
// "example.com/a.F[...].func1" in example.com/a.
func funcPackage(fn string) string {
	if i := strings.IndexByte(fn, '['); i >= 0 {
		fn = fn[:i]
	}
	slash := strings.LastIndexByte(fn, '/')
	dot := strings.IndexByte(fn[slash+1:], '.')
	if dot < 0 {
		return ""
	}
	pkg := fn[:slash+1+dot]
	if p, err := url.PathUnescape(pkg); err == nil {
		return p
	}
	return pkg
}

// behind returns h behind the middleware of m, outermost first, which
// generated code calls as gen.Behind for pages and endpoints; nil m for
// none. A request the route handler marked with its own answer
// (routeAnswer) runs the chain with the method it was sent with, then gets
// that answer instead of h. Every route and unknown path behind m shares
// m's one composition. For
// a page fetched for navigation in place, a view navigation included, and
// for a form submission of the runtime, a middleware's redirect becomes
// the redirect answer. A path that names no page and an endpoint, with a
// chain or none, get the checks of a page's POST first (screenRoute), as a
// page's POST does in formPost, so they tell neither from a page. A form
// submission whose form m does not guard (formElsewhere) answers as an
// unknown name before any middleware.
func behind(m *link.Middleware, h http.Handler) http.Handler {
	page, route := h.(routed)
	screens := !route || page.missing // an endpoint or a path that names no page: formPost screens a page's POST
	h = answering(h)
	if m == nil {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if r = screenRoute(rw, sentMethod(r), screens, !route); r != nil {
				h.ServeHTTP(rw, r)
			}
		})
	}
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r = screenRoute(rw, sentMethod(r), screens, !route); r == nil {
			return
		}
		if formElsewhere(r, m) {
			http.NotFound(rw, r)
			return
		}
		// The body of a page's request, a path's that names no page, or one
		// the route handler answers itself, bounded for the chain as a form
		// post's and a page data request's are (screen).
		_, form := r.Context().Value(checkedKey{}).(*form)
		_, data := r.Context().Value(dataKey{}).(*http.Request)
		if _, answer := r.Context().Value(answerKey{}).(routeAnswerOf); (route || answer) && !form && !data && r.Body != nil {
			r.Body = http.MaxBytesReader(rw, r.Body, maxBody)
		}
		r, report := collectFailures(r)
		defer report()
		t := &target{serve: h.ServeHTTP, chain: m, route: true}
		switch {
		case (r.Method == http.MethodGet || r.Method == http.MethodHead || data && viewNavigation(r)) && navigates(r):
			// A view navigation (viewnav.go), checked by formPost, is a page's.
			rw = &redirectWriter{ResponseWriter: rw, r: r, page: true, t: t}
		case r.Method == http.MethodPost && r.Header.Get(requestHeader) == "1": // a form submission of the runtime
			rw = &redirectWriter{ResponseWriter: rw, r: r, t: t}
		}
		runChain(rw, r, t)
	})
}

// screenRoute returns r through screen when screens is set and screen did
// not run for r yet, or nil once screen answered. For an endpoint the
// Cache-Control screen sets for its own answers is taken back once r
// passed: the endpoint's answer carries the cache headers it sets.
func screenRoute(rw http.ResponseWriter, r *http.Request, screens, endpoint bool) *http.Request {
	if _, screened := r.Context().Value(screenedKey{}).(bool); !screens || screened {
		return r
	}
	kept := slices.Clone(rw.Header().Values("Cache-Control"))
	if r = screen(rw, r); r != nil && endpoint {
		rw.Header().Del("Cache-Control")
		if kept != nil {
			rw.Header()["Cache-Control"] = kept
		}
	}
	return r
}

// formElsewhere reports whether r is a form submission or upload hook,
// checked by formPost, posted at a page behind m whose chain does not
// start with the chain of the form's directory: the form's guard would not
// run, so the page's middleware may not either, which would tell the form
// from a name nothing declares (formPlaced refuses it after the chain).
func formElsewhere(r *http.Request, m *link.Middleware) bool {
	if _, form := r.Context().Value(checkedKey{}).(*form); !form {
		return false
	}
	need := chainOf(formEndpoint.key, r.URL.Query().Get(formQuery))
	return need != nil && !startsWith(flatten(m), flatten(need))
}

// compose returns serveTarget inside run, the middleware of m or a test's
// stand-in for it (serveChain), the outermost first. The innermost handler
// records m in the request's context, so the chain counts as run only once
// every middleware handed the request on: a page that a middleware renders
// to refuse does not place m's shards. The middleware passed so far is
// recorded too (passedKey), before each middleware runs, and m's whole
// list in the innermost handler: such a page may use the code of the
// middleware before (code.go). Each middleware runs inside removeParsed.
func compose(m *link.Middleware, run []func(http.Handler) http.Handler) http.Handler {
	list := flatten(m)
	inner := http.Handler(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), chainKey{}, m)
		serveTarget(rw, r.WithContext(context.WithValue(ctx, passedKey{}, list)))
	}))
	for i, mw := range slices.Backward(run) {
		inner = passing(run[:i:i], removeParsed(mw(inner)))
	}
	return inner
}

// passedKey is the key of the request context that holds the middleware
// the request has passed, outermost first.
type passedKey struct{}

// passing returns h with passed, the middleware before h's, recorded in the
// request's context.
func passing(passed []func(http.Handler) http.Handler, h http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), passedKey{}, passed)))
	})
}

// passedOf returns the middleware the request of ctx has passed, outermost
// first.
func passedOf(ctx context.Context) []func(http.Handler) http.Handler {
	passed, _ := ctx.Value(passedKey{}).([]func(http.Handler) http.Handler)
	return passed
}

// serveBehind serves a checked request of an endpoint (a call, a stream, a
// resource's or a shard's) through the chain m, then serve with the request
// the chain handed on; without a chain, serve alone.
func serveBehind(rw http.ResponseWriter, r *http.Request, m *link.Middleware, serve http.HandlerFunc) {
	if m == nil {
		serve(rw, r)
		return
	}
	serveChain(&redirectWriter{ResponseWriter: rw, r: r}, r, m, serve)
}

// serveChain serves r through m's composition, built on first use and
// shared by every route, call and shard request behind m, so a middleware
// is constructed once per chain; the innermost handler serves serve, which
// the request's context carries. A request of a test client past the
// guards (link.StandInKey) runs behind its stand-in instead, constructed
// for the request, and counts as having run m.
func serveChain(rw http.ResponseWriter, r *http.Request, m *link.Middleware, serve http.HandlerFunc) {
	runChain(rw, r, &target{serve: serve, chain: m})
}

// runChain serves r through the composition of t's chain, with t in the
// request's context; a request past the guards runs behind its stand-in.
func runChain(rw http.ResponseWriter, r *http.Request, t *target) {
	var composed http.Handler
	if stand, ok := r.Context().Value(link.StandInKey{}).(func(http.Handler) http.Handler); ok {
		composed = compose(t.chain, []func(http.Handler) http.Handler{stand})
	} else {
		composed = compositionOf(t.chain)() // outside guards: a constructor may create a procedure, or panic
	}
	composed.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), targetKey{}, t)))
}

// target is what a request behind a chain serves once the chain handed it
// on: serve, behind chain; route is set for a route's handler (behind), a
// page, an endpoint or an unknown path, where ErrorPage renders a page.
// used is set by the first run; answered once the route handler's own
// answer (answering) is written, which redirectWriter passes as written.
type target struct {
	serve          http.HandlerFunc
	chain          *link.Middleware
	route          bool
	used, answered atomic.Bool
}

// compositionOf returns the function that composes m's middleware once and
// returns the composition; a constructor that panicked panics again for
// every request behind m.
func compositionOf(m *link.Middleware) func() http.Handler {
	guards.Lock()
	defer guards.Unlock()
	f := guards.composed[m]
	if f == nil {
		f = sync.OnceValue(func() http.Handler { return compose(m, flatten(m)) })
		if guards.composed == nil {
			guards.composed = map[*link.Middleware]func() http.Handler{}
		}
		guards.composed[m] = f
	}
	return f
}

// serveTarget serves what serveChain put in the request's context. A
// middleware that handed on a request whose context does not derive from
// the one it got lost it, and one that handed it on twice would run it
// twice, the second time with the body read: 500, logged.
func serveTarget(rw http.ResponseWriter, r *http.Request) {
	t, ok := r.Context().Value(targetKey{}).(*target)
	switch {
	case !ok:
		logFailure(r, Failure{Kind: "middleware", Status: http.StatusInternalServerError}, "ui: a middleware handed on a request whose context does not derive from the one it got", "path", r.URL.Path)
	case t.used.Swap(true):
		logFailure(r, Failure{Kind: "middleware", Status: http.StatusInternalServerError}, "ui: a middleware handed the request on twice; it runs once", "path", r.URL.Path)
	default:
		t.serve(rw, r)
		return
	}
	http.Error(rw, "500 internal server error", http.StatusInternalServerError)
}

// redirectWriter turns a redirect that a middleware answers to a request
// of the runtime, a 3xx status with Location, into the redirect answer
// that the runtime follows: fetch would follow a 3xx blindly or hide it.
// The destination rule applies; a refused one is a 500, logged. Any other
// answer passes unchanged. Document loads never get one. The handlers
// inside never write a 3xx to a request of the runtime, so only a
// middleware's answer is translated; but the route handler's own redirect
// to the other form of a page's address (answering), which passes as written.
type redirectWriter struct {
	http.ResponseWriter
	r *http.Request
	// page is set for a page fetched for navigation in place, whose answer
	// carries the page header; unset for a procedure call or a shard
	// request.
	page bool
	// t is the target of a route's chain (behind), nil for an endpoint's.
	t *target
	// decided is set once the status is written; replaced once the
	// answer is the translation, whose body the middleware may not add to.
	decided, replaced bool
}

func (w *redirectWriter) WriteHeader(status int) {
	if w.decided {
		w.ResponseWriter.WriteHeader(status) // superfluous: net/http logs it
		return
	}
	if status >= 100 && status < 200 && status != http.StatusSwitchingProtocols {
		w.ResponseWriter.WriteHeader(status) // informational, as 103 Early Hints: the answer comes after
		return
	}
	w.decided = true
	h := w.Header()
	to := h.Get("Location")
	if status < 300 || status > 399 || to == "" || w.t != nil && w.t.answered.Load() {
		w.ResponseWriter.WriteHeader(status)
		return
	}
	w.replaced = true
	for _, name := range []string{"Location", "Content-Type", "Content-Length"} {
		h.Del(name)
	}
	h.Set("Cache-Control", "no-store")
	if !redirectAllowed(to) {
		refuseRedirect(w.ResponseWriter, w.r, to, "status", status)
		return
	}
	build := ""
	if w.page {
		h.Add("Vary", navigateHeader)
		build = currentBuild()
	}
	writeRedirectAnswer(w.ResponseWriter, to, build)
}

func (w *redirectWriter) Write(b []byte) (int, error) {
	if !w.decided {
		w.WriteHeader(http.StatusOK)
	}
	if w.replaced {
		return len(b), nil
	}
	return w.ResponseWriter.Write(b)
}

// Unwrap returns the writer underneath, for http.ResponseController.
func (w *redirectWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// answerWriter is the writer a resource's chain writes through
// (serveResourceChain). Once the read behind the chain answered, what the
// chain writes is dropped: a status, bytes or a flush, so its middleware
// never changes the status or the body of the items, which the endpoint
// wrote inside the chain and a batch writes after every chain returned.
// The first dropped write that would change the answer is logged, as the
// application's mistake. The header map stays the answer's: a line added
// to it goes out with the items, as far as the answer still can send it.
type answerWriter struct {
	http.ResponseWriter
	r *http.Request
	// name is the resource; dir the directory whose middleware it runs
	// behind, for the message.
	name, dir string
	// wrote is set by the first write that passes; answered once the read
	// answered; told once the drop is logged.
	wrote, answered, told atomic.Bool
}

func (w *answerWriter) WriteHeader(status int) {
	if w.dropped(status != http.StatusOK) {
		return
	}
	w.wrote.Store(true)
	w.ResponseWriter.WriteHeader(status)
}

func (w *answerWriter) Write(b []byte) (int, error) {
	if w.dropped(len(b) > 0) {
		return len(b), nil
	}
	w.wrote.Store(true)
	return w.ResponseWriter.Write(b)
}

// FlushError is the flush of http.ResponseController, dropped once the
// read answered.
func (w *answerWriter) FlushError() error {
	if w.answered.Load() {
		return nil
	}
	w.wrote.Store(true)
	return http.NewResponseController(w.ResponseWriter).Flush()
}

// Unwrap returns the writer underneath, for http.ResponseController.
func (w *answerWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// dropped reports whether the read answered, so a write is dropped, and
// logs the first drop of a write that changes the answer, once.
func (w *answerWriter) dropped(changes bool) bool {
	if !w.answered.Load() {
		return false
	}
	if changes && !w.told.Swap(true) {
		slog.WarnContext(w.r.Context(), "ui: the middleware of "+w.dir+" wrote after the resource "+w.name+" had answered: dropped")
	}
	return true
}
