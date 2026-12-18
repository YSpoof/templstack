package templgen

import (
	"slices"
	"strings"
	"testing"
)

// Rule "the server mark on a component": a component marked
// //templstack:server is never built for the browser, and its body is not
// judged (it reads the request); a page or a block that calls it stops with
// how to place it as an island; -explain=all lists the component as
// //templstack:server.
func TestServerMarkedComponent(t *testing.T) {
	g := New()
	g.CollectStops()
	_, warns, err := g.Package("testdata/servermark")
	if err != nil {
		t.Fatal(err)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/servermark"
	const call = `calls Comments, which is marked //templstack:server, so the browser cannot render it; place it as an island: var comments = ui.NewShard1("servermark.comments", Comments) and @comments.Component(id), or mark the page //templstack:server`
	if got := g.Verdicts()[pkg+".Show"].Stop; got != call+" (at app.templ:22:3)" {
		t.Errorf("page: %q", got)
	}
	var texts []string
	for _, w := range warns {
		texts = append(texts, w.Error())
	}
	if want := "app.templ:23:5: reads state but is rendered once on the server; the browser cannot render it again because its body " + call + " (at app.templ:24:4)"; !slices.ContainsFunc(texts, func(s string) bool { return strings.Contains(s, want) }) {
		t.Errorf("block: warnings %q", texts)
	}
	if got := g.Stops(pkg + ".Comments"); len(got) != 1 || got[0].Text != StopServer || got[0].Class != "server" {
		t.Errorf("component's stops %+v", got)
	}
	for _, v := range g.ComponentVerdicts() {
		if v.Component == pkg+".Comments" && v.Stop != StopServer {
			t.Errorf("-explain's components: %+v", v)
		}
	}
	var classes []string
	for _, s := range g.Stops(pkg + ".Show") {
		classes = append(classes, s.Class+" "+s.Text[:min(len(s.Text), 40)])
	}
	if want := []string{"serverComponent calls Comments, which is marked //templs", "serverComponent calls Comments, which is marked //templs"}; !slices.Equal(classes, want) {
		t.Errorf("page's stops %q", classes)
	}
}

// A block and a page's view of package page that call kit.Comments, a
// component of another package of the module marked //templstack:server,
// stop as calls of a marked component of their own package do, with the
// hint for a caller of another package (servermarkhint_test.go).
// kit/kit_templ.go, which page type-checks against, is what the generator
// writes; UPDATE_GOLDEN=1 writes it.
func TestServerMarkedForeign(t *testing.T) {
	const dir = "testdata/servermarkforeign"
	g := NewRun()
	g.CollectStops()
	kit, _ := generateIn(t, g, dir+"/kit")
	golden(t, dir+"/kit/kit_templ.go", string(kit["kit_templ.go"]))
	if forms, ok := kit[FormsFile]; ok { // a marked component's forms are no one's
		t.Errorf("kit registers the forms of its marked component:\n%s", forms)
	}
	_, warns := generateIn(t, g, dir+"/page")
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/servermarkforeign/"
	const call = `calls kit.Comments, which is marked //templstack:server, so the browser cannot render it; place it as an island: declare it as a shard in package kit: var CommentsShard = ui.NewShard1("kit.comments", Comments), and place it with @kit.CommentsShard.Component(id), or mark the page //templstack:server`
	if got := g.Verdicts()[pkg+"page.Show"].Stop; got != call+" (at page.templ:15:3)" {
		t.Errorf("page: %q", got)
	}
	want := "page.templ:16:5: reads state but is rendered once on the server; the browser cannot render it again because its body " + call + " (at page.templ:17:4)"
	if !slices.ContainsFunc(warns, func(s string) bool { return strings.Contains(s, want) }) {
		t.Errorf("block: warnings %q", warns)
	}
}

// A page and a block that pass attributes holding a handler, the caller's
// marker, to a component marked //templstack:server stop as any call of a
// marked component does, at the call (pressed.templ).
func TestServerMarkedWithAttributes(t *testing.T) {
	g := New()
	g.CollectStops()
	_, warns, err := g.Package("testdata/servermark")
	if err != nil {
		t.Fatal(err)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/servermark"
	const call = "calls Badge, which is marked //templstack:server, so the browser cannot render it"
	if got := g.Verdicts()[pkg+".Pressed"].Stop; !strings.HasPrefix(got, call) || !strings.HasSuffix(got, "(at pressed.templ:23:3)") {
		t.Errorf("page: %q", got)
	}
	var texts []string
	for _, w := range warns {
		texts = append(texts, w.Error())
	}
	if !slices.ContainsFunc(texts, func(s string) bool {
		return strings.Contains(s, "pressed.templ:24:5: reads state but is rendered once on the server; the browser cannot render it again because its body "+call) && strings.Contains(s, "(at pressed.templ:25:4)")
	}) {
		t.Errorf("block: warnings %q", texts)
	}
	if got := g.Stops(pkg + ".Badge"); len(got) != 1 || got[0].Text != StopServer {
		t.Errorf("component's stops %+v", got)
	}
}
