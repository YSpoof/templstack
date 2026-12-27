package ui

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// What a route tree's handler serves: it marks each request with its tree
// (inTree), and every lookup of a procedure, stream, resource, shard, form,
// server event or expression table checks the mark (servedHere,
// scriptServedHere), right after the name is found, with the answer of a
// name that does not exist.

// treeKey is the key of the request context that holds the tree whose
// handler serves the request.
type treeKey struct{}

func init() {
	link.RegisterTree = registerTree
	link.InTree = inTree
	link.Attach = attachPackage
	link.TreeWorker = treeWorker
	link.LocalHost = localHost
	render.ScriptServed = scriptServedHere
}

// registerTree proves that attribution works, from the root package, which
// calls it through gen.Tree, and registers the tree.
func registerTree(spec link.TreeSpec) *link.Tree {
	rootPackage(spec.Name, spec.Path)
	return trees.addTree(spec)
}

// attachPackage puts pkg in tree t and behind chain, nil for none: what code
// of pkg or below it creates is served behind it.
func attachPackage(t *link.Tree, chain *link.Middleware, pkg string) {
	trees.attach(t, pkg)
	if chain != nil {
		registerChain(chain, pkg)
	}
}

// treeOf returns the tree whose handler serves the request of ctx, or nil.
func treeOf(ctx context.Context) *link.Tree {
	t, _ := ctx.Value(treeKey{}).(*link.Tree)
	return t
}

// inTree returns r marked as served by the handler of t, which calls it
// right after Install, before the browser files, the mux, middleware and
// renders. The first request logs the declarations of no tree, and a plain
// HTTP request without Hosts around the handler that may come through DNS
// rebinding (plainUnguarded) logs once too. A request that the service
// worker wrapper of another tree let through panics (wrongWorker). A
// probe (link.Probe) learns t and ends as the OPTIONS * path of the handler
// does, which the mux answers with 400 before any middleware or page runs.
func inTree(r *http.Request, t *link.Tree) *http.Request {
	if probe, ok := r.Context().Value(link.ProbeKey{}).(*link.Probe); ok {
		probe.Tree = t
		end := r.WithContext(r.Context())
		end.RequestURI = "*"
		return end
	}
	checkWorkerTree(r.Context(), t)
	trees.noTreeWarned.Do(func() {
		if names := trees.unattached(); len(names) > 0 {
			slog.Warn("ui: these procedures, streams, resources, shards and forms belong to no route tree, so no route handler serves them: " +
				strings.Join(names, ", ") + "; attach their packages with //templstack:attach")
		}
	})
	if plainUnguarded(r) {
		trees.plainWarned.Do(func() {
			slog.Warn(fmt.Sprintf("ui: Handler() serves plain HTTP to %s for host %q without ui.Hosts; wrap it with ui.Hosts(h, \"host:port\") against DNS rebinding", remoteHost(r), r.Host))
		})
	}
	return r.WithContext(context.WithValue(r.Context(), treeKey{}, t))
}

// plainUnguarded reports whether r is a plain HTTP request, outside
// development mode, that no Hosts wrapper let through and that DNS
// rebinding may have sent: from an address that is not a loopback one, or
// from a loopback one for a Host that is a name other than localhost, the
// signature of a foreign name resolving to the loopback address (also a
// proxy on the same machine that passes the public name on, which
// ui.Hosts with that name silences).
//
// The warning it causes is the one place that decides what a missing
// allowlist does (design, question 2): only a warning.
func plainUnguarded(r *http.Request) bool {
	if render.Dev || r.TLS != nil || hostsChecked(r.Context()) {
		return false
	}
	addr, err := netip.ParseAddr(remoteHost(r))
	if err != nil {
		return false // no IP peer, as on a Unix socket
	}
	return !addr.Unmap().IsLoopback() || !localHost(r.Host)
}

// localHost reports whether the Host header host, with or without a port,
// names the local machine itself: localhost, a name below .localhost, or a
// loopback address literal, which no other site can point at.
func localHost(host string) bool {
	host = hostName(host)
	if addr, err := netip.ParseAddr(host); err == nil {
		return addr.Unmap().IsLoopback()
	}
	return host == "localhost" || strings.HasSuffix(host, ".localhost")
}

// hostName returns the host of the Host header host, with or without a
// port: in lower case, an address literal without its brackets.
func hostName(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.TrimSuffix(strings.TrimPrefix(strings.ToLower(host), "["), "]")
}

