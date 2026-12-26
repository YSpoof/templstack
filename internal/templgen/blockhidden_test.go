package templgen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hiddenParts are beside the templates of slotsSource: the rows left with n,
// the last alone with n 0; rows whose key the generator cannot express, that
// hold a State no call shows, or that take a component in a struct or a
// function; and components that give a State to ui.NotFound themselves.
const hiddenParts = `
func left(n int, xs []string) []string {
	if n > 0 {
		return xs
	}
	return []string{"y"}
}

func loud(s string) string { return s + "!" }

templ rowOf(x string, s slot) {
	{{ m := State(ctx, 0) }}
	<li id={ x }>
		{ m.Get() }
		@ui.NotFound(s.Body)
	</li>
}

templ rowBy(x string, say func(s string) string, half float64) {
	{{ m := State(ctx, 0) }}
	<li id={ x }>{ say(x) } { half } { m.Get() }</li>
}

templ wrap(n Signal[int]) {
	@ui.NotFound(counter(n))
}

templ handOn(n Signal[int]) {
	@gone(true, counter(n), plain(n))
}

templ odd(x string, n Signal[int]) {
	{{ k := x }}
	{{ k = k + "!" }}
	<li id={ k }>
		@ui.NotFound(counter(n))
	</li>
}

templ item(x string, n Signal[int]) {
	<li id={ x }>
		@ui.NotFound(counter(n))
	</li>
}
`

// A State in a component given to ui.NotFound has a slot of its own for each
// written call, so that no render with n 0 gives it the slot another had with
// n 1: in two branches, after a call that is gone, in a component that gives
// it on or holds it in its body, and in a row, by the row's key where its
// element has one the generator can express, else by its index. A key it
// cannot express stops no block for it.
func TestHiddenStateSlots(t *testing.T) {
	for name, c := range map[string]struct {
		block string
		slots [2]string
	}{
		"a first call gone": {
			"if n.Get() >= 0 {\nif n.Get() > 0 {\n@ui.NotFound(counter(n))\n}\n@ui.NotFound(counter(n))\n}",
			[2]string{`["i0b0","i1b0","c2"]#0 ["i0b0","c3"]#0`, `["i0b0","c3"]#0`},
		},
		"held in the body of a call": {
			"if n.Get() > 0 {\n@wrap(n)\n} else {\n@plain(n)\n@wrap(n)\n}",
			[2]string{`["i0b0","c1","c0"]#0`, `["i0b1","c3","c0"]#0`},
		},
		"held in the body of a value": {
			"if n.Get() > 0 {\n@ui.NotFound(wrap(n))\n} else {\n@ui.NotFound(wrap(n))\n}",
			[2]string{`["i0b0","c1","c0"]#0`, `["i0b1","c2","c0"]#0`},
		},
		"handed on": {
			"if n.Get() > 0 {\n@handOn(n)\n} else {\n@handOn(n)\n}",
			[2]string{`["i0b0","c1","c0","i0b0","c1"]#0`, `["i0b1","c2","c0","i0b0","c1"]#0`},
		},
		"a keyed first row gone": {
			"if n.Get() >= 0 {\nfor _, x := range left(n.Get(), xs) {\n@ui.NotFound(row(x))\n}\n}",
			[2]string{`["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`, `["i0b0","l1","ry","c2"]#0`},
		},
		"a first row gone, keyed by its call": {
			"if n.Get() >= 0 {\nfor _, x := range left(n.Get(), xs) {\n<b>{ x }</b>\n@item(x, n)\n}\nfor _, x := range left(n.Get(), xs) {\n@item(x, n)\n<b>{ x }</b>\n}\n}",
			[2]string{
				`["i0b0","l1","r0","c2","c0"]#0 ["i0b0","l1","r1","c2","c0"]#0 ["i0b0","l3","rx","c4","c0"]#0 ["i0b0","l3","ry","c4","c0"]#0`,
				`["i0b0","l1","r0","c2","c0"]#0 ["i0b0","l3","ry","c4","c0"]#0`,
			},
		},
		"a row given a component in a struct": {
			"if n.Get() >= 0 {\nfor _, x := range left(n.Get(), xs) {\n@ui.NotFound(rowOf(x, slot{Body: plain(n)}))\n}\n}",
			[2]string{`["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`, `["i0b0","l1","ry","c2"]#0`},
		},
		"a row given a function": {
			"if n.Get() >= 0 {\nfor _, x := range left(n.Get(), xs) {\n@ui.NotFound(rowBy(x, loud, 0.5))\n}\n}",
			[2]string{`["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`, `["i0b0","l1","ry","c2"]#0`},
		},
		// With a State the generator sees, the row's key stopped the block at
		// 8f9561c29, which was rendered once on the server with a warning: "its
		// body has an expression the browser cannot run: composite literal of
		// type slots.slot with the field slot.Body of type templ.Component is
		// not supported in a reactive expression", and for the function "using
		// function loud except to call it is not supported in a reactive
		// expression".
		"a State seen in a row given a component in a struct": {
			"if n.Get() >= 0 {\nfor _, x := range left(n.Get(), xs) {\n@rowOf(x, slot{Body: plain(n)})\n}\n}",
			[2]string{`["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`, `["i0b0","l1","ry","c2"]#0`},
		},
		"a State seen in a row given a function": {
			"if n.Get() >= 0 {\nfor _, x := range left(n.Get(), xs) {\n@rowBy(x, loud, 0.5)\n}\n}",
			[2]string{`["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`, `["i0b0","l1","ry","c2"]#0`},
		},
		"a row keyed by a local": {
			"if n.Get() >= 0 {\nfor _, x := range left(n.Get(), xs) {\n{{ k := x }}\n@ui.NotFound(row(k))\n}\n}",
			[2]string{`["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`, `["i0b0","l1","ry","c2"]#0`},
		},
		// Its key is the call's, which a local no longer shows.
		"a row that is a local": {
			"if n.Get() >= 0 {\nfor _, x := range left(n.Get(), xs) {\n{{ v := row(x) }}\n@ui.NotFound(v)\n}\n}",
			[2]string{`["i0b0","l1","r0","c2"]#0 ["i0b0","l1","r1","c2"]#0`, `["i0b0","l1","r0","c2"]#0`},
		},
		"keyed rows in unkeyed rows": {
			"if n.Get() >= 0 {\nfor _, x := range xs {\nfor _, y := range left(n.Get(), xs) {\n@ui.NotFound(row(x + y))\n}\n}\n}",
			[2]string{
				`["i0b0","l1","r0","l2","rxx","c3"]#0 ["i0b0","l1","r0","l2","rxy","c3"]#0 ["i0b0","l1","r1","l2","ryx","c3"]#0 ["i0b0","l1","r1","l2","ryy","c3"]#0`,
				`["i0b0","l1","r0","l2","rxy","c3"]#0 ["i0b0","l1","r1","l2","ryy","c3"]#0`,
			},
		},
		"an unkeyed first row gone": {
			"if n.Get() >= 0 {\nfor range left(n.Get(), xs) {\n@ui.NotFound(counter(n))\n}\n}",
			[2]string{`["i0b0","l1","r0","c2"]#0 ["i0b0","l1","r1","c2"]#0`, `["i0b0","l1","r0","c2"]#0`},
		},
		"a key that cannot be expressed": {
			"if n.Get() >= 0 {\nfor _, x := range left(n.Get(), xs) {\n@odd(x, n)\n<b>{ x }</b>\n}\nfor _, x := range left(n.Get(), xs) {\n@ui.NotFound(odd(x, n))\n}\n}",
			[2]string{
				`["i0b0","l1","r0","c2","c0"]#0 ["i0b0","l1","r1","c2","c0"]#0 ["i0b0","l3","r0","c4","c0"]#0 ["i0b0","l3","r1","c4","c0"]#0`,
				`["i0b0","l1","r0","c2","c0"]#0 ["i0b0","l3","r0","c4","c0"]#0`,
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			for i, r := range renderSlots(t, c.block+"\n}\n"+strings.TrimSuffix(strings.TrimSpace(hiddenParts), "}")) {
				if got := strings.Join(r.Slots, " "); got != c.slots[i] {
					t.Errorf("render %d: the slots are\n%s, want\n%s", i, got, c.slots[i])
				}
			}
		})
	}
}

