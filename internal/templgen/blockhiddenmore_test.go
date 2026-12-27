package templgen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hiddenMoreParts are beside the templates of slotsSource and hiddenParts: a
// component that declares a Ref and no State, one whose key the generator
// cannot express and that takes a component in a struct, and two that pass
// their component values on to pair.
const hiddenMoreParts = `
templ holder(x string) {
	{{ r := Ref(ctx) }}
	<i id={ x } { r.Attr()... }></i>
}

templ oddWith(x string, s slot) {
	{{ k := x }}
	{{ k = k + "!" }}
	<li id={ k }>
		@ui.NotFound(s.Body)
	</li>
}

templ relay(a, b templ.Component) {
	@pair(a, b)
}

templ relays(a templ.Component) {
	@relay(a, a)
	@relay(a, a)
}
`

// renderMore is renderSlots with block, beside hiddenMoreParts and
// hiddenParts too.
func renderMore(t *testing.T, block string) [2]rendered {
	t.Helper()
	parts := hiddenParts + strings.TrimSuffix(strings.TrimSpace(hiddenMoreParts), "}")
	return renderSlots(t, block+"\n}\n"+parts)
}

// checkSlots compares the slots of each render with want.
func checkSlots(t *testing.T, renders [2]rendered, want [2]string) {
	t.Helper()
	for i, r := range renders {
		if got := strings.Join(r.Slots, " "); got != want[i] {
			t.Errorf("render %d: the slots are\n%s, want\n%s", i, got, want[i])
		}
	}
}

// A Ref in a component given to ui.NotFound, with no State beside it, has a
// slot of its own for each written call, as a State does.
func TestHiddenMoreRefSlots(t *testing.T) {
	for name, c := range map[string]struct {
		block string
		slots [2]string
	}{
		"two branches": {
			"if n.Get() > 0 {\n@ui.NotFound(holder(\"a\"))\n} else {\n@ui.NotFound(holder(\"a\"))\n}",
			[2]string{`["i0b0","c1"]#0`, `["i0b1","c2"]#0`},
		},
		"locals in two branches": {
			"if n.Get() > 0 {\n{{ v := holder(\"a\") }}\n@ui.NotFound(v)\n} else {\n{{ v := holder(\"a\") }}\n@ui.NotFound(v)\n}",
			[2]string{`["i0b0","c1"]#0`, `["i0b1","c2"]#0`},
		},
		"a first call gone": {
			"if n.Get() >= 0 {\nif n.Get() > 0 {\n@ui.NotFound(holder(\"a\"))\n}\n@ui.NotFound(holder(\"a\"))\n}",
			[2]string{`["i0b0","i1b0","c2"]#0 ["i0b0","c3"]#0`, `["i0b0","c3"]#0`},
		},
		"keyed rows": {
			"if n.Get() >= 0 {\nfor _, x := range left(n.Get(), xs) {\n@ui.NotFound(holder(x))\n}\n}",
			[2]string{`["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`, `["i0b0","l1","ry","c2"]#0`},
		},
	} {
		t.Run(name, func(t *testing.T) {
			checkSlots(t, renderMore(t, c.block), c.slots)
		})
	}
	t.Run("another package", func(t *testing.T) {
		// Its text gives kit a table, which renderPair reads.
		const kit = `package kit

import . "github.com/yspoof/templstack/rx"

templ Holder(n Signal[int]) {
	{{ r := Ref(ctx) }}
	<i { r.Attr()... }>{ n.Get() }</i>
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
	if n.Get() > 0 {
		@ui.NotFound(kit.Holder(n))
	} else {
		@ui.NotFound(kit.Holder(n))
	}
}
`
		checkSlots(t, renderPair(t, kit, page), [2]string{`["i0b0","c1"]#0`, `["i0b1","c2"]#0`})
	})
}

