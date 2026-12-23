package ui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/yspoof/templstack/browser"
	"github.com/yspoof/templstack/internal/render"
)

// AssetsPath is where the handler returned by Assets has to be mounted.
const AssetsPath = "/_templstack/"

// asset is one served file with its validator.
type asset struct {
	body []byte
	etag string
	// gzipped returns the gzip-compressed copy, built on first use, or nil
	// when it would not be shorter (encoding.go).
	gzipped func() *asset
}

func newAsset(body []byte) *asset {
	a := &asset{body: body, etag: etagOf(body)}
	a.gzipped = sync.OnceValue(func() *asset { return compress(a.body) })
	return a
}

// etagOf returns the strong ETag of body: its quoted hexadecimal SHA-256.
func etagOf(body []byte) string {
	sum := sha256.Sum256(body)
	return quoteSum(sum[:])
}

// quoteSum returns the ETag of content whose SHA-256 is sum.
func quoteSum(sum []byte) string {
	return `"` + hex.EncodeToString(sum) + `"`
}

// contentHash names a set of files by their content: the first 12 bytes
// in hex of a SHA-256 over the name and ETag of each, in name order.
func contentHash[F any](files map[string]F, etag func(F) string) string {
	h := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(files)) {
		fmt.Fprintf(h, "%s\x00%s\x00", name, etag(files[name]))
	}
	return hex.EncodeToString(h.Sum(nil)[:12])
}

// registry holds the expression tables of the generated files.
var registry struct {
	sync.Mutex
	sources map[string]string
	// files names the template file of each table, for messages
	// (tableFile).
	files map[string]string
	// exprs is exprs.js, built on first use and dropped when a table is
	// added.
	exprs *asset
	// outcomes tells, by key, whether a table reads a failed submission
	// (readsOutcome), found on first use and dropped as exprs is.
	outcomes map[string]bool
}

// registerScript adds the JavaScript expression table of one generated file;
// generated code calls it from init as gen.RegisterScript. key is the
// file's script key; source is a JavaScript array literal with one
// `[function, captureCodes]` entry per reactive expression of the file.
func registerScript(key, source string) {
	if !utf8.ValidString(key) {
		panic(fmt.Sprintf("ui/gen: RegisterScript: key %q is not valid UTF-8", key))
	}
	// The table's chain (middleware.go), as a procedure's, and its route
	// tree (tree.go).
	pkgs, inits, caller := callerOrigin()
	guardItem(item{scriptKind, key}, pkgs)
	trees.add(item{scriptKind, key}, pkgs, inits)
	file := tableFile(caller)
	registry.Lock()
	defer registry.Unlock()
	if old, ok := registry.sources[key]; ok {
		if old != source {
			// Two files with one key would make one page run the other's
			// expressions.
			panic(fmt.Sprintf("ui/gen: RegisterScript: key %q registered twice with different source", key))
		}
		return
	}
	if registry.sources == nil {
		registry.sources = map[string]string{}
	}
	if registry.files == nil {
		registry.files = map[string]string{}
	}
	registry.sources[key], registry.files[key] = source, file
	registry.exprs, registry.outcomes = nil, nil
}

// exprsAsset returns exprs.js: every registered table, by key.
func exprsAsset() *asset {
	registry.Lock()
	defer registry.Unlock()
	if registry.exprs != nil {
		return registry.exprs
	}
	registry.exprs = newAsset(exprsBody(slices.Sorted(maps.Keys(registry.sources)), registry.sources))
	return registry.exprs
}

// formsCall matches, in generated JavaScript, a call of what formRender.js
// provides: the builder's methods that write forms and raw HTML, and
// f.Values and f.At translated (browser/expr.js formMethods).
var formsCall = regexp.MustCompile(`\bb\.(?:formAttrs|formField|errorFor|raw)\(|\$\.form(?:Values|At)\(`)

// markersCall matches, in generated JavaScript, a call of what
// blockMarkers.js provides: the builder's methods that write BindField,
// BindAt and ConfirmLeave (browser/blockRender.js registerMarkers).
var markersCall = regexp.MustCompile(`\bb\.(?:bindField|bindAt|guard)\(`)

// builderImports returns the imports of the builder's modules loaded on
// demand for a module of the generated code sources: formRender.js when
// one of them calls it, then blockMarkers.js likewise, else "": an
// application whose code writes no form, raw HTML, field binding or leave
// guard in the browser never loads them.
func builderImports(sources ...string) string {
	imports := ""
	if slices.ContainsFunc(sources, formsCall.MatchString) {
		imports += "import \"./formRender.js\";\n"
	}
	if slices.ContainsFunc(sources, markersCall.MatchString) {
		imports += "import \"./blockMarkers.js\";\n"
	}
	return imports
}