// The arguments of a row's call are read twice, for the row's key and for the
// row: a product of floating-point values among them is wrapped once in the
// Go, which the call evaluates once.
func TestHiddenKeyProducts(t *testing.T) {
	block := "if n.Get() >= 0 {\nfor _, x := range xs {\n@ui.NotFound(rowOf(x, slot{Body: half(b * b)}))\n}\n}\n}\n\ntempl half(v float64) {\n<b>{ v }</b>\n}\n"
	source := strings.Replace(fmt.Sprintf(slotsSource, "{{ b := 0.5 }}\n"+block+strings.TrimSuffix(strings.TrimSpace(hiddenParts), "}")), "\t{{ b := 0.5 }}", "\t{{ b := float64(len(xs)) }}", 1)
	_, files, warnings := generateSource(t, "slots.templ", source)
	if len(warnings) > 0 {
		t.Fatal(warnings)
	}
	src := string(files["slots_templ.go"])
	if strings.Count(src, "half(float64(b * b))") != 1 {
		t.Errorf("the product is not wrapped once in\n%s", src)
	}
}

// A component of another package says in its form that its body hides a State
// (componentForm.hidden): a block that calls it names the call's scope, as
// for one it gives to ui.NotFound or to a component that does; and so does
// its fingerprint.
func TestHiddenStateOfPackages(t *testing.T) {
	const kit = `package kit

import (
	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
	"github.com/a-h/templ"
)

templ Counter(n Signal[int]) {
	{{ m := State(ctx, 0) }}
	<i>{ m.Get() + n.Get() }</i>
}

templ Wrap(n Signal[int]) {
	@ui.NotFound(Counter(n))
}

templ Gone(c templ.Component) {
	@ui.NotFound(c)
}

templ Row(id string) {
	{{ m := State(ctx, 0) }}
	<li id={ id }>{ m.Get() }</li>
}
`
	const page = `package page

import (
	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
	"KIT"
)

templ Page() {
	{{ n := State(ctx, 1) }}
	%s
	@ui.NotFound(kit.Counter(n))
}
`
	for name, c := range map[string]struct {
		block string
		slots [2]string
	}{
		"body":  {"if n.Get() > 0 {\n@kit.Wrap(n)\n} else {\n@kit.Wrap(n)\n}", [2]string{`["i0b0","c1","c0"]#0`, `["i0b1","c2","c0"]#0`}},
		"value": {"if n.Get() > 0 {\n@ui.NotFound(kit.Counter(n))\n} else {\n@kit.Gone(kit.Counter(n))\n}", [2]string{`["i0b0","c1"]#0`, `["i0b1","c2","c0"]#0`}},
		"row": {
			"if n.Get() >= 0 {\nfor i := range 2 {\n@ui.NotFound(kit.Row(\"k\" + []string{\"x\", \"y\"}[i]))\n}\n}",
			[2]string{`["i0b0","l1","rkx","c2"]#0 ["i0b0","l1","rky","c2"]#0`, `["i0b0","l1","rkx","c2"]#0 ["i0b0","l1","rky","c2"]#0`},
		},
	} {
		t.Run(name, func(t *testing.T) {
			for i, r := range renderPair(t, kit, fmt.Sprintf(page, c.block)) {
				if got := strings.Join(r.Slots, " "); got != c.slots[i] {
					t.Errorf("render %d: the slots are\n%s, want\n%s", i, got, c.slots[i])
				}
			}
		})
	}
	g := New()
	f := &componentForm{source: `() => (b) => ""`}
	g.forms[formKey{"p.C", false}] = f
	seen := g.formPrint("p.C")
	f.hidden = true
	if g.formPrint("p.C") == seen {
		t.Error("the fingerprint of a form does not cover the State its body hides")
	}
}

