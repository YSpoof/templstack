package templgen

import (
	"strings"
	"testing"
)

// A route tree that does not generate for a routing reason (a second page
// in one file) keeps the blocks that call components of the packages it
// attaches from rendering in the browser, and their warnings say that: the
// callee's route tree does not generate. They do not blame a middleware,
// none being the reason, and they do not repeat the tree's own error,
// which its own generation reports.
func TestUnreadableTreeWarningsBlameNoMiddleware(t *testing.T) {
	block := func(name, call string) string {
		return "templ " + name + "() {\n\t{{ shown := State(ctx, true) }}\n\tif shown.Get() {\n\t\t" + call + "\n\t}\n}\n"
	}
	const head = "package page\n\nimport (\n\t\"example.com/fifo/shared\"\n\n\t. \"github.com/yspoof/templstack/rx\"\n)\n\n"
	dir := tempModule(t, map[string]string{
		"shared/shared.templ": "package shared\n\ntempl Mark() {\n\t<i>mark</i>\n}\n",
		"page/one.templ":      head + block("One", "@shared.Mark()"),
		"page/two.templ":      head + block("Two", "@shared.Mark()"),
		"page/three.templ":    head + block("Three", "@shared.Mark()"),
		// A tree that attaches shared and holds a second page in one file.
		"tree/app.templ": "package tree\n\n//templstack:page\ntempl Home() {\n\t<p>home</p>\n}\n\n//templstack:page\ntempl Other() {\n\t<p>other</p>\n}\n",
		"tree/attach.go": "//templstack:attach example.com/fifo/shared\npackage tree\n",
	})
	g := NewRun()
	generateIn(t, g, dir+"/shared")
	_, warnings := generateIn(t, g, dir+"/page")
	if len(warnings) != 3 {
		t.Fatalf("warnings, want one for each of the three callers:\n%s", strings.Join(warnings, "\n"))
	}
	for _, w := range warnings {
		for _, want := range []string{
			"calls shared.Mark of the package example.com/fifo/shared, whose route tree " + dir + "/tree does not generate (see its error)",
		} {
			if !strings.Contains(w, want) {
				t.Errorf("warning lacks %q:\n%s", want, w)
			}
		}
		for _, bad := range []string{"behind the middleware", "a second page"} {
			if strings.Contains(w, bad) {
				t.Errorf("warning holds %q:\n%s", bad, w)
			}
		}
	}
}
