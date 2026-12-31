package ui

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"runtime"
	"strings"
	"sync/atomic"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// The code of a route tree by middleware group (guard-translated-code). The
// group of an expression table is the innermost directory with middleware
// that guards code at or above its package (codeGroupOf of its chain): a
// directory marked //templstack:middleware publiccode groups nothing. The
// tables of no group
// are exprs.js, public; those of each group are one code module,
// runtime-HASH/code-ID.js, served only behind the group's whole chain, so a
// visitor its middleware refuses never receives that code.

// codeFile matches the name of a code module in the runtime directory.
var codeFile = regexp.MustCompile(`^code-[0-9a-f]{24}\.js$`)

// buildProbe is the one code name whose 404 names the server's build in
// X-Templstack-Page: the runtime asks for it (refusedCode in code.js) to
// tell a module of another build from one its middleware refused. A code
// name is no secret (codeName), so every other unknown name answers as a
// guard's ErrorPage(404) refuses an existing module: without the build.
const buildProbe = "code-000000000000000000000000.js"

// codeAddress returns the name of the code module that the path of u
// addresses, and whether it addresses one: the one form Assets serves a
// module at, AssetsPath, the runtime directory, code-ID.js, spelled
// without escapes. Assets and CodeRequest share it.
func codeAddress(u *url.URL) (string, bool) {
	return runtimeFile(u, codeFile)
}

// CodeRequest reports whether r asks for a code module of a route tree:
// a GET or HEAD of the address at which the handler serves the code of a
// directory behind middleware (docs/middlewarecode.md, Code behind
// middleware), or a page's view, a guarded one served through the same
// chain (view.go), also for a name that no module has, which the handler
// answers with 404 without running middleware. It is false for every other
// request, the framework's other files, procedure calls, shard requests,
// streams and form submissions included. A middleware asks it to leave out
// side effects that belong to documents and calls (a Clear-Site-Data
// header, a token refresh, Cache-Control: no-store), never to decide
// access: the answer reads the method and the path alone, which any client
// can send.
func CodeRequest(r *http.Request) bool {
	_, code := codeAddress(r.URL)
	_, view := viewAddress(r.URL)
	return (code || view) && isGetOrHead(r)
}

// chainsVersion changes whenever a chain is registered (addChain): the
// tables' groups may have changed, so what codeOf built is built again. An
// atomic rather than treeSet.version: addChain runs holding guards, and
// taking trees.mu there to bump the version would nest the two locks.
var chainsVersion atomic.Uint64

// codeName returns the name of the code module of the group whose
// directory is the package pkg: code-, the first 12 bytes in hexadecimal of
// the SHA-256 of pkg, .js. It names no package in clear and stays the same
// across builds, so a browser revalidates it instead of fetching it again.
func codeName(pkg string) string {
	sum := sha256.Sum256([]byte(pkg))
	return "code-" + hex.EncodeToString(sum[:12]) + ".js"
}

// codeModule is the code module of one group: the group's chain and the
// file of its tables.
type codeModule struct {
	chain *link.Middleware
	file  *asset
}

// treeCode is what a tree's handler serves of its expression tables: exprs.js
// and the code modules by name, with what they were built from; hash names
// the modules by their content for the build value, "" for none, which
// leaves them out of it.
type treeCode struct {
	version, chains uint64
	sources         int
	exprs           *asset
	modules         map[string]*codeModule
	hash            string
}

// buildCode returns exprs.js of the tables of keys, in order, that belong
// to no group, and a code module for each group of the others.
func buildCode(keys []string) treeCode {
	var public []string
	groups := map[*link.Middleware][]string{}
	for _, key := range keys {
		if g := codeGroupOf(chainOf(scriptKind, key)); g != nil {
			groups[g] = append(groups[g], key)
		} else {
			public = append(public, key)
		}
	}
	registry.Lock()
	defer registry.Unlock()
	code := treeCode{exprs: newAsset(exprsBody(public, registry.sources))}
	for g, keys := range groups {
		if code.modules == nil {
			code.modules = map[string]*codeModule{}
		}
		code.modules[codeName(g.Package)] = &codeModule{chain: g, file: newAsset(exprsBody(keys, registry.sources))}
	}
	if len(code.modules) > 0 {
		code.hash = contentHash(code.modules, func(m *codeModule) string { return m.file.etag })
	}
	return code
}

// serveCode answers the request for the code module name: the module of
// the tree whose handler serves the request, through the whole chain of its
// group, as the chain hands the request on. What the chain answers instead
// (a refusal, a redirect, a page) is sent as written, never stored unless
// the chain says so (serveGuarded): the runtime imports the module, and an
// import refuses all of them. The module is private, so
// no shared cache keeps it, and revalidated, so a document load meets the
// chain again; never immutable. The browser's HTTP cache still stores it:
// a page of the same origin can read it back without a request (fetch with
// cache "force-cache"), also once its visitor signed out. A chain that
// needs that closed sets a Cache-Control with no-store, which stays: the
// module then has no ETag and is sent whole on every use. A name of no
// module of this tree, and any method but GET and HEAD, answers as an
// unknown file before the lookup, so no answer before the chain tells an
// existing module; buildProbe, before any module or middleware and for any
// method, adds the build.
func serveCode(rw http.ResponseWriter, r *http.Request, name string) {
	if name == buildProbe {
		rw.Header().Set(pageHeader, currentBuild())
		answerNotFound(rw, r)
		return
	}
	if !isGetOrHead(r) {
		answerNotFound(rw, r)
		return
	}
	var module *codeModule
	if t := treeOf(r.Context()); t != nil {
		module = trees.codeOf(t).modules[name]
	}
	if module == nil {
		answerNotFound(rw, r)
		return
	}
	serveGuarded(rw, r, module.chain, func(rw http.ResponseWriter, r *http.Request) {
		servePrivate(rw, r, name, module.file)
	})
}

