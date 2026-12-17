//go:build e2e

package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	internalrender "github.com/yspoof/templstack/internal/render"
)

// viewModule matches the address of a page view's module.
var viewModule = regexp.MustCompile(`^/_templstack/runtime-[0-9a-f]+/view-[0-9a-f]{24}\.js$`)

// consoleErrors keeps what the page writes with console.error, in
// e2eConsole, before any of the runtime's modules runs.
const consoleErrors = `globalThis.e2eConsole = []; { const error = console.error; console.error = (...args) => { e2eConsole.push(args.map(String).join(" ")); error(...args); }; }`

// viewServer serves the example, counting the requests of view modules;
// alter changes a view module's text before it is sent.
func viewServer(t *testing.T, alter func(string) string) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	reset()
	var views atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !viewModule.MatchString(r.URL.Path) {
			Handler().ServeHTTP(w, r)
			return
		}
		views.Add(1)
		r.Header.Del("Accept-Encoding") // the text, to alter it
		rec := httptest.NewRecorder()
		Handler().ServeHTTP(rec, r)
		for k, v := range rec.Header() {
			w.Header()[k] = v
		}
		w.Header().Del("Content-Length")
		w.Header().Del("ETag")
		w.WriteHeader(rec.Code)
		w.Write([]byte(alter(rec.Body.String())))
	}))
	t.Cleanup(srv.Close)
	return srv, &views
}

// pageReports returns the development check's reports on the page, once
// the view module was loaded and the check had time to run.
func pageReports(c *cdp, views *atomic.Int64) string {
	c.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for views.Load() == 0 && time.Now().Before(deadline) {
		c.sleep(50 * time.Millisecond)
	}
	c.sleep(time.Second) // the check runs when the browser is idle
	return c.evaluate(`e2eConsole.filter((m) => m.startsWith("templstack: page")).join(" | ")`)
}

// In development the check of the posts page's view loads its module once
// and reports nothing: the view renders the region as the server did.
func TestViewCheckSilentInTheBrowser(t *testing.T) {
	t.Cleanup(internalrender.SwitchDev(true))
	srv, views := viewServer(t, func(s string) string { return s })
	c := openPageWith(t, srv.URL+"/", consoleErrors)
	if got := pageReports(c, views); got != `""` {
		t.Errorf("the check reported: %s", got)
	}
	if n := views.Load(); n != 1 {
		t.Errorf("%d requests of the view module, want 1", n)
	}
	c.noErrors()
}

// A view altered to differ from the server's region is reported once, at
// the first place that differs; the page still works.
func TestViewCheckReportsADifferenceInTheBrowser(t *testing.T) {
	t.Cleanup(internalrender.SwitchDev(true))
	srv, views := viewServer(t, func(s string) string {
		return strings.Replace(s, "<h1>Posts</h1>", "<h1>Postz</h1>", 1)
	})
	c := openPageWith(t, srv.URL+"/", consoleErrors)
	got := pageReports(c, views)
	if strings.Count(got, "templstack: page") != 1 || !strings.Contains(got, `templstack: page /: the browser renders it differently from the server: \"s</h1>`) {
		t.Errorf("the check reported: %s", got)
	}
	c.click(`#next`)
	c.waitFor(`document.querySelector("#page").textContent === "Page 2"`)
	c.noErrors()
}

// In production no view module is loaded and nothing is checked.
func TestNoViewInProductionInTheBrowser(t *testing.T) {
	t.Cleanup(internalrender.SwitchDev(false))
	srv, views := viewServer(t, func(s string) string { return s })
	c := openPageWith(t, srv.URL+"/", consoleErrors)
	c.sleep(time.Second)
	if n := views.Load(); n != 0 {
		t.Errorf("%d requests of a view module in production", n)
	}
	if got := c.evaluate(`e2eConsole.join(" | ")`); strings.Contains(got, "templstack: page") {
		t.Errorf("the check ran in production: %s", got)
	}
	c.noErrors()
}
