//go:build e2e

package e2e_test

import (
	"context"
	"crypto/rand"
	_ "embed"
	"fmt"
	"html"
	"net/http"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed serviceworkerE2e.js
var serviceWorkerDriver string

//go:embed serviceworkerCspE2e.js
var serviceWorkerCspDriver string

// workerKey is the script key of the page's expression table: 0 calls
// e2eWorker.ping.
const workerKey = "e2e5b0"

var _ = ui.NewProc0("e2eWorker.ping", func(cx *ui.Cx) bool { return true })

func init() {
	gen.RegisterScript(workerKey, `[[(p) => async () => { (await p.call()); }, "p"]]`)
}

// workerPage is the page of the service-worker tests: the recorder, the
// runtime, a button that calls a procedure, and the driver, each script
// with the render's nonce when there is one.
func workerPage(driver string) templ.Component {
	nonce := func(ctx context.Context) string {
		if n := templ.GetNonce(ctx); n != "" {
			return ` nonce="` + n + `"`
		}
		return ""
	}
	return inOrder(
		rawHTML(func(ctx context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Worker</title><script src="/e2e/recorder.js"` + nonce(ctx) + `></script>`
		}),
		ui.Scripts(),
		rawHTML(func(ctx context.Context) string {
			marker := html.EscapeString(render.From(ctx).Marker(`e click ["e2eWorker.ping"]`))
			return `</head><body><button id="ping" data-ts-` + workerKey + `.0="` + marker + `">ping</button>` +
				`<script type="module" src="` + driver + `"` + nonce(ctx) + `></script></body></html>`
		}),
	)
}

func e2eScript(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(body))
	}
}

// TestServiceWorkerInTheBrowser: the built-in worker installs and
// precaches; a page boots from its cache while the server refuses the
// runtime's modules; after a deploy the page's call is answered 412, the
// page reloads through the old worker and gets the new build's exprs.js;
// the new worker replaces the cache; without the wrapper the worker removes
// itself and the caches.
// bumps numbers the tables /e2e/bump registers, across the runs of one
// process (-count): a key registered again with its source is no change.
var bumps atomic.Int64

func TestServiceWorkerInTheBrowser(t *testing.T) {
	var refuse, off atomic.Bool
	var refused atomic.Int64
	app := http.NewServeMux()
	app.Handle(ui.AssetsPath, ui.Assets())
	app.Handle("GET /{$}", ui.Page(func(*http.Request) templ.Component { return workerPage("/e2e/serviceworker.js") }))
	wrapped := ui.ServiceWorker(app, ui.Worker{PublicFiles: []string{"/e2e/icon.svg"}})

	mux := http.NewServeMux()
	mux.Handle("/e2e/recorder.js", e2eScript(recorder))
	mux.Handle("/e2e/serviceworker.js", e2eScript(serviceWorkerDriver))
	mux.HandleFunc("/e2e/icon.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		fmt.Fprint(w, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"/>`)
	})
	mux.HandleFunc("/e2e/refuse", func(w http.ResponseWriter, r *http.Request) { refuse.Store(r.URL.Query().Get("on") == "1") })
	mux.HandleFunc("/e2e/refused", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, refused.Load()) })
	mux.HandleFunc("/e2e/bump", func(w http.ResponseWriter, r *http.Request) {
		key := fmt.Sprintf("e2e5a%03x", bumps.Add(1))
		gen.RegisterScript(key, `[]`)
		fmt.Fprint(w, key) // only the new build's exprs.js holds it
	})
	mux.HandleFunc("/e2e/off", func(w http.ResponseWriter, r *http.Request) { off.Store(true) })
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		name, framework := strings.CutPrefix(r.URL.Path, ui.AssetsPath)
		if refuse.Load() && framework && !strings.HasPrefix(name, "serviceWorker") {
			// The network is gone for the runtime's modules.
			refused.Add(1)
			http.Error(w, "refused", http.StatusServiceUnavailable)
			return
		}
		if off.Load() {
			app.ServeHTTP(w, r)
			return
		}
		wrapped.ServeHTTP(w, r)
	})
	seen := realTimeResult(t, mux, "/")
	want := map[string]any{
		"announced": true, "installed": true, "precached": true, "scope": "/",
		"bootedFromCache": true, "controlled": true, "refused": 0.0,
		"reloadedByCall": true, "newBuild": true, "newExprs": true, "replaced": true,
		"announcedWithout": false, "removed": true,
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

// TestServiceWorkerUnderNoncePolicy registers the worker under the policy
// of examples/csp, sent with every answer, the worker's too: as it is (its
// 'strict-dynamic' admits the registration, a request no parser made), with
// worker-src 'self' added, and with worker-src 'none', which blocks it: the
// refusal is reported once, not left unhandled.
func TestServiceWorkerUnderNoncePolicy(t *testing.T) {
	for _, tc := range []struct {
		extra  string
		active bool
	}{{"", true}, {"; worker-src 'self'", true}, {"; worker-src 'none'", false}} {
		t.Run("extra="+tc.extra, func(t *testing.T) {
			app := http.NewServeMux()
			app.Handle(ui.AssetsPath, ui.Assets())
			app.Handle("GET /{$}", ui.Page(func(*http.Request) templ.Component { return workerPage("/e2e/serviceworkerCsp.js") }))
			app.Handle("/e2e/recorder.js", e2eScript(recorder))
			app.Handle("/e2e/serviceworkerCsp.js", e2eScript(serviceWorkerCspDriver))
			wrapped := ui.ServiceWorker(app, ui.Worker{})
			mux := http.NewServeMux()
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				nonce := rand.Text()
				w.Header().Set("Content-Security-Policy",
					"default-src 'none'; script-src 'nonce-"+nonce+"' 'strict-dynamic'; connect-src 'self'; "+
						"style-src 'self'; img-src 'self'; base-uri 'none'; form-action 'self'; object-src 'none'; frame-ancestors 'none'"+tc.extra)
				wrapped.ServeHTTP(w, r.WithContext(templ.WithNonce(r.Context(), nonce)))
			})
			seen := realTimeResult(t, mux, "/")
			if tc.active {
				if want := map[string]any{"active": true, "installed": true, "cacheKeys": 1.0, "violations": []any{}, "errors": []any{}}; !reflect.DeepEqual(seen, want) {
					t.Errorf("saw %v, want %v", seen, want)
				}
				return
			}
			errors, _ := seen["errors"].([]any)
			violations, _ := seen["violations"].([]any)
			if seen["active"] != false || len(errors) != 1 || !strings.HasPrefix(fmt.Sprint(errors[0]), "error: templstack: the service worker did not register") ||
				len(violations) != 1 || !strings.HasPrefix(fmt.Sprint(violations[0]), "worker-src ") {
				t.Errorf("blocked worker: saw %v", seen)
			}
		})
	}
}