// A State that is hidden stops nothing: a shard's block builds with it, a row
// without a key too, and a page's loop keeps its view, which names no scope;
// a State the generator sees beside it stops the row it stopped before,
// though the component given to ui.NotFound has a key.
func TestHiddenStateStopsNothing(t *testing.T) {
	const parts = `package slots

import (
	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

templ row(x string) {
	{{ m := State(ctx, 0) }}
	<li id={ x }>{ m.Get() }</li>
}

templ counter() {
	{{ m := State(ctx, 0) }}
	<i>{ m.Get() }</i>
}

templ wrap() {
	@ui.NotFound(counter())
}
`
	const shard = `
var board = ui.NewShard0("slots.board", Board)

templ Board() {
	{{ n := State(ctx, 1) }}
	if n.Get() > 0 {
		@%s()
	}
}
`
	const loop = `
templ Page(xs []string) {
	{{ n := State(ctx, 1) }}
	if n.Get() > 0 {
		for _, x := range xs {
			@ui.NotFound(row(x))
			%s
		}
	}
}
`
	for name, c := range map[string]struct{ source, stop string }{
		"a shard":                      {fmt.Sprintf(shard, "wrap"), ""},
		"a State seen in a shard":      {fmt.Sprintf(shard, "counter"), stopShardState},
		"a row":                        {fmt.Sprintf(loop, ""), ""},
		"a State seen beside it a row": {fmt.Sprintf(loop, "@counter()"), stopRowState},
	} {
		t.Run(name, func(t *testing.T) {
			_, files, warnings := generateSource(t, "slots.templ", parts+c.source)
			built := strings.Contains(string(files["slots_templ.go"]), "BlockOpen(")
			if c.stop == "" && (len(warnings) > 0 || !built) {
				t.Errorf("warnings %v, block %t, want a block and no warning", warnings, built)
			}
			if c.stop != "" && (len(warnings) != 1 || !strings.Contains(warnings[0].Msg, c.stop) || built) {
				t.Errorf("warnings %v, block %t, want one that it %s", warnings, built, c.stop)
			}
		})
	}
	t.Run("a page", func(t *testing.T) {
		dir, err := os.MkdirTemp("testdata", "hiddenpage")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.RemoveAll(dir) })
		const page = `
//templstack:page
templ Rows() {
	<ul>
		for _, x := range []string{"x", "y"} {
			@ui.NotFound(row(x))
		}
	</ul>
	@wrap()
}
`
		if err := os.WriteFile(filepath.Join(dir, "slots.templ"), []byte(parts+page), 0o666); err != nil {
			t.Fatal(err)
		}
		g := New()
		_, warnings, err := g.Package(dir)
		if err != nil || len(warnings) > 0 {
			t.Fatal(err, warnings)
		}
		view, ok := g.views["github.com/yspoof/templstack/internal/templgen/"+filepath.ToSlash(dir)+".Rows"]
		if !ok || scopeCalls.MatchString(view.source) {
			t.Errorf("view %t, want one that names no scope:\n%s", ok, view.source)
		}
	})
}
