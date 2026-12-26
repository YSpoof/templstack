package templgen

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// effectScopesSource is a template whose block calls a component in each
// branch of an if, in a row's loop and in a switch, declares no State and
// renders no children; %s is what the component's own if holds.
const effectScopesSource = `package scopes

import . "github.com/yspoof/templstack/rx"

templ Page(xs []string, on bool) {
	{{ n := State(ctx, 0) }}
	if n.Get() > 0 {
		if n.Get() > 1 {
			@note(n, on)
		} else {
			@note(n, on)
		}
		for _, x := range xs {
			<p>{ x }</p>
			@note(n, on)
		}
		switch n.Get() {
			case 5:
				@note(n, on)
		}
	}
}

templ note(n Signal[int], on bool) {
	if on {
		%s
		<b>b.effect(</b>
	}
}
`

// tableSource returns the JavaScript of the table that a generated file
// registers.
func tableSource(t *testing.T, src string) string {
	t.Helper()
	m := regexp.MustCompile(`RegisterScript\("[0-9a-f]{8}", ("(?:[^"\\]|\\.)*")\)`).FindStringSubmatch(src)
	if m == nil {
		t.Fatalf("no table in\n%s", src)
	}
	table, err := strconv.Unquote(m[1])
	if err != nil {
		t.Fatal(err)
	}
	return table
}

// scopeCalls matches the lines that open and close a scope.
var scopeCalls = regexp.MustCompile(`(?m)^ *b\.(?:enter(?:Call)?\((.*)\)|leave(?:Call)?\(\));\n`)

// entered returns the arguments of the calls of b.enter and b.enterCall in
// js, in order, and fails unless as many of b.leave and b.leaveCall close
// them.
func entered(t *testing.T, js string) string {
	t.Helper()
	var names []string
	open := 0
	for _, m := range scopeCalls.FindAllStringSubmatch(js, -1) {
		if m[1] == "" {
			open--
			continue
		}
		open++
		names = append(names, strings.Trim(m[1], `"`))
	}
	if open != 0 {
		t.Errorf("%d scopes left open in\n%s", open, js)
	}
	return strings.Join(names, " ")
}

// An Effect names the scopes around it, as a State does, in the component
// that holds it and in the block that calls the component, so that the
// browser tells its call sites apart (browser/blockRender.js b.effect), and
// its call says so; a block with neither names none, and its functions are
// otherwise the same.
func TestEffectScopes(t *testing.T) {
	table := func(body string) string {
		_, files, warnings := generateSource(t, "scopes.templ", fmt.Sprintf(effectScopesSource, body))
		if len(warnings) > 0 {
			t.Fatal(warnings)
		}
		return tableSource(t, string(files["scopes_templ.go"]))
	}
	with := table("@Effect(n.Get(), func(v int) { n.Set(v) })")
	if !regexp.MustCompile(`b\.effect\(.*, true\);\n`).MatchString(with) {
		t.Errorf("the Effect does not say that its scopes are named:\n%s", with)
	}
	const want = `i0b0 i0b0 i1b0 c2 i1b1 c3 l4 r" + String(i2), true c5 s6b0 c7`
	if got := entered(t, with); got != want {
		t.Errorf("the scopes of a block with an Effect are\n%s, want\n%s, in\n%s", got, want, with)
	}
	without := table("")
	if scopeCalls.MatchString(without) {
		t.Errorf("a block with neither state nor an Effect names scopes:\n%s", without)
	}
	// The functions of the component and of the block, without indentation
	// (a scope's end writes the text before it a level deeper), without
	// b.vary, which any call in a branch brings (statekeys.go markVarying),
	// and with the table's references by place: the Effect's two expressions
	// come first.
	plain := func(js string, first int) string {
		_, js, _ = strings.Cut(js, "[() => (b, ")
		js = regexp.MustCompile(`(?m)^ *(o \+= b\.effect|b\.vary)\(.*\n`).ReplaceAllString(scopeCalls.ReplaceAllString(js, ""), "")
		js = regexp.MustCompile(`"[0-9a-f]{8}\.([0-9]+)"`).ReplaceAllStringFunc(js, func(ref string) string {
			n, _ := strconv.Atoi(strings.Trim(ref[strings.Index(ref, "."):], `."`))
			return strconv.Itoa(n - first)
		})
		return regexp.MustCompile(`(?m)^ +`).ReplaceAllString(js, "")
	}
	if got, want := plain(with, 2), plain(without, 0); got != want {
		t.Errorf("without its scopes and its Effect the table is\n%s, want\n%s", got, want)
	}
}