// exprsBody returns exprs.js holding the tables of keys, in order, from
// sources; a key without a source is left out.
func exprsBody(keys []string, sources map[string]string) []byte {
	var used []string
	table := []byte("{")
	for _, key := range keys {
		source, ok := sources[key]
		if !ok {
			continue
		}
		if len(used) > 0 {
			table = append(table, ", "...)
		}
		used = append(used, source)
		// Cannot fail: RegisterScript accepts only valid UTF-8 keys.
		table, _ = jsontext.AppendQuote(table, key)
		table = append(table, ": "...)
		table = append(table, source...)
	}
	// The addresses of the files the tables name (fileurls.go).
	return []byte("import * as $ from \"./expr.js\";\n" + builderImports(used...) + "export default " + withFiles(string(table)+"}") + ";\n")
}

// staticAssets holds every embedded .js file, read once. Listing the
// directory rather than naming files means a new module is served as soon as
// it is embedded.
var staticAssets = sync.OnceValue(func() map[string]*asset {
	names, err := fs.Glob(browser.Files, "*.js")
	if err != nil {
		panic(err) // only a malformed pattern fails
	}
	files := map[string]*asset{}
	for _, name := range names {
		body, err := browser.Files.ReadFile(name)
		if err != nil {
			panic(err) // embedded at build time, so this is a build bug
		}
		files[name] = newAsset(body)
	}
	return files
})

