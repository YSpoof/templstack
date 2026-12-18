package templgen

import (
	"slices"
	"strings"
	"testing"
)

// A route tree that does not parse stops only the blocks whose callee it
// may hold: a package of its own, or one its //templstack:attach
// directives name; a callee provably outside it renders in the browser. A
// tree whose file holds the directive's bytes only in a string attaches
// nothing, as the routes package reads it.
func TestUnreadableTreeStopsItsOwnCallees(t *testing.T) {
	const page = "package page\n\nimport (\n\t\"example.com/fifo/kit\"\n\t\"example.com/fifo/shared\"\n\n\t. \"github.com/yspoof/templstack/rx\"\n)\n\n" +
		"templ Kit() {\n\t{{ shown := State(ctx, true) }}\n\tif shown.Get() {\n\t\t@kit.Badge(\"new\")\n\t}\n}\n\n" +
		"templ Shared() {\n\t{{ shown := State(ctx, true) }}\n\tif shown.Get() {\n\t\t@shared.Mark()\n\t}\n}\n"
	dir := tempModule(t, map[string]string{
		"kit/kit.templ":       "package kit\n\ntempl Badge(s string) {\n\t<b>{ s }</b>\n}\n",
		"shared/shared.templ": "package shared\n\ntempl Mark() {\n\t<i>mark</i>\n}\n",
		"page/page.templ":     page,
		// A tree that attaches shared, mid-edit.
		"broken/app.templ":  "package broken\n\n//templstack:page\ntempl Home() {\n\t<p>home</p>\n}\n",
		"broken/attach.go":  "//templstack:attach example.com/fifo/shared\npackage broken\n",
		"broken/editing.go": "package broken\n\nfunc (\n",
		// A tree, mid-edit too, whose file holds the directive's bytes in
		// a string only.
		"fake/app.templ":  "package fake\n\n//templstack:page\ntempl Home() {\n\t<p>home</p>\n}\n",
		"fake/notes.go":   "package fake\n\nconst note = `\n//templstack:attach example.com/fifo/kit\n`\n",
		"fake/editing.go": "package fake\n\nfunc (\n",
	})
	g := NewRun()
	generateIn(t, g, dir+"/kit", dir+"/shared")
	_, warnings := generateIn(t, g, dir+"/page")
	if len(warnings) != 1 || !strings.Contains(warnings[0], "calls shared.Mark of the package example.com/fifo/shared, whose code is behind the middleware of the route tree "+dir+"/broken, which does not generate") {
		t.Errorf("warnings, want shared's block stopped by broken alone:\n%s", strings.Join(warnings, "\n"))
	}
	attaches := attachRoots(dir)
	if len(attaches) != 1 || !slices.Equal(attaches[dir+"/broken"], []string{"example.com/fifo/shared"}) {
		t.Errorf("the trees that attach: %v", attaches)
	}
}