// notFoundSource is a template whose block is %s, beside components with an
// Effect, with none, and one that renders the value it is given through
// ui.NotFound.
const notFoundSource = `package scopes

import (
	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
	"github.com/a-h/templ"
)

templ Page(xs []string) {
	{{ n := State(ctx, 0) }}
	%s
}

templ note(n Signal[int]) {
	@Effect(n.Get(), func(v int) { n.Set(v) })
}

templ plain(n Signal[int]) {
	<b>{ n.Get() }</b>
}

templ gone(c templ.Component) {
	@ui.NotFound(c)
}
`

// notFoundScopes returns the scopes that the functions of notFoundSource
// with block name, and fails when the generator warns.
func notFoundScopes(t *testing.T, block string) string {
	t.Helper()
	_, files, warnings := generateSource(t, "gone.templ", fmt.Sprintf(notFoundSource, block))
	if len(warnings) > 0 {
		t.Fatal(warnings)
	}
	return entered(t, tableSource(t, string(files["gone_templ.go"])))
}

// Two components given to ui.NotFound are two call sites for their Effects,
// given as a call, as a local that holds one, or through a component that
// gives it its parameter, which names a scope for whatever it is given;
// components without an Effect name no scope for it.
func TestNotFoundEffectScopes(t *testing.T) {
	for name, c := range map[string]struct{ then, other, scopes string }{
		"call":      {"@ui.NotFound(note(n))", "@ui.NotFound(note(n))", "i0b0 c1 i0b1 c2"},
		"local":     {"{{ v := note(n) }}\n@ui.NotFound(v)", "@ui.NotFound(note(n))", "i0b0 c1 i0b1 c2"},
		"parameter": {"@gone(note(n))", "@gone(note(n))", "c0 i0b0 c1 i0b1 c2"},
		"no effect": {"{{ v := plain(n) }}\n@ui.NotFound(v)", "@ui.NotFound(plain(n))", ""},
		"nil":       {"@ui.NotFound(plain(n))", "@ui.NotFound(nil)", ""},
	} {
		t.Run(name, func(t *testing.T) {
			if got := notFoundScopes(t, "if n.Get() > 0 {\n"+c.then+"\n} else {\n"+c.other+"\n}"); got != c.scopes {
				t.Errorf("the scopes are %q, want %q", got, c.scopes)
			}
		})
	}
}

