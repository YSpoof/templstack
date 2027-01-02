package templgen

import (
	"strings"
	"testing"
)

// staticHead starts the sources of the tests of nested static marks.
const staticHead = `package p

import "github.com/yspoof/templstack/rx"

`

// scriptOf returns the part of the generated Go src that the browser gets:
// the table and the views its init registers.
func scriptOf(src string) string {
	_, script, _ := strings.Cut(src, "\nfunc init() {")
	return script
}

// Rule: a block marked //templstack:static inside a block the browser would
// render again stops the outer block, at any depth and through the components
// it calls and the children it gives them: the marked markup is in no emitted
// script.
func TestStaticMarkNested(t *testing.T) {
	const marked = "//templstack:static\n\tif n.Get() > 1 {\n\t\t<p>zebra</p>\n\t}\n"
	const list = "{{ list := rx.State(ctx, []string{\"a\"}) }}\n\t"
	const show = "\ntempl show(n rx.Signal[int]) {\n\t<div>\n\t" + marked + "\t</div>\n}\n"
	const frame = "\ntempl frame() {\n\t<div>{ children... }</div>\n}\n"
	const plain = "\ntempl show(name string) {\n\t//templstack:static\n\tif name != \"\" {\n\t\t<p>zebra</p>\n\t}\n}\n"
	for name, c := range map[string]struct{ body, more string }{
		"if":               {"if n.Get() > 0 {\n\t" + marked + "\t}", ""},
		"else if":          {"if n.Get() > 9 {\n\t\t<p>a</p>\n\t} else if n.Get() > 0 {\n\t" + marked + "\t}", ""},
		"else":             {"if n.Get() > 9 {\n\t\t<p>a</p>\n\t} else {\n\t" + marked + "\t}", ""},
		"case":             {"switch n.Get() {\n\t\tcase 1:\n\t" + marked + "\t}", ""},
		"default":          {"switch n.Get() {\n\t\tcase 1:\n\t\t\t<p>a</p>\n\t\tdefault:\n\t" + marked + "\t}", ""},
		"row":              {list + "for _, x := range list.Get() {\n\t\t<b>{ x }</b>\n\t" + marked + "\t}", ""},
		"in an element":    {"if n.Get() > 0 {\n\t\t<ul><li>\n\t" + marked + "\t</li></ul>\n\t}", ""},
		"in a plain if":    {"if n.Get() > 0 {\n\t\tif true {\n\t" + marked + "\t}\n\t}", ""},
		"a for":            {list + "if n.Get() > 0 {\n\t//templstack:static\n\tfor _, x := range list.Get() {\n\t\t<p>zebra { x }</p>\n\t}\n\t}", ""},
		"a switch":         {"if n.Get() > 0 {\n\t//templstack:static because\n\tswitch n.Get() {\n\t\tcase 1:\n\t\t\t<p>zebra</p>\n\t}\n\t}", ""},
		"reads no state":   {"if n.Get() > 0 {\n\t//templstack:static\n\tif true {\n\t\t<p>zebra</p>\n\t}\n\t}", ""},
		"called":           {"if n.Get() > 0 {\n\t\t@show(\"a\")\n\t}", plain},
		"called by called": {"if n.Get() > 0 {\n\t\t@outer()\n\t}", plain + "\ntempl outer() {\n\t@show(\"a\")\n}\n"},
		"children":         {"if n.Get() > 0 {\n\t\t@frame() {\n\t" + marked + "\t}\n\t}", frame},
		"component value":  {"if n.Get() > 0 {\n\t\t{{ c := show(\"a\") }}\n\t\t@c\n\t}", plain},
		"row's component":  {list + "for _, x := range list.Get() {\n\t\t@show(x)\n\t}", plain},
		"called, reactive": {"if n.Get() > 0 {\n\t\t@show(n)\n\t}", show},
	} {
		t.Run(name, func(t *testing.T) {
			src := staticHead + "templ Page() {\n\t{{ n := rx.State(ctx, 1) }}\n\t<b>{ n.Get() }</b>\n\t" + c.body + "\n}\n" + c.more
			_, files, warnings := generateSource(t, "static.templ", src)
			out := string(files["static_templ.go"])
			if script := scriptOf(out); strings.Contains(script, "zebra") {
				t.Errorf("the marked markup is in the script:\n%s", script)
			}
			if strings.Contains(out, "BlockOpen(") {
				t.Error("the outer block was built")
			}
			const want = "body holds a block marked //templstack:static, which only the server renders: the whole block stays on the server; move the marked block out of this one, or, to keep its markup out of public code (a page's view renders a marked block too), mark the page //templstack:server REASON or place the markup through a shard (at static.templ:"
			found := false
			for _, w := range warnings {
				found = found || strings.Contains(w.Error(), want)
			}
			if !found {
				t.Errorf("warnings %v, want one that says %q", warnings, want)
			}
		})
	}
}

