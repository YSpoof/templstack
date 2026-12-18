package templgen

// Questions of audit aud7, decided: a static component of a package whose
// code middleware guards stops a view that is not served through that
// middleware (test 1); a block of a component marked //templstack:server
// is still a block, public as any block's (test 2).

import (
	"strings"
	"testing"
)

// (1) A static component of a package behind middleware that guards code
// (no marker, so no table) is code of that package: a public page that
// calls it gets no view, which would hold the markup of the branch the
// server never rendered for that page, with a stop of its own class that
// names the component, its package and the middleware, and what to do.
// A page behind the same middleware keeps its view, so does one behind a
// guard nested below it; a page whose view is not served through the
// component's guard (one below it) stops.
func TestOpenGuardedStaticComponentInPublicView(t *testing.T) {
	const dir = "testdata/aud7open"
	g := NewRun()
	generateIn(t, g, dir+"/admin/kit", dir+"/admin/inner/ikit", dir+"/admin/page", dir+"/admin/inner")
	generateIn(t, g, dir+"/public")
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/aud7open/"
	if v, ok := g.views[pkg+"public.Static"]; ok && strings.Contains(v.source, "GUARDEDMARKUP") {
		t.Errorf("the public page's view holds the guarded component's hidden branch:\n%s", v.source)
	}
	verdicts := g.Verdicts()
	want := "calls kit.Plain of the package " + pkg + "admin/kit, whose code is behind the middleware of " + pkg + "admin, which does not guard the view of this page: " +
		"its markup would be public; mark the page //templstack:server REASON to render it on the server only, move the component to a package outside that middleware, or put this package behind it"
	stop, _, _ := strings.Cut(verdicts[pkg+"public.Static"].Stop, " (at ")
	if stop != want || classOf(stop) != "guardedCode" {
		t.Errorf("public.Static: %q (class %s), want\n%s", stop, classOf(stop), want)
	}
	for _, page := range []string{"admin/page.Same", "admin/inner.Nested"} {
		if v := verdicts[pkg+page]; v.Stop != "" || !strings.Contains(g.views[pkg+page].source, "GUARDEDMARKUP") {
			t.Errorf("%s: %q, want a view with kit.Plain", page, v.Stop)
		}
	}
	if v := verdicts[pkg+"admin/page.Below"]; !strings.Contains(v.Stop, "calls ikit.Inner of the package "+pkg+"admin/inner/ikit, whose code is behind the middleware of "+pkg+"admin/inner") {
		t.Errorf("admin/page.Below: %q, want the view stopped by inner's middleware", v.Stop)
	}
}

// (2) A component marked //templstack:server has no view of its own, but
// an if, for or switch of its body whose header reads state is still a
// block: its markup is in the file's table, as any block's is
// (docs/security.md), and no registration holds the component's own
// static markup.
func TestOpenMarkedComponentBlockInTable(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/aud7open/admin/kit")
	block := false
	for _, line := range strings.Split(string(files["kit_templ.go"]), "\n") {
		if strings.Contains(line, "RegisterScript(") && strings.Contains(line, "MARKEDBLOCK") {
			block = true
		}
		if strings.Contains(line, "Register") && strings.Contains(line, "MARKEDMARKUP") {
			t.Errorf("a registration holds the marked component's own markup:\n%.400s", line)
		}
	}
	if !block {
		t.Error("the table does not hold the block of the marked component")
	}
}