// The Effect of a component of another package names the scopes of the
// block that calls it, though the block's own package shows none; a block
// that calls a component with neither names none. A row of a loop that is no
// list of rows takes its element's key as its scope. Any other takes its
// index, and says so, a row keyed inside a branch and one keyed through its
// component too, whose key the generator may be unable to express: the block
// builds all the same.
func TestForeignEffectScopes(t *testing.T) {
	const kit = `package kit

import . "github.com/yspoof/templstack/rx"

templ Note(n Signal[int]) {
	@Effect(n.Get(), func(v int) { n.Set(v) })
}

templ Plain(n Signal[int]) {
	<b>{ n.Get() }</b>
}

templ Item(n Signal[int], s string) {
	{{ k := s }}
	{{ k = k + "!" }}
	<li id={ k }>
		@Effect(n.Get(), func(v int) { n.Set(v) })
	</li>
}
`
	for name, c := range map[string]struct{ body, scopes string }{
		"effect": {"@kit.Note(n)", "i0b0 c1"},
		"plain":  {"@kit.Plain(n)", ""},
		"keyed through a component": {`<ul>
			for _, x := range xs {
				@kit.Item(n, x)
			}
			<li>last</li>
		</ul>
		<ol>
			for _, x := range xs {
				for _, y := range xs {
					@kit.Item(n, x + y)
				}
			}
		</ol>`, `i0b0 l1 r" + String(i2), true c2 l3 r" + String(i2), true l4 r" + String(i4), true c5`},
		"keyed": {`<ul>
			for _, x := range xs {
				for _, y := range xs {
					{{ k := x + y }}
					<li id={ k }>
						@kit.Note(n)
					</li>
				}
			}
		</ul>`, `i0b0 l1 r" + String(i2), true l2 r" + ((k) => k)(v_k) c3`},
		"keyed in a branch": {`<ul>
			for _, x := range xs {
				if x != "" {
					<li id={ x }>
						@kit.Note(n)
					</li>
				}
			}
		</ul>`, `i0b0 l1 r" + String(i2), true i2b0 c3`},
	} {
		t.Run(name, func(t *testing.T) {
			root, err := os.MkdirTemp("testdata", "effectscopes")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.RemoveAll(root) })
			dirs := []string{filepath.Join(root, "kit"), filepath.Join(root, "page")}
			for i, src := range []string{kit, `package page

import (
	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/internal/templgen/` + filepath.ToSlash(dirs[0]) + `"
)

templ Page(xs []string) {
	{{ n := State(ctx, 0) }}
	if n.Get() > 0 {
		` + c.body + `
	}
}
`} {
				if err := os.Mkdir(dirs[i], 0o777); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dirs[i], filepath.Base(dirs[i])+".templ"), []byte(src), 0o666); err != nil {
					t.Fatal(err)
				}
			}
			files, warnings := generateIn(t, NewRun(), dirs...)
			if len(warnings) > 0 {
				t.Fatal(warnings)
			}
			if got := entered(t, tableSource(t, string(files["page_templ.go"]))); got != c.scopes {
				t.Errorf("the scopes of the block are\n%s, want\n%s", got, c.scopes)
			}
		})
	}
}

// The rows of a list say that their key is an index where an Effect may run
// in them, also in the children a caller gives, and only there.
func TestIndexRowsMarked(t *testing.T) {
	const page = `package scopes

import . "github.com/yspoof/templstack/rx"

templ Page(xs []string) {
	{{ n := State(ctx, 0) }}
	if n.Get() > 0 {
		<ul>
			for _, x := range xs {
				<li%s>{ x }%s</li>
			}
		</ul>
	}
}

templ rows(xs []string) {
	for _, x := range xs {
		<b>{ x }</b>
		{ children... }
	}
}
`
	const effect = "@Effect(n.Get(), func(v int) { n.Set(v) })"
	for name, c := range map[string]struct{ key, body, row string }{
		"no effect":        {"", "", "b.row(o.length, String(i2));"},
		"effect":           {"", "\n" + effect + "\n", "b.row(o.length, String(i2), true);"},
		"keyed":            {" id={ x }", "\n" + effect + "\n", "b.row(o.length, ((x) => x)(v_x));"},
		"given an effect":  {"", "\n@rows(xs) {\n" + effect + "\n}\n", `b.enter("r" + String(i1), true);`},
		"given to nothing": {"", "\n@rows(xs)\n", `b.enter("r" + String(i1), true);`},
	} {
		_, files, warnings := generateSource(t, "rows.templ", fmt.Sprintf(page, c.key, c.body))
		if len(warnings) > 0 {
			t.Fatal(warnings)
		}
		if js := tableSource(t, string(files["rows_templ.go"])); !strings.Contains(js, c.row) {
			t.Errorf("%s: no %s in\n%s", name, c.row, js)
		}
	}
}