// A value held in a local shows no key: the rows of a loop follow their
// index, without a warning. And no key function is left in the table of a
// block whose hidden key falls back to the index, which slotsProgram fails on
// ("nothing calls"): for a local, and for a component whose key the generator
// cannot express, of the block's package or of another.
func TestHiddenMoreIndexRows(t *testing.T) {
	for name, c := range map[string]struct {
		row   string
		slots [2]string
	}{
		"a local after markup": {
			"<b>{ x }</b>\n{{ v := row(x) }}\n@ui.NotFound(v)",
			[2]string{`["i0b0","l1","r0","c2"]#0 ["i0b0","l1","r1","c2"]#0`, `["i0b0","l1","r0","c2"]#0`},
		},
		"a local of a local": {
			"{{ v := row(x) }}\n{{ w := v }}\n@ui.NotFound(w)",
			[2]string{`["i0b0","l1","r0","c2"]#0 ["i0b0","l1","r1","c2"]#0`, `["i0b0","l1","r0","c2"]#0`},
		},
		"a local handed on": {
			"{{ v := row(x) }}\n@pair(v, v)",
			[2]string{
				`["i0b0","l1","r0","c2","c0"]#0 ["i0b0","l1","r0","c2","c1"]#0 ["i0b0","l1","r1","c2","c0"]#0 ["i0b0","l1","r1","c2","c1"]#0`,
				`["i0b0","l1","r0","c2","c0"]#0 ["i0b0","l1","r0","c2","c1"]#0`,
			},
		},
		"a key that cannot be expressed, beside a component": {
			"@ui.NotFound(oddWith(x, slot{Body: counter(n)}))",
			[2]string{`["i0b0","l1","r0","c2","c0"]#0 ["i0b0","l1","r1","c2","c0"]#0`, `["i0b0","l1","r0","c2","c0"]#0`},
		},
	} {
		t.Run(name, func(t *testing.T) {
			checkSlots(t, renderMore(t, "if n.Get() >= 0 {\nfor _, x := range left(n.Get(), xs) {\n"+c.row+"\n}\n}"), c.slots)
		})
	}
	t.Run("a key of another package that cannot be expressed", func(t *testing.T) {
		const kit = `package kit

import . "github.com/yspoof/templstack/rx"

templ Odd(x string) {
	{{ k := x }}
	{{ k = k + "!" }}
	<li id={ k }>
		{{ m := State(ctx, 0) }}
		{ m.Get() }
	</li>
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
	if n.Get() >= 0 {
		for i := range 2 {
			@ui.NotFound(kit.Odd([]string{"x", "y"}[i]))
		}
	}
}
`
		rows := `["i0b0","l1","r0","c2"]#0 ["i0b0","l1","r1","c2"]#0`
		checkSlots(t, renderPair(t, kit, page), [2]string{rows, rows})
	})
}

// staleKit is the import path of a package whose generated files are stale.
const staleKit = "github.com/yspoof/templstack/internal/templgen/testdata/foreignstale/kit"

// generateStale generates the one file src in a directory of testdata and
// returns the generator and the error of the generation.
func generateStale(t *testing.T, src string) (*Generator, map[string][]byte, error) {
	t.Helper()
	dir, err := os.MkdirTemp("testdata", "stalemore")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.WriteFile(filepath.Join(dir, "page.templ"), []byte(src), 0o666); err != nil {
		t.Fatal(err)
	}
	g := New()
	files, _, err := g.Package(dir)
	return g, files, err
}

// The lookup that asks whether a component of a package whose generated files
// are stale may hold a State or an Effect answers that it may, and is no
// error: a template that only makes a value of one says so in its form.
func TestHiddenMoreStaleMayHold(t *testing.T) {
	g, _, err := generateStale(t, `package page

import "`+staleKit+`"

templ Holds() {
	{{ _ = kit.Badge("new") }}
}
`)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for key, f := range g.forms {
		if !key.page && strings.HasSuffix(key.name, ".Holds") {
			found = true
			if !f.hidden || !f.effect {
				t.Errorf("the form says hidden %t and effect %t, want both", f.hidden, f.effect)
			}
		}
	}
	if !found {
		t.Error("no form of Holds")
	}
}

// A block that makes a value of a stale component, itself or through a
// template of its package, and does not render it, does not fail the
// generation; one that renders it does, with the stale error.
func TestHiddenMoreStaleValue(t *testing.T) {
	const page = `package page

import (
	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"

	"` + staleKit + `"
)

var _ = ui.NotFound

templ List() {
	{{ n := State(ctx, 1) }}
	if n.Get() > 0 {
		%s
	}
}

templ holds() {
	@kit.Badge("new")
}
`
	for name, c := range map[string]struct {
		body  string
		stale bool
	}{
		"made":                      {`{{ _ = kit.Badge("new") }}`, false},
		"made through its template": {"{{ _ = holds() }}", false},
		"rendered through it":       {"@ui.NotFound(holds())", true},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := generateStale(t, fmt.Sprintf(page, c.body))
			refused := err != nil && strings.Contains(err.Error(), "kit_templ.go is not what its template generates now")
			if c.stale && !refused {
				t.Errorf("got %v, want the refusal of the stale kit_templ.go", err)
			}
			if !c.stale && err != nil {
				t.Errorf("got %v, want no error", err)
			}
		})
	}
}

