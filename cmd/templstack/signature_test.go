package main

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"
)

// signatureTree writes a route tree whose page in package a calls a
// component of its own package, in another file, and components of package
// kit, with the generated files of a first run on disk.
func signatureTree(t *testing.T) (dir, kit string) {
	t.Helper()
	dir = scratch(t)
	kit = importPathOf(t, filepath.Join(dir, "kit"))
	writeFiles(t, dir, map[string]string{
		"app.templ":       "package site\n\n//templstack:page\ntempl Home() {\n\t<p>home</p>\n}\n",
		"kit/types.go":    "package kit\n\ntype Opts struct{ N int }\n",
		"kit/badge.templ": "package kit\n\ntempl Badge(label string) {\n\t<span>{ label }</span>\n}\n\ntempl Tag(o Opts) {\n\t<i>{ o.N }</i>\n}\n\ntempl Gone() {\n\t<b></b>\n}\n",
		"a/card.templ":    card("title string", "{ title }"),
		"a/page.templ":    "package a\n\nimport \"" + kit + "\"\n\n//templstack:page\ntempl Page() {\n\t@Card(\"a\")\n\t@kit.Badge(\"b\")\n\t@kit.Tag(kit.Opts{N: 1})\n\t@kit.Gone()\n}\n",
	})
	generateOK(t, dir)
	return dir, kit
}

// card is a component of package a with state, so its page's view renders
// it in the browser too.
func card(params, text string) string {
	return "package a\n\nimport \"github.com/yspoof/templstack/on\"\nimport . \"github.com/yspoof/templstack/rx\"\n\ntempl Card(" + params + ") {\n\t{{ count := State(ctx, 0) }}\n\t<div>" + text + " { count.Get() }</div>\n\t<button { on.Click(func() { count.Set(count.Get() + 1) })... }>+</button>\n}\n"
}

// A component's signature changes with its callers, in its own package and
// in another, a parameter type is renamed and a component removed with its
// call: one run generates it all from the templates, whatever the generated
// files on disk still declare, and a second run changes nothing.
func TestSignatureChangeGeneratesInOneRun(t *testing.T) {
	dir, kit := signatureTree(t)
	writeFiles(t, dir, map[string]string{
		"kit/types.go":    "package kit\n\ntype Options struct{ N int }\n",
		"kit/badge.templ": "package kit\n\ntempl Badge(label string, n int) {\n\t<span>{ label } { n }</span>\n}\n\ntempl Tag(o Options) {\n\t<i>{ o.N }</i>\n}\n",
		"a/card.templ":    card("title string, n int", "{ title } { n }"),
		"a/page.templ":    "package a\n\nimport \"" + kit + "\"\n\n//templstack:page\ntempl Page() {\n\t@Card(\"a\", 1)\n\t@kit.Badge(\"b\", 2)\n\t@kit.Tag(kit.Options{N: 3})\n}\n",
	})
	generateOK(t, dir)
	first := generated(t, dir)
	if !strings.Contains(string(first["kit/badge_templ.go"].content), "func Badge(label string, n int)") {
		t.Errorf("kit/badge_templ.go not regenerated:\n%s", first["kit/badge_templ.go"].content)
	}
	generateOK(t, dir)
	sameFiles(t, generated(t, dir), first)
}

// A call in hand-written Go that the new signature breaks stays an error,
// reported at the hand-written file, and nothing is written.
func TestSignatureChangeBreaksHandWrittenGo(t *testing.T) {
	dir, kit := signatureTree(t)
	writeFiles(t, dir, map[string]string{"a/use.go": "package a\n\nimport \"" + kit + "\"\n\nvar badge = kit.Badge(\"c\")\n"})
	generateOK(t, dir)
	before := generated(t, dir)
	writeFiles(t, dir, map[string]string{
		"kit/badge.templ": "package kit\n\ntempl Badge(label string, n int) {\n\t<span>{ label } { n }</span>\n}\n\ntempl Tag(o Opts) {\n\t<i>{ o.N }</i>\n}\n\ntempl Gone() {\n\t<b></b>\n}\n",
		"a/page.templ":    "package a\n\nimport \"" + kit + "\"\n\n//templstack:page\ntempl Page() {\n\t@Card(\"a\")\n\t@kit.Badge(\"b\", 2)\n\t@kit.Tag(kit.Opts{N: 1})\n\t@kit.Gone()\n}\n",
	})
	status, stderr := runIn(t, dir, "generate")
	if want := filepath.Join("a", "use.go") + ":5:26: not enough arguments in call to kit.Badge\n\thave (string)\n\twant (string, int)\n"; status != 1 || stderr != want {
		t.Errorf("status %d, standard error %q; want 1, %q", status, stderr, want)
	}
	// Package kit succeeded and is written; package a is not.
	onlyA := func(s snapshot) snapshot {
		maps.DeleteFunc(s, func(name string, _ fileStamp) bool { return !strings.HasPrefix(name, "a/") })
		return s
	}
	sameFiles(t, onlyA(generated(t, dir)), onlyA(before))
}