// Rule: the mark stops only what holds it: a block beside it is built, and
// so is one inside the stopped block that does not hold it.
func TestStaticMarkBeside(t *testing.T) {
	src := staticHead + `templ Page() {
	{{ n := rx.State(ctx, 1) }}
	if n.Get() > 0 {
		//templstack:static
		if n.Get() > 1 {
			<p>zebra</p>
		}
		if n.Get() > 2 {
			<p>lion</p>
		}
	}
	if n.Get() > 3 {
		<p>tiger</p>
	}
}
`
	_, files, warnings := generateSource(t, "static.templ", src)
	script := scriptOf(string(files["static_templ.go"]))
	if strings.Contains(script, "zebra") || !strings.Contains(script, "lion") || !strings.Contains(script, "tiger") || len(warnings) != 1 {
		t.Errorf("warnings %v, script:\n%s", warnings, script)
	}
}

// Rule: a marked block of a page's view outside its blocks, in the page, in a
// component it calls or in children it gives, is rendered by the view, whose
// code holds the page's markup: there the mark makes it no block of its own.
func TestStaticMarkInView(t *testing.T) {
	const marked = "//templstack:static\n\tswitch n.Get() {\n\t\tcase 1:\n\t\t\t<p>zebra</p>\n\t}\n"
	for name, c := range map[string]struct{ body, more string }{
		"page":            {marked, ""},
		"element":         {"<div>\n\t" + marked + "\t</div>\n", ""},
		"plain if":        {"if true {\n\t" + marked + "\t}\n", ""},
		"called":          {"@show(n)\n", "\ntempl show(n rx.Signal[int]) {\n\t" + marked + "}\n"},
		"children":        {"@frame() {\n\t" + marked + "\t}\n", "\ntempl frame() {\n\t<div>{ children... }</div>\n}\n"},
		"component value": {"{{ c := show(n) }}\n\t@c\n", "\ntempl show(n rx.Signal[int]) {\n\t" + marked + "}\n"},
	} {
		t.Run(name, func(t *testing.T) {
			src := staticHead + "//templstack:page\ntempl Page() {\n\t{{ n := rx.State(ctx, 1) }}\n\t<b>{ n.Get() }</b>\n\t" + c.body + "}\n" + c.more
			_, files, warnings := generateSource(t, "static.templ", src)
			script := scriptOf(string(files["static_templ.go"]))
			_, view, built := strings.Cut(script, "RegisterView(")
			if !built || !strings.Contains(view, "zebra") || strings.Contains(view, "b.block(") || len(warnings) > 0 {
				t.Errorf("warnings %v, want a view that holds the switch, no block:\n%s", warnings, script)
			}
		})
	}
}

// Rule: a marked block inside a block of a page's view stops that block, and
// the page's verdict is its stop, of the class static.
func TestStaticMarkInBlockOfView(t *testing.T) {
	const marked = "//templstack:static\n\tif n.Get() > 1 {\n\t\t<p>zebra</p>\n\t}\n"
	for name, c := range map[string]struct{ body, more string }{
		"page":                 {"if n.Get() > 0 {\n\t" + marked + "\t}\n", ""},
		"called":               {"if n.Get() > 0 {\n\t\t@show(n)\n\t}\n", "\ntempl show(n rx.Signal[int]) {\n\t" + marked + "}\n"},
		"block of a component": {"@outer(n)\n", "\ntempl outer(n rx.Signal[int]) {\n\tif n.Get() > 0 {\n\t" + marked + "\t}\n}\n"},
	} {
		t.Run(name, func(t *testing.T) {
			src := staticHead + "//templstack:page\ntempl Page() {\n\t{{ n := rx.State(ctx, 1) }}\n\t<b>{ n.Get() }</b>\n\t" + c.body + "}\n" + c.more
			dir, _, _ := generateSource(t, "static.templ", src)
			g := sharedRun()
			g.CollectStops()
			files, warnings, err := g.Package(dir)
			if err != nil {
				t.Fatal(err)
			}
			if script := scriptOf(string(files["static_templ.go"])); strings.Contains(script, "zebra") || strings.Contains(script, "RegisterView(") {
				t.Errorf("the view or the block was written:\n%s", script)
			}
			if len(warnings) != 1 || !strings.Contains(warnings[0].Msg, "its body "+stopStatic) {
				t.Errorf("warnings %v, want the block's stop", warnings)
			}
			for key, v := range g.Verdicts() {
				stops := g.Stops(key)
				if !strings.HasPrefix(v.Stop, stopStatic) || len(stops) != 1 || stops[0].Class != "static" {
					t.Errorf("verdict %q, stops %v, want one of the class static", v.Stop, stops)
				}
			}
		})
	}
}