// remoteHost returns the address of r's remote end without its port.
func remoteHost(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

// servedHere reports whether the handler serving the request of ctx serves
// the procedure, stream, resource, shard, form or server event name of
// kind: the one
// of the tree it belongs to; without a tree, only in a program without
// trees.
func servedHere(ctx context.Context, kind, name string) bool {
	return trees.served(treeOf(ctx), item{kind, name})
}

// treeRender reports whether ctx is a render for a request, where the tree
// checks apply; a render without one (NewContext) serves nothing.
func treeRender(ctx context.Context) bool {
	rc := render.From(ctx)
	return rc != nil && rc.Request != nil
}

// notServedHere returns the error of a render that places the shard or
// form name, of kind, which the handler serving it does not serve: one of
// another tree than the render's is to be moved, one of no tree attached.
// A render outside every tree's handler (a hand-mounted ui.Page) has no
// tree to compare with, so it gets the latter.
func notServedHere(ctx context.Context, kind, name string) error {
	if !treeRender(ctx) || servedHere(ctx, kind, name) {
		return nil
	}
	if owner := trees.owner(item{kind, name}); owner != nil && treeOf(ctx) != nil {
		return fmt.Errorf("ui: %s %q is not served by this route tree: it belongs to route tree %s, and a declaration is served by one tree only; move it to a package of this tree, or to a package this tree attaches", kind, name, owner.Spec.Path)
	}
	return fmt.Errorf("ui: %s %q is not served by this route tree; attach its package with //templstack:attach", kind, name)
}

// scriptServedHere is render.ScriptServed: a render for a request may write
// a marker of the table key only when its handler serves it, in exprs.js
// or, for a table behind middleware, in a code module the request passed
// the chain of, which the render then records (useCode).
func scriptServedHere(ctx context.Context, key string) error {
	if !treeRender(ctx) {
		return nil
	}
	if !trees.scriptServed(treeOf(ctx), key) {
		return fmt.Errorf("ui: the expressions of %s are not served by this route tree", key)
	}
	return useCode(ctx, key)
}

// noteEntry logs once, in a program with route trees, that an entry of the
// framework answered r without a tree's handler around it.
func noteEntry(r *http.Request) {
	if treeOf(r.Context()) != nil || !trees.has() {
		return
	}
	trees.entryWarned.Do(func() {
		slog.Warn("ui: " + r.URL.Path + " was served without a route tree's Handler(): in a program with route trees it serves no procedure, stream, shard or form and no expressions; serve the tree's Handler() instead")
	})
}

// exprsFor returns the exprs.js the handler of the request of ctx serves:
// its tree's tables, in a program with trees, every table without.
func exprsFor(ctx context.Context) *asset {
	if t := treeOf(ctx); t != nil || trees.has() {
		return trees.exprsOf(t)
	}
	return exprsAsset()
}

// pagesFor returns the pages.js the handler of the request of ctx serves:
// its tree's patterns, in a program with trees null without one, and the
// registered patterns in a program without trees.
func pagesFor(ctx context.Context) *asset {
	if t := treeOf(ctx); t != nil || trees.has() {
		return trees.pagesOf(t)
	}
	return pagesAsset()
}

// exprsOf returns the exprs.js of t: the tables it serves that belong to no
// middleware group (code.go).
func (s *treeSet) exprsOf(t *link.Tree) *asset {
	return s.codeOf(t).exprs
}

// codeOf returns the exprs.js and code modules of t, built again when an
// item, a table or a chain was added since; a tree s does not hold serves
// an empty exprs.js and no module.
func (s *treeSet) codeOf(t *link.Tree) treeCode {
	registry.Lock()
	sources := len(registry.sources)
	registry.Unlock()
	chains := chainsVersion.Load()
	s.mu.RLock()
	known, version, cached := s.registered(t), s.version, s.code[t]
	fresh := cached.exprs != nil && cached.version == version && cached.sources == sources && cached.chains == chains
	var keys []string
	if known && !fresh {
		keys = s.scripts(t)
	}
	s.mu.RUnlock()
	switch {
	case !known:
		return treeCode{exprs: noExprs()}
	case fresh:
		return cached
	}
	code := buildCode(keys)
	code.version, code.sources, code.chains = version, sources, chains
	s.mu.Lock()
	s.code[t] = code
	s.mu.Unlock()
	return code
}

// noExprs is the exprs.js of a handler without a tree in a program with
// trees: an empty table.
var noExprs = sync.OnceValue(func() *asset { return newAsset(exprsBody(nil, nil)) })

// nullPages is the pages.js of a handler without a tree in a program with
// trees.
var nullPages = sync.OnceValue(func() *asset { return pageListAsset(nil) })

// pagesOf returns the pages.js of t, or null for a tree s does not hold;
// once ServerNavigation(false) turned views on, or for a tree with an
// ssr=false page, with the views of t's pages (viewPages).
func (s *treeSet) pagesOf(t *link.Tree) *asset {
	s.mu.RLock()
	file := s.pages[t]
	known := file != nil && s.registered(t)
	s.mu.RUnlock()
	switch {
	case !known:
		return nullPages()
	case dataServed.Load() || hasBrowserPages(t):
		return s.viewPages(t, file)
	}
	return file
}

// treeFiles lists every tree's exprs.js, pages.js and code modules, with
// its guarded views (guardedViews), by root path, for the build value.
func (s *treeSet) treeFiles() []treeFile {
	s.mu.RLock()
	list := slices.Clone(s.list)
	s.mu.RUnlock()
	slices.SortFunc(list, func(a, b *link.Tree) int { return strings.Compare(a.Spec.Path, b.Spec.Path) })
	out := make([]treeFile, len(list))
	for i, t := range list {
		code := s.codeOf(t)
		out[i] = treeFile{path: t.Spec.Path, exprs: code.exprs, pages: s.pagesOf(t), code: code.hash + guardedViews(t)}
	}
	return out
}

// treeFile is the pair of files a tree's handler serves, by its root path,
// and the content hash of its code modules, "" for none.
type treeFile struct {
	path         string
	exprs, pages *asset
	code         string
}
