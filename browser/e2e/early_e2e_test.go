//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

//go:embed earlyE2e.js
var earlyDriver string

// earlyRecorder is the shared recorder, which also records uncaught errors
// and unhandled rejections, and keeps every error of the tab across its
// document loads (sessionStorage): an error of the page left by a redirect
// counts.
const earlyRecorder = recorder + `globalThis.e2eErrors.push(...JSON.parse(sessionStorage.getItem("e2eErrors") ?? "[]"));
const keep = () => sessionStorage.setItem("e2eErrors", JSON.stringify(globalThis.e2eErrors));
addEventListener("error", (e) => { globalThis.e2eErrors.push("uncaught: " + e.message); keep(); });
addEventListener("unhandledrejection", (e) => { globalThis.e2eErrors.push("unhandled rejection: " + String(e.reason)); keep(); });
addEventListener("pagehide", keep);
`

// earlyRuns counts the runs of the form's function by mode, under earlyMu.
var (
	earlyMu   sync.Mutex
	earlyRuns = map[string]int{}
)

// earlyInput is what the form sends: the page it redirects to, from a hidden
// field.
type earlyInput struct {
	To string
}

var earlySave = ui.NewForm("e2eEarly.save", func(cx *ui.Cx, in earlyInput) error {
	mode, _, ok := strings.Cut(strings.TrimPrefix(in.To, "/early/"), "/")
	if !ok || !strings.HasPrefix(in.To, "/early/") {
		return ui.Invalid("To", "not a page of this test")
	}
	earlyMu.Lock()
	earlyRuns[mode]++
	earlyMu.Unlock()
	cx.Redirect(in.To)
	return nil
})

// earlyPage is page form, done or hop of mode (api, or history: the
// Navigation API hidden): the runtime, the form when there is one, with to
// as its destination, and the driver. Every page has the same head, so
// done can be shown in place.
func earlyPage(mode, name, to string) templ.Component {
	return inOrder(
		rawHTML(func(context.Context) string {
			head := `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Early</title><script src="/e2e/recorder.js"></script>`
			if mode == "history" {
				head += `<script src="/e2e/hide.js"></script>`
			}
			return head
		}),
		ui.Scripts(),
		rawHTML(func(ctx context.Context) string {
			body := `</head><body><h1 id="` + name + `">` + name + `</h1>`
			if to != "" {
				attrs := ""
				for _, kv := range ref.FormRef(ctx, earlySave).Items() {
					attrs += fmt.Sprintf(` %s="%s"`, kv.Key, html.EscapeString(fmt.Sprint(kv.Value)))
				}
				body += `<form` + attrs + `><input type="hidden" name="To" value="` + to + `"><button>Save</button></form>`
			}
			return body + `<script type="module" src="/e2e/early.js"></script></body></html>`
		}),
	)
}

// earlyGate holds the navigation module of a run that submits early: it
// opens once the form's function ran and its destination was requested, or
// fails the run after 10 seconds.
type earlyGate struct {
	mu         sync.Mutex
	ran, asked bool
	open       chan struct{}
	timedOut   bool
}

// mark records that the function ran (ran) or the destination was
// requested, and opens the gate once both happened.
func (g *earlyGate) mark(ran bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if ran {
		g.ran = true
	} else {
		g.asked = true
	}
	if g.ran && g.asked && g.open != nil {
		close(g.open)
		g.open = nil
	}
}

// held reports whether the gate failed the run.
func (g *earlyGate) held() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.timedOut
}

func (g *earlyGate) wait() {
	g.mu.Lock()
	open := g.open
	g.mu.Unlock()
	if open == nil {
		return
	}
	select {
	case <-open:
	case <-time.After(10 * time.Second):
		g.mu.Lock()
		g.timedOut = true
		g.mu.Unlock()
	}
}

