package templgen

import (
	"strings"
	"testing"
)

// The pages of testdata/mergeuses use the constructs of one change inside
// another's: a component marked //templstack:server stops a view that
// calls it in children, as a component value or as an island's fallback,
// and its shard's placement builds; templ.Raw among ui.Head's children
// stops; ctx given to ui.Head, Query, a resource and a shard's placement
// builds; a form builds on an ssr=false page, and a csr=false page with a
// form has no view.
func TestMergeUses(t *testing.T) {
	g := New()
	if _, _, err := g.Package("testdata/mergeuses"); err != nil {
		t.Fatal(err)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/mergeuses."
	const marked = `calls Secret, which is marked //templstack:server, so the browser cannot render it; place it as an island: var secret = ui.NewShard1("mergeuses.secret", Secret) and @secret.Component(id), or mark the page //templstack:server`
	want := map[string]string{
		"ChildrenServer": marked + " (at server.templ:28:4)",
		"ValueServer":    marked + " (at server.templ:36:8)",
		"FallbackServer": marked + " (at server.templ:43:3)",
		"IslandServer":   "",
		"HeadRaw":        "",
		"CtxAllowed":     "",
		"BrowserForm":    "",
		"ServerForm":     StopNoRuntime,
	}
	verdicts := g.Verdicts()
	for page, w := range want {
		v, ok := verdicts[pkg+page]
		switch {
		case !ok:
			t.Errorf("%s: no verdict", page)
		case page == "HeadRaw":
			if !strings.HasPrefix(v.Stop, "calls ui.Head with @templ.Raw among its children") {
				t.Errorf("%s: stop %q", page, v.Stop)
			}
		case v.Stop != w:
			t.Errorf("%s: stop %q, want %q", page, v.Stop, w)
		}
	}
}