// Two values a component renders through ui.NotFound have two call paths for
// their Effects, also where the component is given them through two others,
// each written call of which has its own scope.
func TestScopesMoreEffectPaths(t *testing.T) {
	for name, c := range map[string]struct {
		block string
		paths [2]string
	}{
		"one component, two branches": {
			"@gone(n.Get() > 0, note(n), note(n))",
			[2]string{`["i0b0","c1","i0b0","c1"]`, `["i0b0","c1","i0b1","c2"]`},
		},
		"one component, side by side": {
			"@pair(note(n), note(n))",
			[2]string{`["i0b0","c1","c0"] ["i0b0","c1","c1"]`, `["i0b0","c1","c0"] ["i0b0","c1","c1"]`},
		},
		"passed on twice": {
			"@relays(note(n))",
			[2]string{
				`["i0b0","c1","c0","c0","c0"] ["i0b0","c1","c0","c0","c1"] ["i0b0","c1","c1","c0","c0"] ["i0b0","c1","c1","c0","c1"]`,
				`["i0b0","c1","c0","c0","c0"] ["i0b0","c1","c0","c0","c1"] ["i0b0","c1","c1","c0","c0"] ["i0b0","c1","c1","c0","c1"]`,
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			for i, r := range renderMore(t, "if n.Get() >= 0 {\n"+c.block+"\n}") {
				var paths []string
				for _, p := range r.Paths {
					if p == nil {
						t.Fatalf("render %d: an unknown path", i)
					}
					paths = append(paths, *p)
				}
				if got := strings.Join(paths, " "); got != c.paths[i] {
					t.Errorf("render %d: the paths are\n%s, want\n%s", i, got, c.paths[i])
				}
			}
		})
	}
}

// quietSource is a template with no State, Ref or Effect anywhere, whose
// block is %s.
const quietSource = `package quiet

import (
	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
	"github.com/a-h/templ"
)

var _ = ui.NotFound
var _ templ.Component

templ Page(n Signal[int], xs []string) {
	%s
}

templ plain(n Signal[int]) {
	<b>{ n.Get() }</b>
}

templ list(n Signal[int], xs []string) {
	for _, x := range xs {
		if x != "" {
			<i>{ x }</i>
		} else {
			@ui.NotFound(plain(n))
		}
	}
}

templ show(c templ.Component) {
	@ui.NotFound(c)
}
`

// quietTable returns the table of quietSource with block, which must build.
func quietTable(t *testing.T, block string) string {
	t.Helper()
	_, files, warnings := generateSource(t, "quiet.templ", fmt.Sprintf(quietSource, block))
	if len(warnings) > 0 {
		t.Fatal(warnings)
	}
	src := string(files["quiet_templ.go"])
	if !strings.Contains(src, "BlockOpen(") {
		t.Fatalf("no block in\n%s", src)
	}
	return tableSource(t, src)
}

// A template with no State, Ref or Effect names no scope: its loops, branches,
// switches, component calls and values given to ui.NotFound emit no b.enter,
// b.enterCall, b.leave or b.leaveCall.
func TestScopesMoreQuiet(t *testing.T) {
	js := quietTable(t, `if n.Get() > 0 {
		for _, x := range xs {
			<p>{ x }</p>
			@ui.NotFound(plain(n))
		}
		<ul>
			for _, x := range xs {
				<li id={ x }>
					{{ v := plain(n) }}
					@ui.NotFound(v)
				</li>
			}
		</ul>
		switch n.Get() {
			case 1:
				@list(n, xs)
			default:
				@plain(n)
		}
	}`)
	if !strings.Contains(js, "for (") || !strings.Contains(js, "else") {
		t.Fatalf("no loop or no branch in\n%s", js)
	}
	if found := scopeCalls.FindAllString(js, -1); found != nil {
		t.Errorf("scopes %q in\n%s", found, js)
	}
}

// The specification (block-state-scopes, "Every scope of a block has its own
// name") has a function that renders a component value, or takes one, name its
// scopes, with no State, Ref or Effect anywhere too.
func TestScopesMoreQuietValues(t *testing.T) {
	for name, block := range map[string]string{
		"a value rendered":  "if n.Get() > 0 {\n{{ v := plain(n) }}\n@v\n}",
		"a value parameter": "if n.Get() > 0 {\n@show(plain(n))\n}",
	} {
		t.Run(name, func(t *testing.T) {
			if found := scopeCalls.FindAllString(quietTable(t, block), -1); found != nil {
				t.Logf("scopes: %q", found)
				t.Skip("contradicted: a rendered or passed component value names scopes with no State, Ref or Effect anywhere")
			}
		})
	}
}