// earlyServer serves the pages of mode, plain (a page of the list without
// the runtime), the runs of the form's function, and the runtime. With
// gated, navigate.js is held by the returned gate. The destination done
// answers after a second: the page that submitted stays on screen
// meanwhile.
func earlyServer(gated bool) (*http.ServeMux, *earlyGate) {
	earlyMu.Lock()
	clear(earlyRuns)
	earlyMu.Unlock()
	gate := &earlyGate{}
	if gated {
		gate.open = make(chan struct{})
	}
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	assets := ui.Assets()
	mux.HandleFunc(ui.AssetsPath, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == ui.AssetsPath+"navigate.js" {
			gate.wait()
		}
		assets.ServeHTTP(w, r)
	})
	mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/early/{}/form","/early/{}/done","/early/{}/hop","/early/{}/plain"];`))
	mux.Handle("/e2e/recorder.js", script(earlyRecorder))
	mux.Handle("/e2e/hide.js", script(hideNavigationAPI))
	mux.Handle("/e2e/early.js", script(earlyDriver))
	mux.HandleFunc("/e2e/runs", func(w http.ResponseWriter, r *http.Request) {
		earlyMu.Lock()
		defer earlyMu.Unlock()
		json.MarshalWrite(w, earlyRuns[r.URL.Query().Get("mode")])
	})
	mux.HandleFunc("/early/{mode}/plain", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Plain</title><script src="/e2e/recorder.js"></script></head>` +
			`<body><h1 id="plain">plain</h1><script type="module" src="/e2e/early.js"></script></body></html>`))
	})
	page := ui.Page(func(r *http.Request) templ.Component {
		mode, page := r.PathValue("mode"), r.PathValue("page")
		to := map[string]string{"form": "/early/" + mode + "/done", "hop": "/early/" + mode + "/plain"}[page]
		return earlyPage(mode, page, to)
	})
	mux.HandleFunc("/early/{mode}/{page}", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost:
			page.ServeHTTP(w, r)
			gate.mark(true)
			return
		case r.PathValue("page") == "done":
			gate.mark(false)
			time.Sleep(time.Second)
		}
		page.ServeHTTP(w, r)
	})
	return mux, gate
}

// TestEarlySubmitInTheBrowser submits a form whose function redirects as
// soon as the runtime took it, while navigate.js is still held back, then
// clicks its button twice in the same task and once more as soon as the
// POST was answered, while the destination takes a second: the redirect is
// not dropped, the page ends on the destination, loaded as a document, the
// function ran once, and nothing is reported. Under both navigation
// drivers.
func TestEarlySubmitInTheBrowser(t *testing.T) {
	for _, mode := range []string{"api", "history"} {
		t.Run(mode, func(t *testing.T) {
			mux, gate := earlyServer(true)
			seen := realTimeResult(t, mux, "/early/"+mode+"/form")
			if gate.held() {
				t.Error("navigate.js was held 10 seconds: the function did not run or its destination was not requested")
			}
			want := map[string]any{"path": "/early/" + mode + "/done", "document": true, "runs": 1.0, "readyAtSubmit": "none", "errors": []any{}}
			if !reflect.DeepEqual(seen, want) {
				t.Errorf("saw %v\nwant %v", seen, want)
			}
		})
	}
}

// TestRedirectToPlainPageInTheBrowser submits a form in place, once the
// runtime is ready, whose function redirects to a page of the list without
// the runtime: the destination loads as a document, and the navigation the
// driver started for it, aborted, leaves no promise unhandled.
func TestRedirectToPlainPageInTheBrowser(t *testing.T) {
	for _, mode := range []string{"api", "history"} {
		t.Run(mode, func(t *testing.T) {
			mux, _ := earlyServer(false)
			seen := realTimeResult(t, mux, "/early/"+mode+"/hop")
			// The runtime warns before it loads a page it cannot show in
			// place; that is the expected way here.
			if errors, ok := seen["errors"].([]any); ok {
				seen["errors"] = slices.DeleteFunc(errors, func(e any) bool {
					return strings.HasPrefix(fmt.Sprint(e), "warn: templstack: loading the page instead")
				})
			}
			want := map[string]any{"path": "/early/" + mode + "/plain", "document": true, "runs": 1.0, "readyAtSubmit": nil, "errors": []any{}}
			if !reflect.DeepEqual(seen, want) {
				t.Errorf("saw %v\nwant %v", seen, want)
			}
		})
	}
}