// Assets returns the handler for everything the framework serves below
// AssetsPath: the browser runtime, the JavaScript of every reactive
// expression compiled into the program, the endpoint that procedure calls
// arrive at, the one that renders shards again and the live connection of
// pages that show live shards (Live); in development mode
// (TEMPLSTACK_DEV=1) also the event stream that reloads the page when the
// application restarts; at serviceWorker.js, unless ServiceWorker answers
// it first, a worker that removes itself and the site's caches from a
// browser that still holds one. Mount it at AssetsPath. The runtime's
// modules are served in the runtime directory, runtime-HASH/ with HASH
// named by their content, cached for a year; so are exprs-X.js and
// pages-X.js there, X the first 24 hexadecimal digits of the SHA-256 of the
// file the handler serves as exprs.js or pages.js, which pages load (an X
// of other content answers 404). exprs.js and pages.js there, and every
// file at its plain path, are revalidated on every use, so a new build is
// picked up at once, and an unchanged file costs a 304. The code
// of the packages behind a directory's middleware is not in exprs.js,
// unless that middleware is marked publiccode: it is that directory's
// module, code-ID.js in the runtime directory, served only through the
// directory's whole middleware chain, private and revalidated on every use
// (CodeRequest tells such a request). The view of a page that passed the
// page check is a module there too, view-X.js, behind the middleware that
// guards its package's code, if any: served in development mode, for an
// ssr=false page, and for every page once ServerNavigation(false) turned
// views on; any other view answers 404 (view.go). Another HASH, an unknown name, or a name spelled with a
// percent-escape answers 404 with Cache-Control: no-store, as a guard's
// ErrorPage(404) refuses a module; the runtime's build probe alone,
// code-000000000000000000000000.js, adds the build in X-Templstack-Page
// (code.go). Files go
// gzip-compressed to a browser that accepts it. In development mode it
// answers 403 to a request for a name other than a local one (see
// TEMPLSTACK_DEV_HOSTS).
//
// Behind a reverse proxy, the proxy must pass on the Host header the
// browser sent, or the application must call TrustOrigin with the origin
// the browser sees: procedure calls and shard requests from browsers that
// send no Sec-Fetch-Site header are checked by comparing their Origin with
// Host, and are refused with 403 when the two differ.
//
// It panics, naming the page and the handle, for a registered page view
// with a handle that was never created once every package's init ran, or
// that the wire format cannot write (checkViews), and for generated code
// that names a file of a set no package registered (checkFiles).
func Assets() http.Handler {
	checkViews()
	checkFiles()
	startForms()
	calls, shards, streams, resources := newCallHandler(), newShardHandler(), newStreamHandler(), newResourceHandler()
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		// A request with an unsafe method from another site or origin gets
		// the one refusal before anything that reads the address or the
		// method, at an endpoint and a file alike.
		if refuseDevHost(rw, r) || refuseCrossSite(rw, r, crossOrigin, false, routeEndpoint, r.URL.Path) {
			return
		}
		shutdownOf(r) // the server's shutdown reaches its streams
		rw, r = install(rw, r)
		r, report := collectFailures(r)
		defer report()
		noteEntry(r)
		// Every name served here is plain ASCII without escapes, so a path
		// that escapes a character is no name: one spelling per file.
		if r.URL.EscapedPath() != r.URL.Path {
			notFound(rw, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, callPath) {
			calls.ServeHTTP(rw, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, streamPath) {
			streams.ServeHTTP(rw, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, shardPath) {
			shards.ServeHTTP(rw, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, resourcePath) {
			resources.ServeHTTP(rw, r)
			return
		}
		if r.URL.Path == livePath {
			serveLive(rw, r, crossOrigin)
			return
		}
		if r.URL.Path == detachPath {
			serveDetach(rw, r, crossOrigin)
			return
		}
		if r.URL.Path == namesPath {
			serveNames(rw, r, crossOrigin)
			return
		}
		if render.Dev && r.URL.Path == devEventsPath {
			serveDevEvents(rw, r)
			return
		}
		// A section's code, behind its middleware (code.go).
		if name, ok := codeAddress(r.URL); ok {
			serveCode(rw, r, name)
			return
		}
		// A page view, in development mode or once views navigate (view.go).
		if name, ok := viewAddress(r.URL); ok {
			serveView(rw, r, name)
			return
		}
		name, mounted := strings.CutPrefix(r.URL.Path, AssetsPath)
		if mounted && serveStyles(rw, r, name) {
			return
		}
		if mounted && name == workerFile { // no ServiceWorker wrapper answered it
			serveWorkerScript(rw, r, removerAsset(), true)
			return
		}
		// In the runtime directory a module is cached for a year: its URL
		// names the runtime.
		inner, inDir := strings.CutPrefix(name, runtimeDir()+"/")
		if inDir {
			name = inner
		}
		var file *asset
		cache := "no-cache"
		switch {
		case !mounted:
		case name == "exprs.js":
			file = exprsFor(r.Context())
		case name == "pages.js":
			file = pagesFor(r.Context())
		case inDir && generatedFile.MatchString(name):
			file, cache = namedFile(r.Context(), name), immutableCache
		default:
			file = staticAssets()[name]
			if inDir {
				cache = immutableCache
			}
		}
		if file == nil {
			notFound(rw, r)
			return
		}
		if !getOrHead(rw, r) {
			return
		}
		serveFile(rw, r, name, file, "text/javascript; charset=utf-8", cache)
	})
}

// generatedFile matches the content names of exprs.js and pages.js in the
// runtime directory (contentName).
var generatedFile = regexp.MustCompile(`^(?:exprs|pages)-[0-9a-f]{24}\.js$`)

// contentName returns the name of file, exprs.js or pages.js with stem
// "exprs" or "pages", by its content: stem-, the first 12 bytes in
// hexadecimal of its SHA-256 (its ETag), .js.
func contentName(stem string, file *asset) string {
	return stem + "-" + strings.Trim(file.etag, `"`)[:24] + ".js"
}

// namedFile returns the exprs.js or pages.js the handler of ctx serves
// whose content name is name, which generatedFile matches, or nil: a name
// of other content (an older build's, another tree's) is no file, so no
// cache keeps other bytes under it. The file compared is the one returned,
// and an asset never changes, so a table registered meanwhile cannot put
// other bytes under the name.
func namedFile(ctx context.Context, name string) *asset {
	stem, _, _ := strings.Cut(name, "-")
	file := pagesFor(ctx)
	if stem == "exprs" {
		file = exprsFor(ctx)
	}
	if contentName(stem, file) != name {
		return nil
	}
	return file
}

// runtimeDir is the runtime directory's name below AssetsPath:
// "runtime-" and the first 12 bytes in hex of a SHA-256 over the name and
// ETag of every embedded module. It changes only with the runtime, so a
// deploy that keeps the framework keeps the browser's cached modules.
var runtimeDir = sync.OnceValue(func() string {
	return "runtime-" + contentHash(staticAssets(), func(a *asset) string { return a.etag })
})

// getOrHead reports whether r is a GET or a HEAD, the methods a file is
// served to, and answers 405 to any other.
func getOrHead(rw http.ResponseWriter, r *http.Request) bool {
	if isGetOrHead(r) {
		return true
	}
	methodNotAllowed(rw, "GET, HEAD")
	return false
}

// runtimeFile returns the name of the file of the runtime directory that
// the path of u addresses, and whether names matches it: AssetsPath, the
// runtime directory, the name, spelled without escapes.
func runtimeFile(u *url.URL, names *regexp.Regexp) (string, bool) {
	name, ok := strings.CutPrefix(u.Path, AssetsPath+runtimeDir()+"/")
	return name, ok && names.MatchString(name) && u.EscapedPath() == u.Path
}

// notFound answers 404 with Cache-Control: no-store, so no cache keeps the
// 404 of a name that a newer server serves, such as another runtime
// directory or stylesheet hash. It is the answer a guard's ErrorPage(404)
// gives a code request, so an unknown name tells no guarded one.
func notFound(rw http.ResponseWriter, r *http.Request) {
	rw.Header().Set("Cache-Control", "no-store")
	http.NotFound(rw, r)
}
