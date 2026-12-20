package ui

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"path"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// The service worker's files below AssetsPath.
const (
	workerFile      = "serviceWorker.js"
	workerBuildFile = "serviceWorkerBuild.js"
)

// builtinWorker is the worker of ServiceWorker without Source: the logic is
// workerCache.js, a module of the runtime.
const builtinWorker = `import * as build from "./serviceWorkerBuild.js";
import { serve } from "./workerCache.js";

serve(self, build);
`

// removerWorker is what Assets serves at the worker's path when no wrapper
// answers it: a worker that deletes the origin's caches and unregisters
// itself, so removing ServiceWorker and deploying removes the worker.
const removerWorker = `import { remove } from "./workerRemove.js";

remove(self);
`

// Worker configures ServiceWorker.
type Worker struct {
	// PublicFiles are paths of the application's own static files, such as
	// "/icon.svg", which the built-in worker precaches and serves from its
	// cache; an author's worker reads them as publicFiles. Each is a clean
	// absolute path of letters, digits and -._~!$&'()*+,;=:@ and not below
	// AssetsPath.
	PublicFiles []string
	// Network are paths of the few pages whose answers reset the site
	// (Clear-Site-Data, a sign-out that clears storage), which the built-in
	// worker leaves to the network, so it is not answering the navigation
	// that stops it; an author's worker reads them as network. Each is an
	// exact path, no pattern, valid as an entry of PublicFiles; it matches
	// the address with and without a trailing slash, whatever its query.
	Network []string
	// Source is the application's own worker, a JavaScript module, usually
	// serviceWorker.js beside main.go embedded with //go:embed. It may import
	// "./serviceWorkerBuild.js". Empty means the built-in worker.
	Source string
}

type workerKey struct{}

// ServiceWorker returns next with a service worker: it answers
// /_templstack/serviceWorker.js, scope "/", and the build module
// /_templstack/serviceWorkerBuild.js, and passes everything else to next, whose
// pages then announce the worker so the browser runtime registers it.
//
// Without Source the worker is the built-in one: it precaches the
// framework's files of this build, the stylesheet and PublicFiles, serves
// those from its cache and never caches a page or any other answer. With
// Source it is the author's. The build module exports version (the build),
// buildFiles (files whose URL names their content), publicFiles, network,
// runtimeFiles (the framework's modules, to serve from a cache only to pages
// of version) and integrity (by URL).
//
// In development mode (TEMPLSTACK_DEV=1) the lists of files are empty, and
// the built-in worker is not registered: the worker's path then gets the
// removing worker that Assets serves without this wrapper. ServiceWorker
// panics on an invalid entry of PublicFiles or Network or a Source that is
// not UTF-8.
//
// In a program with route trees it panics: each tree's generated
// ServiceWorker wraps that tree's Handler(), and its build module lists
// that tree's files only.
func ServiceWorker(next http.Handler, w Worker) http.Handler {
	if names := trees.workerNames(); names != "" {
		panic("ui.ServiceWorker: the program has route trees: wrap each tree's Handler() with the tree's generated " + names + " instead")
	}
	return serviceWorker(next, w, nil, "ui.ServiceWorker")
}

// treeWorker is gen.TreeWorker, the ServiceWorker of tree t, which its root
// package declares: its build module lists t's exprs.js and pages.js.
func treeWorker(t *link.Tree, next http.Handler, publicFiles, network []string, source string) http.Handler {
	return serviceWorker(next, Worker{PublicFiles: publicFiles, Network: network, Source: source}, t, t.Spec.Package+".ServiceWorker")
}

// workerNames returns the generated wrappers of the program's trees, as
// "web.ServiceWorker, lan.ServiceWorker", or "" without trees.
func (s *treeSet) workerNames() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	names := make([]string, len(s.list))
	for i, t := range s.list {
		names[i] = t.Spec.Package + ".ServiceWorker"
	}
	return strings.Join(names, ", ")
}

