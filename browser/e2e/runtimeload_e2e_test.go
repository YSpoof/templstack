//go:build e2e

package e2e_test

import (
	"context"
	"maps"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/browser/e2e/uncaught"
	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/ui"
)

// TestRuntimeLoadRecovery (runtime-load-recovery): the server resets the
// connection of a module of the runtime's static graph, as a network change
// fails it (TestRuntimeFault, reset). Failing while the first document
// loads only, the page reloads once by itself (recover.js) and its runtime
// is ready; failing always, the page reloads once, then stays plain HTML:
// two document requests, not three. The server holds each document's body
// after its head until the module has failed, and 500 ms more for Chrome to
// see that: the module fails while the parser still waits, before the
// deferred scripts run. The error still reaches recover.js's listener, as the
// browser fires it in document order.
func TestRuntimeLoadRecovery(t *testing.T) {
	for _, tc := range []struct {
		name, module string
		always       bool
	}{
		{"runtime.js once", "runtime.js", false},
		{"style.js once", "style.js", false},
		{"style.js always", "style.js", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The module the server resets, and the runtime that needs it.
			uncaught.Expect(t, "failed to load", "/"+tc.module)
			uncaught.Expect(t, "failed to load", "/runtime.js")
			var documents atomic.Int32
			failed := make(chan struct{})
			markFailed := sync.OnceFunc(func() { close(failed) })
			page := ui.Page(func(*http.Request) templ.Component { return recoveryPage })
			mux := http.NewServeMux()
			mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
				documents.Add(1)
				rec := httptest.NewRecorder()
				page.ServeHTTP(rec, r)
				maps.Copy(w.Header(), rec.Header())
				w.WriteHeader(rec.Code)
				head, body, _ := strings.Cut(rec.Body.String(), "</head>")
				w.Write([]byte(head))
				http.NewResponseController(w).Flush()
				select {
				case <-failed:
				case <-r.Context().Done():
				}
				time.Sleep(500 * time.Millisecond)
				w.Write([]byte("</head>" + body))
			})
			assets := ui.Assets()
			mux.HandleFunc(ui.AssetsPath, func(w http.ResponseWriter, r *http.Request) {
				if path.Base(r.URL.Path) != tc.module || !tc.always && documents.Load() > 1 {
					assets.ServeHTTP(w, r)
					return
				}
				if conn, _, err := http.NewResponseController(w).Hijack(); err == nil {
					conn.Close()
					markFailed()
				}
			})
			server := loggedServer(t, mux)
			t.Cleanup(server.Close)
			t.Cleanup(server.CloseClientConnections)
			if !tc.always {
				c, stop := openPageFor(t, server.URL+"/", time.Minute)
				defer stop()
				if n, kind := documents.Load(), c.evaluate(`performance.getEntriesByType("navigation")[0].type`); n != 2 || kind != `"reload"` {
					t.Errorf("ready after %d document requests, the last a %s; want 2, a reload", n, kind)
				}
				return
			}
			c, stop := loadPage(t, server.URL+"/", time.Minute)
			defer stop()
			for start := time.Now(); documents.Load() < 2 && time.Since(start) < testscale.Limit(15*time.Second); {
				time.Sleep(25 * time.Millisecond)
			}
			// The second document may still be loading, and the first one
			// still on screen, or replaced under the question.
			for start := time.Now(); time.Since(start) < testscale.Limit(15*time.Second); time.Sleep(50 * time.Millisecond) {
				raw, refused := c.ask("Runtime.evaluate", map[string]any{"expression": `performance.getEntriesByType("navigation")[0].type + " " + document.readyState`})
				if refused != "" && refused != replaced {
					t.Fatalf("Runtime.evaluate: %s", refused)
				}
				if strings.Contains(string(raw), `"reload complete"`) {
					break
				}
			}
			time.Sleep(3 * time.Second) // a second reload would have come by now
			state := c.evaluate(`[document.readyState, document.documentElement.hasAttribute("data-templstack"), performance.getEntriesByType("navigation")[0].type, JSON.parse(sessionStorage.getItem("templstack.goneReloads")).length].join(" ")`)
			if n := documents.Load(); n != 2 || state != `"complete false reload 1"` {
				t.Errorf("%d document requests, the page %s; want 2, complete false reload 1: %s", n, state, c.notReady())
			}
		})
	}
}

// recoveryPage is a page with the runtime and nothing to bind.
var recoveryPage = inOrder(
	rawHTML(func(context.Context) string {
		return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Recovery</title><link rel="icon" href="data:,">`
	}),
	ui.Scripts(),
	rawHTML(func(context.Context) string { return `</head><body><p>plain</p></body></html>` }),
)
