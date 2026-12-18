package templgen

import "testing"

// The island hint of a call of a component of ANOTHER package marked
// //templstack:server spells what the caller's author can write: the shard
// is declared in the component's own package, which renders it, under an
// exported name, and placed from the caller by that handle; a component
// with more than three parameters keeps the sentence of the same-package
// hint. The marked components register no fingerprint of their forms:
// the kit has no forms file.
func TestServerMarkedForeignHint(t *testing.T) {
	const dir = "testdata/servermarkhint"
	g := NewRun()
	g.CollectStops()
	kit, _ := generateIn(t, g, dir+"/kit")
	golden(t, dir+"/kit/kit_templ.go", string(kit["kit_templ.go"]))
	if forms, ok := kit[FormsFile]; ok { // a marked template registers no fingerprint
		t.Errorf("kit: %s generated:\n%s", FormsFile, forms)
	}
	generateIn(t, g, dir+"/page")
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/servermarkhint/page."
	for page, want := range map[string]string{
		"CallsThree": `calls kit.Three, which is marked //templstack:server, so the browser cannot render it; place it as an island: declare it as a shard in package kit: var ThreeShard = ui.NewShard3("kit.three", Three), and place it with @kit.ThreeShard.Component(a, b, c), or mark the page //templstack:server (at page.templ:9:3)`,
		"CallsWide":  `calls kit.Wide, which is marked //templstack:server, so the browser cannot render it; place it as an island: a shard of Wide with at most three arguments (ui.NewShard0 to ui.NewShard3), or mark the page //templstack:server (at page.templ:16:3)`,
	} {
		if got := g.Verdicts()[pkg+page].Stop; got != want {
			t.Errorf("%s:\ngot  %q\nwant %q", page, got, want)
		}
	}
}
