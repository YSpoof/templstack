package treetest_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/treetest/components"
	"github.com/yspoof/templstack/ui/internal/treetest/features/misc"
	"github.com/yspoof/templstack/ui/internal/treetest/lan"
)

// The only test that serves entries without a tree's handler: the warning
// about them is once per process and names the first path.
func TestEntriesOutsideHandler(t *testing.T) {
	runs := misc.Runs.Load()
	mux := http.NewServeMux()
	mux.Handle("/about", ui.Page(func(*http.Request) templ.Component { return templ.Raw("about") }))
	mux.Handle("/reactive", ui.Page(func(*http.Request) templ.Component { return components.Live() }))
	mux.Handle(ui.AssetsPath, ui.Assets())
	if rw := submit(mux, "/about", "misc.contact", urlencoded, "Message=x"); rw.Code != 404 || misc.Runs.Load() != runs {
		t.Errorf("POST /about?_form=misc.contact: %d, ran %d; want 404", rw.Code, misc.Runs.Load()-runs)
	}
	if rw := get(mux, "/about"); rw.Code != 200 {
		t.Errorf("GET /about: %d", rw.Code)
	}
	warning := "was served without a route tree's Handler(): in a program with route trees it serves no procedure, stream, shard or form and no expressions; serve the tree's Handler() instead"
	if n := strings.Count(logs.String(), warning); n != 1 || !strings.Contains(logs.String(), `msg="ui: /about `+warning) {
		t.Errorf("%d warnings, want one naming /about: %s", n, logs.String())
	}
	if rw := get(mux, "/reactive"); rw.Code != 500 {
		t.Errorf("reactive page beside the handler: %d, want 500", rw.Code)
	}
	// A shard of lan placed by a page outside every tree's handler: no
	// tree to compare with, so the message names none.
	mux.Handle("/shard", ui.Page(func(*http.Request) templ.Component { return lan.List.Component() }))
	start := len(logs.String())
	if rw := get(mux, "/shard"); rw.Code != 500 || !strings.Contains(logs.String()[start:], `ui: shard \"lan.list\" is not served by this route tree; attach its package`) || strings.Contains(logs.String()[start:], "belongs to") {
		t.Errorf("shard of lan beside the handler: %d, log %q", rw.Code, logs.String()[start:])
	}
	if rw := call(mux, "admin.ban", signedIn); rw.Code != 404 {
		t.Errorf("hand-mounted ui.Assets: admin.ban: %d, want 404", rw.Code)
	}
	if got := get(mux, "/_templstack/pages.js").Body.String(); got != "export default null;\n" {
		t.Errorf("hand-mounted pages.js: %q", got)
	}
	if got := get(mux, "/_templstack/exprs.js").Body.String(); got != "import * as $ from \"./expr.js\";\nexport default {};\n" {
		t.Errorf("hand-mounted exprs.js: %q", got)
	}
	if rw := get(mux, "/_templstack/runtime.js"); rw.Code != 200 {
		t.Errorf("hand-mounted runtime.js: %d, want 200", rw.Code)
	}
	// The same in the runtime directory.
	dir := runtimeDirOf(t, webH)
	if got := get(mux, dir+"pages.js").Body.String(); got != "export default null;\n" {
		t.Errorf("hand-mounted %spages.js: %q", dir, got)
	}
	if got := get(mux, dir+"exprs.js").Body.String(); got != "import * as $ from \"./expr.js\";\nexport default {};\n" {
		t.Errorf("hand-mounted %sexprs.js: %q", dir, got)
	}
	// A page outside every tree's handler names the plain files, which any
	// handler serves, and preloads those.
	mux.Handle("/scripts", ui.Page(func(*http.Request) templ.Component { return ui.Scripts() }))
	if page := get(mux, "/scripts").Body.String(); strings.Contains(page, "data-templstack-exprs") || strings.Contains(page, "data-templstack-pages") ||
		!strings.Contains(page, `<link rel="modulepreload" href="`+dir+`exprs.js"><link rel="modulepreload" href="`+dir+`pages.js">`) {
		t.Errorf("page outside the handler: %s", page)
	}
	// It answers the content names of those empty files, not a tree's.
	for _, file := range []string{"exprs.js", "pages.js"} {
		if own := contentNameOf(mux, file); get(mux, dir+own).Code != 200 {
			t.Errorf("hand-mounted %s%s: %d", dir, own, get(mux, dir+own).Code)
		}
		if web := contentNameOf(webH, file); get(mux, dir+web).Code != 404 {
			t.Errorf("hand-mounted: web's %s%s: %d", dir, web, get(mux, dir+web).Code)
		}
	}
}

func TestDeclarationsOfNoTreeReported(t *testing.T) {
	call(webH, "lan.open", nil)
	call(webH, "lan.open", nil)
	logged := logs.String()
	const warning = "ui: these procedures, streams, resources, shards and forms belong to no route tree, so no route handler serves them: "
	if n := strings.Count(logged, warning); n != 1 {
		t.Fatalf("%d warnings, want 1: %s", n, logged)
	}
	line := logged[strings.Index(logged, warning):]
	line = line[:strings.IndexByte(line, '\n')]
	if !strings.Contains(line, "misc.contact, misc.ping, misc.stats") || !strings.Contains(line, "attach their packages with //templstack:attach") || strings.Contains(line, "c0c0") {
		t.Errorf("warning %q, want the names of misc sorted, the hint, no expression table", line)
	}
}

// httptest requests come from 192.0.2.1, a plain HTTP request from another
// machine: the first one through a generated handler warns, once.
func TestPlainHTTPReported(t *testing.T) {
	get(lanH, "/p/abc")
	get(webH, "/t/plain")
	const warning = `ui: Handler() serves plain HTTP to 192.0.2.1 for host \"example.com\" without ui.Hosts; wrap it with ui.Hosts(h, \"host:port\") against DNS rebinding`
	if n := strings.Count(logs.String(), warning); n != 1 {
		t.Errorf("%d warnings, want 1: %s", n, logs.String())
	}
	// Which requests warn is tested in package ui (TestPlainUnguarded).
}
