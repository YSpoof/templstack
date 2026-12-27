package templgen

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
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

// generatePair generates the package kit of the template kit and then the
// package page of the template page, whose import "KIT" is the first, without
// a warning, and returns the Go of each.
func generatePair(t *testing.T, kit, page string) (kitGo, pageGo string) {
	t.Helper()
	kitGo, pageGo, warnings := generateWarned(t, kit, page)
	if len(warnings) > 0 {
		t.Fatal(warnings)
	}
	return kitGo, pageGo
}

// generateWarned is generatePair for a page that may warn: it returns the
// page's warnings too.
func generateWarned(t *testing.T, kit, page string) (kitGo, pageGo string, warnings []string) {
	t.Helper()
	root, err := os.MkdirTemp("testdata", "effectscopes")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(root) })
	page = strings.Replace(page, `"KIT"`, strconv.Quote("github.com/yspoof/templstack/internal/templgen/"+filepath.ToSlash(root)+"/kit"), 1)
	g := NewRun()
	generate := func(name, src string) (string, []string) {
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0o777); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".templ"), []byte(src), 0o666); err != nil {
			t.Fatal(err)
		}
		files, warnings := generateIn(t, g, dir)
		return string(files[name+"_templ.go"]), warnings
	}
	if kitGo, warnings = generate("kit", kit); len(warnings) > 0 {
		t.Fatal(warnings)
	}
	pageGo, warnings = generate("page", page)
	return kitGo, pageGo, warnings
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
			_, page := generatePair(t, kit, `package page

import (
	. "github.com/yspoof/templstack/rx"
	"KIT"
)

templ Page(xs []string) {
	{{ n := State(ctx, 0) }}
	if n.Get() > 0 {
		`+c.body+`
	}
}
`)
			if got := entered(t, tableSource(t, page)); got != c.scopes {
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

// A block that stops before it comes to a component of a package whose
// generated files are stale warns, as it did before a block looked for an
// Effect in the values its calls are given (holdsEffect): that look raises no
// error, which only the builder does, at the call it renders, as a value of
// another call too.
func TestForeignStaleValue(t *testing.T) {
	const source = `package page

import (
	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"

	"github.com/yspoof/templstack/internal/templgen/testdata/foreignstale/kit"
)

var feed = ui.NewShard0("page.feed", Feed)

templ Feed() {
	<p>feed</p>
}

templ List() {
	{{ n := State(ctx, 1) }}
	if n.Get() > 0 {
		%s
	}
}
`
	_, files, warnings := generateSource(t, "page.templ", fmt.Sprintf(source, `@feed.Lazy(kit.Badge("new"))`))
	if len(warnings) != 1 || !strings.Contains(warnings[0].Msg, stopShardBlock) || strings.Contains(string(files["page_templ.go"]), "BlockOpen(") {
		t.Errorf("warnings %v, want one that the block %s, and no block", warnings, stopShardBlock)
	}
	dir, err := os.MkdirTemp("testdata", "stalevalue")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	for _, body := range []string{
		`@ui.NotFound(kit.Badge("new"))`,
		"{{ v := kit.Badge(\"new\") }}\n@ui.NotFound(v)",
	} {
		if err := os.WriteFile(filepath.Join(dir, "page.templ"), []byte(fmt.Sprintf(source, body)), 0o666); err != nil {
			t.Fatal(err)
		}
		if _, _, err := New().Package(dir); err == nil || !strings.Contains(err.Error(), "kit_templ.go is not what its template generates now") {
			t.Errorf("%s: got %v, want the refusal of the stale kit_templ.go", body, err)
		}
	}
}

// renderPair renders the block of page, which calls components of kit, as
// renderSlots does that of one package, the tables of both being loaded.
func renderPair(t *testing.T, kit, page string) [2]rendered {
	t.Helper()
	kitGo, pageGo := generatePair(t, kit, page)
	key := func(src string) string {
		return regexp.MustCompile(`RegisterScript\(("[0-9a-f]{8}")`).FindStringSubmatch(src)[1]
	}
	open := regexp.MustCompile(`BlockOpen\(ctx, \w+, "[0-9a-f]{8}\.(\d+)", n\)`).FindStringSubmatch(pageGo)
	if open == nil {
		t.Fatalf("no block of n alone in\n%s", pageGo)
	}
	module := func(name string) string {
		abs, err := filepath.Abs(filepath.Join("../../browser", name))
		if err != nil {
			t.Fatal(err)
		}
		return strconv.Quote((&url.URL{Scheme: "file", Path: abs}).String())
	}
	// slotsProgram names one table: kit's stands beside it, by its own key.
	keys := key(kitGo) + ", " + tableSource(t, kitGo) + "], [" + key(pageGo)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "--input-type=module", "-")
	cmd.Stdin = strings.NewReader(fmt.Sprintf(slotsProgram, module("expr.js"), module("blockRender.js"), tableSource(t, pageGo), keys, `["n"]`, open[1]))
	out, err := cmd.CombinedOutput()
	var renders [2]rendered
	if err != nil || json.Unmarshal(out, &renders) != nil {
		t.Fatalf("%v: %s\nof %s", err, out, tableSource(t, pageGo))
	}
	return renders
}

// An Effect changes no slot of a State beside it in the children a caller
// gives, nor in a component of another package: a render with n 1 and one
// with n 0 give the slots of the generator and the browser's code at
// 98faaaf34, before an Effect named its scopes (TestStateSlotsAsBeforeEffects).
func TestStateSlotsOfChildrenAndPackages(t *testing.T) {
	const kit = `package kit

import . "github.com/yspoof/templstack/rx"

templ Counter(n Signal[int]) {
	{{ m := State(ctx, 0) }}
	<i>{ m.Get() + n.Get() }</i>
}

templ Note(n Signal[int]) {
	@Effect(n.Get(), func(v int) { n.Set(v) })
}

templ Both(n Signal[int]) {
	{{ m := State(ctx, 0) }}
	<i>{ m.Get() }</i>
	@Effect(n.Get(), func(v int) { n.Set(v) })
}
`
	const page = `package page

import (
	. "github.com/yspoof/templstack/rx"
	"KIT"
)

templ Page() {
	{{ n := State(ctx, 1) }}
	%s
	@kit.Note(n)
}

templ box(n Signal[int]) {
	<div>{ children... }</div>
	@Effect(n.Get(), func(v int) { n.Set(v) })
}
`
	const given = "{{ m := State(ctx, 0) }}\n<i>{ m.Get() }</i>\n@Effect(n.Get(), func(v int) { n.Set(v) })\n"
	for name, c := range map[string]struct {
		block string
		slots [2]string
	}{
		"State in given children": {
			"if n.Get() > 0 {\n@box(n) {\n" + given + "}\n} else {\n@box(n)\n@box(n) {\n" + given + "}\n}",
			[2]string{`["i0b0","c1","c0"]#0`, `["i0b1","c3","c0"]#0`},
		},
		"State of another package": {
			"if n.Get() > 0 {\n@kit.Both(n)\n@kit.Note(n)\n} else {\n@kit.Note(n)\n@kit.Counter(n)\n@kit.Both(n)\n}",
			[2]string{`["i0b0","c1"]#0`, `["i0b1","c4"]#0 ["i0b1","c5"]#0`},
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
}