// serveGuarded serves r, a request for a code module or a guarded view,
// through the chain m, then serve, the module, once the chain handed the
// request on. What the chain answers itself (a refusal, a redirect), also
// when it writes nothing or only flushes, gets Cache-Control: no-store
// unless the chain set a Cache-Control, as a guard's refusal at an
// endpoint does (cacheWriter): the address ends in .js, which a shared
// cache may keep by its name alone, and it would then answer the visitors
// the chain lets through with one visitor's refusal. The rest of that
// answer is sent as written.
func serveGuarded(rw http.ResponseWriter, r *http.Request, m *link.Middleware, serve http.HandlerFunc) {
	c := &screenedCache{set: []string{"no-store"}}
	w := &cacheWriter{ResponseWriter: rw, c: c}
	serveChain(w, r, m, func(rw http.ResponseWriter, r *http.Request) {
		c.reached.Store(true)
		serve(rw, r)
	})
	w.decide() // a chain that wrote nothing: net/http sends the header next
}

// servePrivate answers r with file, the code module or guarded view name,
// once the chain of its group handed the request on (or, in development,
// a view of no group): private and revalidated, or with the Cache-Control the chain set when that holds
// no-store (serveCode).
func servePrivate(rw http.ResponseWriter, r *http.Request, name string, file *asset) {
	cache := "private, no-cache"
	if set := strings.Join(rw.Header().Values("Cache-Control"), ", "); strings.Contains(strings.ToLower(set), "no-store") {
		cache = set
	}
	serveFile(rw, r, name, file, "text/javascript; charset=utf-8", cache)
}

// useCode is the rule of guarded code, for a render for a request that
// writes a marker of the table key, which the handler serves: a table of a
// group may be used only on a request that passed the group's whole chain,
// also partly, as a page that a later middleware renders to refuse
// (passedKey); the render records the group's module, which its table names
// for the browser to load. Elsewhere the browser could not load the code
// for every visitor: the render fails, the same for each. A render outside
// a tree's handler names no module.
func useCode(ctx context.Context, key string) error {
	group := codeGroupOf(chainOf(scriptKind, key))
	// Without a tree (a chain registered by hand) exprs.js holds every
	// table and no module is served.
	if group == nil || treeOf(ctx) == nil {
		return nil
	}
	if !startsWith(passedOf(ctx), flatten(group)) {
		registry.Lock()
		file := cmp.Or(registry.files[key], "table "+key)
		registry.Unlock()
		return fmt.Errorf("ui: the expressions of %s are behind the middleware of %s, which did not run for this request: "+
			"move the component to a package outside that middleware, or render it only behind it", file, group.Package)
	}
	render.From(ctx).UseCode(codeName(group.Package))
	return nil
}

// codeLinksKey is the key of a page render's context that holds its
// codeLinks.
type codeLinksKey struct{}

// codeLinks is where Scripts put, in a page render outside a navigation in
// place, the preload links of the code modules the render uses, known once
// it ended: mark is the placeholder it wrote, "" for none, nonce the links'
// nonce attribute.
type codeLinks struct{ mark, nonce string }

// withCodeLinks returns ctx for a page render that fills in the code
// modules' preload links.
func withCodeLinks(ctx context.Context) (context.Context, *codeLinks) {
	links := &codeLinks{}
	return context.WithValue(ctx, codeLinksKey{}, links), links
}

// codeLinksMark returns, in a page render outside a navigation in place,
// the placeholder of the code modules' preload links, which placeCodeLinks
// replaces; elsewhere "". It is a modulepreload link, which the head digest
// skips, to the render's token, which content cannot hold (never given to
// page code, and in no marker in this form), and which finishHead removes
// before it hashes the bytes of a head it cannot scan.
func codeLinksMark(ctx context.Context, nonce string) string {
	links, ok := ctx.Value(codeLinksKey{}).(*codeLinks)
	rc := render.From(ctx)
	if !ok || rc == nil || navigating(ctx) {
		return ""
	}
	links.mark, links.nonce = `<link rel="modulepreload" href="`+rc.Token()+` code">`, nonce
	return links.mark
}

// placeCodeLinks replaces the placeholder in html with a modulepreload link
// per code module rc used, in order, or with nothing.
func placeCodeLinks(html []byte, links *codeLinks, rc *render.Context) []byte {
	if links.mark == "" {
		return html
	}
	var b strings.Builder
	for _, name := range rc.Code() {
		b.WriteString(modulePreload(name, links.nonce))
	}
	return bytes.ReplaceAll(html, []byte(links.mark), []byte(b.String()))
}

// tableFile names, for messages, the template file of caller, the
// generated code that registers an expression table (callerOrigin): the
// import path of its package and the file's name, a generated NAME_templ.go
// as NAME.templ; "" for no caller.
func tableFile(caller runtime.Frame) string {
	if caller.Function == "" {
		return ""
	}
	name := path.Base(caller.File)
	if base, ok := strings.CutSuffix(name, "_templ.go"); ok {
		name = base + ".templ"
	}
	return funcPackage(caller.Function) + "/" + name
}