// serviceWorker is ServiceWorker, of tree t, or of the program for nil; name
// is the wrapper's, for messages. The program's wrapper in a program that
// registered a tree since serves no file of its own: the browser files of
// next answer, without a tree, with the removing worker.
func serviceWorker(next http.Handler, w Worker, t *link.Tree, name string) http.Handler {
	public, network := slices.Clone(w.PublicFiles), slices.Clone(w.Network)
	check := func(field string, list []string) {
		for _, p := range list {
			if reason := badWorkerPath(p); reason != "" {
				panic(fmt.Sprintf("%s: %s: %q: %s", name, field, p, reason))
			}
		}
	}
	check("PublicFiles", public)
	check("Network", network)
	if !utf8.ValidString(w.Source) {
		panic(name + ": Source is not valid UTF-8")
	}
	body := w.Source
	if body == "" {
		body = builtinWorker
	}
	listed := map[string]bool{}
	for _, p := range network {
		listed[p] = true
	}
	guard := &workerGuard{tree: t, name: name}
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if t == nil && trees.has() {
			next.ServeHTTP(rw, r)
			return
		}
		if guard.wrong.Load() {
			http.Error(rw, "500 internal server error", http.StatusInternalServerError)
			return
		}
		// The navigation preload of a page of Network goes unused: the
		// worker leaves the page to the browser, which requests it again.
		// Answered empty here, the page runs once. A script of the site
		// that sends the header gets 204 instead of the page it asked for;
		// another site's needs a preflight.
		if (r.Method == http.MethodGet || r.Method == http.MethodHead) && r.Header.Values(preloadHeader) != nil && listed[networkPath(r.URL.Path)] {
			rw.Header().Set("Cache-Control", "no-store")
			rw.Header().Add("Vary", preloadHeader)
			rw.WriteHeader(http.StatusNoContent)
			return
		}
		registered := w.Source != "" || !render.Dev
		// The files answer their plain spelling only, as Assets does; another
		// goes on to next, which redirects it or answers its not-found page.
		plain := r.URL.Path
		if r.URL.EscapedPath() != plain {
			plain = ""
		}
		// The wrapper's own files are below AssetsPath, whose handler refuses
		// another host's name in development mode, then an unsafe request
		// from another site or origin, before anything else.
		if (plain == AssetsPath+workerFile && registered || plain == AssetsPath+workerBuildFile) &&
			(refuseDevHost(rw, r) || refuseCrossSite(rw, r, crossOrigin, false, routeEndpoint, plain)) {
			return
		}
		switch plain {
		case AssetsPath + workerFile:
			if registered {
				serveWorkerScript(rw, r, newAsset([]byte("// templstack build "+currentBuild()+"\n"+body)), true)
				return
			}
		case AssetsPath + workerBuildFile:
			exprs, pages := exprsAsset(), pagesAsset()
			if t != nil {
				exprs, pages = trees.exprsOf(t), trees.pagesOf(t)
			}
			serveWorkerScript(rw, r, workerBuild(public, network, exprs, pages), false)
			return
		}
		if registered {
			r = r.WithContext(context.WithValue(r.Context(), workerKey{}, true))
		}
		if t != nil {
			r = r.WithContext(context.WithValue(r.Context(), workerTreeKey{}, guard))
			defer guard.recoverWrong(rw)
		}
		next.ServeHTTP(rw, r)
	})
}

// preloadHeader marks the request of a navigation preload.
const preloadHeader = "Service-Worker-Navigation-Preload"

// networkPath returns the decoded path p as an entry of Network names it:
// without a trailing slash, the root aside. The worker reads an address
// alike (workerCache.js).
func networkPath(p string) string {
	if len(p) > 1 {
		return strings.TrimSuffix(p, "/")
	}
	return p
}

// badWorkerPath returns why p cannot be an entry of PublicFiles or Network,
// or "".
func badWorkerPath(p string) string {
	const allowed = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~!$&'()*+,;=:@/"
	switch {
	case !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//"):
		return "not an absolute path"
	case strings.Trim(p, allowed) != "":
		return "only letters, digits, / and -._~!$&'()*+,;=:@ may appear"
	case path.Clean(p) != p:
		return "not a clean path"
	case underAssets(p):
		return "below " + AssetsPath + ", which the framework serves"
	}
	return ""
}

// workerAttribute returns the attribute with which the script element of a
// page rendered under ServiceWorker announces the worker, or "".
func workerAttribute(ctx context.Context) string {
	if on, _ := ctx.Value(workerKey{}).(bool); on {
		return ` data-templstack-worker=""`
	}
	return ""
}

