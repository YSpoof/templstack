package templgen

import (
	"strings"
	"testing"
)

// A component of a package behind middleware that guards code that reads a
// handle of its package without a marker (a resource read where a variable
// is declared: no entry of its file's table) is refused where the guard
// does not run, as one whose read is a marker is (TestFormHandles): a page
// outside the guard has no view, directly and through a component that
// renders it, and a block there stays on the server. A static component of
// the guarded package is code of that package too: the page that renders
// it has no view either (TestOpenGuardedStaticComponentInPublicView), and
// so has a page that places a shard of the guarded package, alone or with
// a fallback of it: ui refuses the placement in a render that did not run
// the guard (checkPlacement).
func TestGuardedHandleWithoutMarker(t *testing.T) {
	const dir = "testdata/guardhandles"
	g := NewRun()
	generateIn(t, g, dir+"/admin/kit")
	_, warnings := generateIn(t, g, dir+"/public")
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/guardhandles/"
	verdicts := g.Verdicts()
	if v := verdicts[pkg+"public.Static"]; !strings.HasPrefix(v.Stop, "calls kit.Plain of the package "+pkg+"admin/kit, whose code is behind the middleware of "+pkg+"admin") {
		t.Errorf("Static: %q, want the view stopped by admin's middleware", v.Stop)
	}
	for _, page := range []string{"Island", "IslandWait"} {
		if v := verdicts[pkg+"public."+page]; !strings.HasPrefix(v.Stop, "places the shard kit.Secret of the package "+pkg+"admin/kit, which is behind the middleware of "+pkg+"admin") {
			t.Errorf("%s: %q, want the view stopped: the server places the shard only behind admin's middleware", page, v.Stop)
		}
	}
	for page, component := range map[string]string{"Reads": "kit.Profile", "Through": "kit.Card"} {
		want := "calls " + component + ", whose expressions are behind the middleware of " + pkg + "admin, which is not the code group of the page's view"
		if v := verdicts[pkg+"public."+page]; !strings.HasPrefix(v.Stop, want) {
			t.Errorf("%s: stop %q, want %q", page, v.Stop, want)
		}
	}
	want := "teaser.templ:12:5: reads state but is rendered once on the server; the browser cannot render it again because its body calls kit.Profile, " +
		"whose expressions are behind the middleware of " + pkg + "admin, which does not run for every page of this package"
	if len(warnings) != 1 || !strings.HasPrefix(warnings[0], want) {
		t.Errorf("warnings\n%s\nwant one starting\n%s", strings.Join(warnings, "\n"), want)
	}
}