// TestOwnServiceWorkerInTheBrowser: an author's worker, a module that
// imports the build module, installs and precaches what it lists.
func TestOwnServiceWorkerInTheBrowser(t *testing.T) {
	const own = `import { buildFiles, publicFiles, version } from "./serviceWorkerBuild.js";
self.addEventListener("install", (event) => event.waitUntil(caches.open("own-" + version).then((cache) => cache.addAll([...buildFiles, ...publicFiles]))));
`
	app := http.NewServeMux()
	app.Handle(ui.AssetsPath, ui.Assets())
	app.Handle("GET /{$}", ui.Page(func(*http.Request) templ.Component { return workerPage("/e2e/serviceworkerCsp.js") }))
	app.Handle("/e2e/recorder.js", e2eScript(recorder))
	app.Handle("/e2e/serviceworkerCsp.js", e2eScript(serviceWorkerCspDriver))
	mux := http.NewServeMux()
	mux.Handle("/", ui.ServiceWorker(app, ui.Worker{Source: own, PublicFiles: []string{"/e2e/recorder.js"}}))
	seen := realTimeResult(t, mux, "/")
	if want := map[string]any{"active": true, "installed": true, "cacheKeys": 1.0, "violations": []any{}, "errors": []any{}}; !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

//go:embed serviceworkerClearE2e.js
var serviceWorkerClearDriver string

// TestServiceWorkerLeavesNetworkPages: a page listed in Worker.Network,
// whose answer carries Clear-Site-Data, loads while the built-in worker
// controls the tab, runs once, and the worker is gone after it. Chrome
// honours the header on http://127.0.0.1 as on localhost: the registration,
// Cache Storage and local and session storage are empty as the page runs.
// Without Network the navigation never finished in this harness: its
// navigation preload reached the handler and the page's script never ran.
// A navigation that leaves while the runtime's registration after a load
// still runs gets the worker installed again after the clearing, so the
// driver waits for that job first.
func TestServiceWorkerLeavesNetworkPages(t *testing.T) {
	app := http.NewServeMux()
	app.Handle(ui.AssetsPath, ui.Assets())
	app.Handle("GET /{$}", ui.Page(func(*http.Request) templ.Component { return workerPage("/e2e/serviceworkerClear.js") }))
	app.Handle("/e2e/recorder.js", e2eScript(recorder))
	app.Handle("/e2e/serviceworkerClear.js", e2eScript(serviceWorkerClearDriver))
	// The mux redirects /cleanup to /cleanup/: both slash forms are left.
	// The page runs once: the wrapper answers its navigation preloads.
	var runs atomic.Int64
	app.HandleFunc("/e2e/runs", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, runs.Load()) })
	app.HandleFunc("GET /cleanup/", func(w http.ResponseWriter, r *http.Request) {
		runs.Add(1)
		w.Header().Set("Clear-Site-Data", `"cache", "storage"`)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Cleanup</title></head>`+
			`<body><p id="done">cleaned</p><script type="module" src="/e2e/serviceworkerClear.js"></script></body></html>`)
	})
	mux := http.NewServeMux()
	mux.Handle("/", ui.ServiceWorker(app, ui.Worker{Network: []string{"/cleanup"}}))
	seen := realTimeResult(t, mux, "/")
	if want := map[string]any{"path": "/cleanup/", "text": "cleaned", "unregistered": true, "runs": 1.0}; !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

//go:embed serviceworkerDevE2e.js
var serviceWorkerDevDriver string

// TestServiceWorkerRemovedInDevelopment: a worker a production run left on
// the port is removed at the first page load in development mode, where
// the built-in worker is not registered.
func TestServiceWorkerRemovedInDevelopment(t *testing.T) {
	t.Cleanup(render.SwitchDev(false))
	var dev atomic.Bool
	app := http.NewServeMux()
	app.Handle(ui.AssetsPath, ui.Assets())
	app.Handle("GET /{$}", ui.Page(func(*http.Request) templ.Component { return workerPage("/e2e/serviceworkerDev.js") }))
	app.Handle("/e2e/recorder.js", e2eScript(recorder))
	app.Handle("/e2e/serviceworkerDev.js", e2eScript(serviceWorkerDevDriver))
	app.HandleFunc("/e2e/dev", func(w http.ResponseWriter, r *http.Request) { dev.Store(true) })
	wrapped := ui.ServiceWorker(app, ui.Worker{})
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// The switch happens between requests, as between two runs.
		render.SwitchDev(dev.Load())
		wrapped.ServeHTTP(w, r)
	})
	seen := realTimeResult(t, mux, "/")
	if want := map[string]any{"installed": true, "announcedInDevelopment": false, "removed": true, "errors": []any{}}; !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}