// workerBuild returns the build module: the current build, the lists of
// files, empty in development mode, where files change on every edit, with
// exprs and pages as exprs.js and pages.js, under their content names, and
// network, in every mode.
func workerBuild(public, network []string, exprs, pages *asset) *asset {
	buildFiles, runtimeFiles, integrity := []string{}, []string{}, map[string]string{}
	add := func(list *[]string, url string, file *asset) {
		*list = append(*list, url)
		sum, _ := hex.DecodeString(strings.Trim(file.etag, `"`)) // newAsset wrote it
		integrity[url] = "sha256-" + base64.StdEncoding.EncodeToString(sum)
	}
	if render.Dev {
		public = nil
	} else {
		stylesheet.Lock()
		file, name := stylesheet.file, stylesheet.name
		stylesheet.Unlock()
		if file != nil {
			add(&buildFiles, AssetsPath+name, file)
		}
		// exprs.js and pages.js at the addresses that name their content,
		// the runtime's modules at theirs, as pages load them.
		dir := AssetsPath + runtimeDir() + "/"
		add(&buildFiles, dir+contentName("exprs", exprs), exprs)
		add(&buildFiles, dir+contentName("pages", pages), pages)
		modules := staticAssets()
		for _, name := range slices.Sorted(maps.Keys(modules)) {
			add(&runtimeFiles, dir+name, modules[name])
		}
	}
	var body bytes.Buffer
	fmt.Fprintf(&body, "// Generated by templstack for build %s. DO NOT EDIT.\n", currentBuild())
	for _, export := range []struct {
		name  string
		value any
	}{
		{"version", currentBuild()},
		{"buildFiles", buildFiles},
		{"publicFiles", append([]string{}, public...)},
		{"network", append([]string{}, network...)},
		{"runtimeFiles", runtimeFiles},
		{"integrity", integrity},
	} {
		value, err := json.Marshal(export.value, json.Deterministic(true))
		if err != nil {
			panic(err) // strings, lists and a map of strings always marshal
		}
		fmt.Fprintf(&body, "export const %s = %s;\n", export.name, value)
	}
	return newAsset(body.Bytes())
}

// serveWorkerScript answers with a worker or its build module: revalidated
// on every use, and, for a worker, allowed to control the whole site.
func serveWorkerScript(rw http.ResponseWriter, r *http.Request, file *asset, worker bool) {
	if !getOrHead(rw, r) {
		return
	}
	header := rw.Header()
	header.Set("Content-Type", "text/javascript; charset=utf-8")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("ETag", file.etag)
	header.Set("Cache-Control", "no-cache")
	if worker {
		header.Set("Service-Worker-Allowed", "/")
	}
	http.ServeContent(rw, r, "", time.Time{}, bytes.NewReader(file.body))
}

// removerAsset is the removing worker, built once.
var removerAsset = sync.OnceValue(func() *asset { return newAsset([]byte(removerWorker)) })

// workerTreeKey is the key of the request context that holds the guard of
// the tree's service worker wrapper the request passed.
type workerTreeKey struct{}

// workerGuard checks that the handler a tree's worker wrapper serves is
// that tree's: its build module lists the tree's files, which another
// tree's listener must not publish. The wrapper cannot see the tree of
// next before a request reaches it, so the first request that reaches a
// handler of another tree (checkWorkerTree) switches the wrapper off: that
// request and every later one, the worker's files included, get 500, and
// the mistake is logged once. A panic would abort only the one request, and
// net/http would go on serving the next ones.
type workerGuard struct {
	tree   *link.Tree
	name   string
	wrong  atomic.Bool
	logged sync.Once
}

// wrongWorker is the panic of checkWorkerTree, which the wrapper recovers.
type wrongWorker struct {
	guard *workerGuard
	other *link.Tree
}

// checkWorkerTree panics with wrongWorker when the request of ctx passed
// the worker wrapper of a tree other than t, whose handler it reached.
func checkWorkerTree(ctx context.Context, t *link.Tree) {
	if g, ok := ctx.Value(workerTreeKey{}).(*workerGuard); ok && g.tree != t {
		panic(wrongWorker{guard: g, other: t})
	}
}

// recoverWrong answers 500 for the request that met another tree's
// handler, switches the wrapper off and logs it once; any other panic goes
// on.
func (g *workerGuard) recoverWrong(rw http.ResponseWriter) {
	v := recover()
	if v == nil {
		return
	}
	wrong, ok := v.(wrongWorker)
	if !ok || wrong.guard != g {
		panic(v)
	}
	g.wrong.Store(true)
	g.logged.Do(func() {
		slog.Error(fmt.Sprintf("ui: %s wraps the Handler() of route tree %s, not that of %s: its build module would publish another tree's files; every request through it now gets 500",
			g.name, wrong.other.Spec.Path, g.tree.Spec.Path))
	})
	http.Error(rw, "500 internal server error", http.StatusInternalServerError)
}
