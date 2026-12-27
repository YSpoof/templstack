package templgen

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The route tree testdata/toolguard has the directory admin, behind
// middleware that guards code, and in it admin/_kit, which its walk leaves
// out and which is the root of a tree of its own without middleware. At run
// time the code of _kit is behind admin's middleware (package ui, chainFor),
// so the block of public that calls its component stays on the server: the
// block would hold the component's markup, public.
func TestTreeInSkippedDirectoryBelowGuard(t *testing.T) {
	const dir = "testdata/toolguard"
	g := NewRun()
	generateIn(t, g, dir+"/admin/_kit")
	files, warnings := generateIn(t, g, dir+"/public")
	const want = "whose code is behind the middleware of github.com/yspoof/templstack/internal/templgen/testdata/toolguard/admin"
	if len(warnings) != 1 || !strings.Contains(warnings[0], want) {
		t.Errorf("public: warnings %q, want one that holds %q", warnings, want)
	}
	if src := string(files["public_templ.go"]); strings.Contains(src, "BlockOpen(") {
		t.Errorf("public: its block renders the component of admin/_kit in the browser:\n%s", src)
	}
}

// The trees of a package are those of every route root at or above its
// directory, within its module.
func TestTreesOfEveryRootAbove(t *testing.T) {
	const page = "package p\n\n//templstack:page\ntempl Home() {\n\t<p>home</p>\n}\n"
	dir := tempModule(t, map[string]string{
		"app.templ":                    page,
		"admin/_tool/app.templ":        page,
		"admin/_tool/kit/kit.go":       "package kit\n",
		"admin/_tool/mod/go.mod":       "module example.com/mod\n",
		"admin/_tool/mod/app.templ":    page,
		"admin/_tool/mod/deep/deep.go": "package deep\n",
	})
	for pkg, want := range map[string][]string{
		"admin":                {""},
		"admin/_tool":          {"", "admin/_tool"},
		"admin/_tool/kit":      {"", "admin/_tool"},
		"admin/_tool/mod/deep": {"admin/_tool/mod"},
	} {
		var roots []string
		for _, rel := range want {
			roots = append(roots, filepath.Join(dir, rel))
		}
		if got := NewRun().treesOf(filepath.Join(dir, pkg)); !slices.Equal(got, roots) {
			t.Errorf("treesOf(%s) = %q, want %q", pkg, got, roots)
		}
	}
}

// A tree above the nearest root that does not generate stops the block: its
// middleware, which may guard the package, cannot be read.
func TestUnreadableTreeAboveNearestRoot(t *testing.T) {
	dir := tempModule(t, map[string]string{
		"site/app.templ":             "package site\n\n//templstack:page\ntempl Home() {\n\t<p>home</p>\n}\n",
		"site/editing.go":            "package site\n\nfunc (\n",
		"site/admin/_tool/app.templ": "package tool\n\n//templstack:page\ntempl Home() {\n\t<p>tool</p>\n}\n\ntempl Badge(s string) {\n\t<b>{ s }</b>\n}\n",
		"page/page.templ": "package page\n\nimport (\n\ttool \"example.com/fifo/site/admin/_tool\"\n\n\t. \"github.com/yspoof/templstack/rx\"\n)\n\n" +
			"templ Shown() {\n\t{{ shown := State(ctx, true) }}\n\tif shown.Get() {\n\t\t@tool.Badge(\"new\")\n\t}\n}\n",
	})
	g := NewRun()
	generateIn(t, g, dir+"/site/admin/_tool")
	files, warnings := generateIn(t, g, dir+"/page")
	if want := "whose route tree " + dir + "/site does not generate (see its error)"; len(warnings) != 1 || !strings.Contains(warnings[0], want) {
		t.Errorf("warnings %q, want one that holds %q", warnings, want)
	}
	if strings.Contains(string(files["page_templ.go"]), "BlockOpen(") {
		t.Error("the block renders the component in the browser")
	}
}
