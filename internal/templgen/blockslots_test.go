package templgen

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

// slotsSource is a template whose block is %s, beside components with State,
// with an Effect, with both, and some that render the values they are given.
const slotsSource = `package slots

import (
	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
	"github.com/a-h/templ"
)

templ Page(xs []string) {
	{{ n := State(ctx, 1) }}
	%s
}

templ counter(n Signal[int]) {
	{{ m := State(ctx, 0) }}
	<i>{ m.Get() + n.Get() }</i>
}

templ note(n Signal[int]) {
	@Effect(n.Get(), func(v int) { n.Set(v) })
}

templ both(n Signal[int]) {
	{{ m := State(ctx, 0) }}
	<i>{ m.Get() }</i>
	@Effect(n.Get(), func(v int) { n.Set(v) })
}

templ row(x string) {
	{{ m := State(ctx, 0) }}
	<li id={ x }>{ m.Get() }</li>
}

templ rowBoth(x string, n Signal[int]) {
	{{ m := State(ctx, 0) }}
	<li id={ x }>{ m.Get() }</li>
	@Effect(n.Get(), func(v int) { n.Set(v) })
}

templ plain(n Signal[int]) {
	<b>{ n.Get() }</b>
}

type slot struct{ Body templ.Component }

templ gone(on bool, a, b templ.Component) {
	if on {
		@ui.NotFound(a)
	} else {
		@ui.NotFound(b)
	}
}

templ pair(a, b templ.Component) {
	@ui.NotFound(a)
	@ui.NotFound(b)
}

templ passed(on bool, a, b templ.Component) {
	@gone(on, a, b)
	@gone(on, b, a)
}

templ held(on bool, s slot) {
	if on {
		@ui.NotFound(s.Body)
	} else {
		{{ v := s.Body }}
		@ui.NotFound(v)
	}
}

templ either[T templ.Component](on bool, a, b T) {
	if on {
		@ui.NotFound(a)
	} else {
		@ui.NotFound(b)
	}
}

templ shown(on bool, a, b templ.Component) {
	if on {
		@a
	} else {
		@b
	}
}
`

// slotsProgram renders the block of a table twice, n being 1 and then 0, as
// block.js does, and writes for each render the names that the slots of its
// State calls get (browser/blockSlots.js blockState), read where they are
// kept, and the paths of its Effects.
const slotsProgram = `
globalThis.document ??= { baseURI: "http://localhost/" };
const $ = await import(%s);
const render = %s;
const { renderContext } = await import(render);
const { blockState } = await import(new URL("blockSlots.js", render));
const table = %s;
const ctx = { table: Object.fromEntries([[%s, table]]), token: "T", signals: new Map() };
const slots = blockState(ctx);
const out = [];
for (const n of [1n, 0n]) {
	const names = [];
	const set = Map.prototype.set;
	Map.prototype.set = function (key, value) {
		if (typeof key === "string" && /^\[.*\]#\d+$/.test(key)) names.push(key);
		return set.call(this, key, value);
	};
	slots.begin(null);
	const b = renderContext(ctx, slots);
	const signal = { get: () => n, peek: () => n, value: () => n };
	const captures = %s.map((name) => ({ n: signal, xs: ["x", "y"] })[name]);
	table[%s][0](...captures)(b);
	slots.end();
	Map.prototype.set = set;
	const live = [...b.live, ...b.lists.flat().flatMap((row) => row.live)];
	out.push({ slots: names, paths: live.filter((e) => "path" in e).map((e) => e.path ?? null) });
}
// A component's function that nothing in the tables calls is left over.
const sources = Object.values(ctx.table).flat().map(([fn]) => String(fn));
for (const [key, entries] of Object.entries(ctx.table)) {
	entries.forEach(([fn], i) => {
		const ref = '"' + key + "." + i + '"';
		if (String(fn).startsWith("() => (b") && !sources.some((s) => s.includes(ref))) throw new Error("nothing calls " + ref + ": " + fn);
	});
}
process.stdout.write(JSON.stringify(out));
`

// rendered is what slotsProgram writes for one render.
type rendered struct {
	Slots []string
	Paths []*string
}

// renderSlots generates slotsSource with block, which must build without a
// warning, and renders it with the browser's code.
func renderSlots(t *testing.T, block string) [2]rendered {
	t.Helper()
	src := generatedGo(t, "slots.templ", fmt.Sprintf(slotsSource, block))
	key := regexp.MustCompile(`RegisterScript\("([0-9a-f]{8})"`).FindStringSubmatch(src)
	open := regexp.MustCompile(`BlockOpen\(ctx, \w+, "[0-9a-f]{8}\.(\d+)"([^)]*)\)`).FindStringSubmatch(src)
	if key == nil || open == nil {
		t.Fatalf("no block in\n%s", src)
	}
	names, _ := json.Marshal(strings.FieldsFunc(open[2], func(r rune) bool { return r == ',' || r == ' ' }))
	return runSlots(t, tableSource(t, src), strconv.Quote(key[1]), string(names), open[1])
}

// runSlots runs slotsProgram with the browser's code: table is the JavaScript
// of the block's table, keys what stands for its key in the context's list of
// tables, names the JSON of the names of the block's captures, and block its
// number in the table.
func runSlots(t *testing.T, table, keys, names, block string) [2]rendered {
	t.Helper()
	module := func(name string) string {
		abs, err := filepath.Abs(filepath.Join("../../browser", name))
		if err != nil {
			t.Fatal(err)
		}
		return strconv.Quote((&url.URL{Scheme: "file", Path: abs}).String())
	}
	ctx, cancel := context.WithTimeout(t.Context(), testscale.Limit(time.Minute))
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "--input-type=module", "-")
	cmd.Stdin = strings.NewReader(fmt.Sprintf(slotsProgram, module("expr.js"), module("blockRender.js"), table, keys, names, block))
	out, err := cmd.CombinedOutput()
	var renders [2]rendered
	if err != nil || json.Unmarshal(out, &renders) != nil {
		t.Fatalf("%v: %s\nof %s", err, out, table)
	}
	return renders
}

// slotsBlocks are blocks of slotsSource with State, with what a render with
// n 1 and one with n 0 give: the names of the slots, and the paths of the
// Effects, "#0" being a row named by its index.
var slotsBlocks = []struct {
	name, block  string
	slots, paths [2]string
}{
	{"value in a loop", "if n.Get() >= 0 {\nfor _, x := range xs {\n@ui.NotFound(row(x))\n}\n}",
		[2]string{`["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`, `["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`},
		[2]string{``, ``}},
	{"value with an Effect in a loop", "if n.Get() >= 0 {\nfor _, x := range xs {\n@ui.NotFound(rowBoth(x, n))\n}\n}",
		[2]string{`["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`, `["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`},
		[2]string{`["i0b0","l1","rx","c2"] ["i0b0","l1","ry","c2"]`, `["i0b0","l1","rx","c2"] ["i0b0","l1","ry","c2"]`}},
	{"value with an Effect in keyed rows", "if n.Get() >= 0 {\n<ul>\nfor _, x := range xs {\n<li id={ x }>\n@ui.NotFound(both(n))\n</li>\n}\n</ul>\n}",
		[2]string{`["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`, `["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`},
		[2]string{`["i0b0","l1","rx","c2"] ["i0b0","l1","ry","c2"]`, `["i0b0","l1","rx","c2"] ["i0b0","l1","ry","c2"]`}},
	{"value in two branches", "if n.Get() > 0 {\n@ui.NotFound(counter(n))\n} else {\n@ui.NotFound(counter(n))\n}",
		[2]string{`["i0b0","c1"]#0`, `["i0b1","c2"]#0`},
		[2]string{``, ``}},
	{"value with an Effect in two branches", "if n.Get() > 0 {\n@ui.NotFound(both(n))\n} else {\n@ui.NotFound(both(n))\n}",
		[2]string{`["i0b0","c1"]#0`, `["i0b1","c2"]#0`},
		[2]string{`["i0b0","c1"]`, `["i0b1","c2"]`}},
	{"local with an Effect", "if n.Get() > 0 {\n{{ v := both(n) }}\n@ui.NotFound(v)\n} else {\n{{ v := both(n) }}\n@ui.NotFound(v)\n}",
		[2]string{`["i0b0","c1"]#0`, `["i0b1","c2"]#0`},
		[2]string{`["i0b0","c1"]`, `["i0b1","c2"]`}},
	{"parameter", "if n.Get() >= 0 {\n@gone(n.Get() > 0, counter(n), counter(n))\n}",
		[2]string{`["i0b0","c1","i0b0","c1"]#0`, `["i0b0","c1","i0b1","c2"]#0`},
		[2]string{``, ``}},
	{"parameter with an Effect", "if n.Get() >= 0 {\n@gone(n.Get() > 0, both(n), both(n))\n}",
		[2]string{`["i0b0","c1","i0b0","c1"]#0`, `["i0b0","c1","i0b1","c2"]#0`},
		[2]string{`["i0b0","c1","i0b0","c1"]`, `["i0b0","c1","i0b1","c2"]`}},
	{"generic parameter with an Effect", "if n.Get() >= 0 {\n@either(n.Get() > 0, both(n), both(n))\n}",
		[2]string{`["i0b0","c1","i0b0","c1"]#0`, `["i0b0","c1","i0b1","c2"]#0`},
		[2]string{`["i0b0","c1","i0b0","c1"]`, `["i0b0","c1","i0b1","c2"]`}},
	{"parameter passed on", "if n.Get() >= 0 {\n@passed(n.Get() > 0, both(n), counter(n))\n}",
		[2]string{`["i0b0","c1","c0","i0b0","c1"]#0 ["i0b0","c1","c1","i0b0","c1"]#0`, `["i0b0","c1","c0","i0b1","c2"]#0 ["i0b0","c1","c1","i0b1","c2"]#0`},
		[2]string{`["i0b0","c1","c0","i0b0","c1"]`, `["i0b0","c1","c1","i0b1","c2"]`}},
	{"parameter shown", "if n.Get() >= 0 {\n@shown(n.Get() > 0, both(n), counter(n))\n}",
		[2]string{`["i0b0","c1","i0b0","c1"]#0`, `["i0b0","c1","i0b1","c2"]#0`},
		[2]string{`["i0b0","c1","i0b0","c1"]`, ``}},
	{"parameters side by side", "if n.Get() >= 0 {\n@pair(both(n), counter(n))\n@pair(counter(n), both(n))\n}",
		[2]string{`["i0b0","c1","c0"]#0 ["i0b0","c1","c1"]#0 ["i0b0","c2","c0"]#0 ["i0b0","c2","c1"]#0`, `["i0b0","c1","c0"]#0 ["i0b0","c1","c1"]#0 ["i0b0","c2","c0"]#0 ["i0b0","c2","c1"]#0`},
		[2]string{`["i0b0","c1","c0"] ["i0b0","c2","c1"]`, `["i0b0","c1","c0"] ["i0b0","c2","c1"]`}},
	{"field", "if n.Get() >= 0 {\n@held(n.Get() > 0, slot{Body: both(n)})\n}",
		[2]string{`["i0b0","c1","i0b0","c1"]#0`, `["i0b0","c1","i0b1","c2"]#0`},
		[2]string{`["i0b0","c1","i0b0","c1"]`, `["i0b0","c1","i0b1","c2"]`}},
	{"calls in two branches", "if n.Get() > 0 {\n@counter(n)\n} else {\n@counter(n)\n}",
		[2]string{`["i0b0","c1"]#0`, `["i0b1","c2"]#0`},
		[2]string{``, ``}},
	{"calls with an Effect in two branches", "if n.Get() > 0 {\n@both(n)\n@note(n)\n} else {\n@note(n)\n@both(n)\n}",
		[2]string{`["i0b0","c1"]#0`, `["i0b1","c4"]#0`},
		[2]string{`["i0b0","c1"] ["i0b0","c2"]`, `["i0b1","c3"] ["i0b1","c4"]`}},
	{"calls with an Effect in a loop", "if n.Get() >= 0 {\nfor _, x := range xs {\n@rowBoth(x, n)\n}\n}",
		[2]string{`["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`, `["i0b0","l1","rx","c2"]#0 ["i0b0","l1","ry","c2"]#0`},
		[2]string{`["i0b0","l1","rx","c2"] ["i0b0","l1","ry","c2"]`, `["i0b0","l1","rx","c2"] ["i0b0","l1","ry","c2"]`}},
	{"State beside values with an Effect", "if n.Get() >= 0 {\n{{ m := State(ctx, 0) }}\n<i>{ m.Get() }</i>\n@ui.NotFound(both(n))\nswitch n.Get() {\ncase 1:\n@ui.NotFound(both(n))\n@counter(n)\ndefault:\n@counter(n)\n}\n}",
		[2]string{`["i0b0"]#0 ["i0b0","c1"]#0 ["i0b0","s2b0","c3"]#0 ["i0b0","s2b0","c4"]#0`, `["i0b0"]#0 ["i0b0","c1"]#0 ["i0b0","s2b1","c5"]#0`},
		[2]string{`["i0b0","c1"] ["i0b0","s2b0","c3"]`, `["i0b0","c1"]`}},
}

// An Effect changes no slot of a State, which a block names for the State
// alone: in a component it calls, or unseen in one given to ui.NotFound
// (hidesState), each written call has its own, and a row's follows its key,
// without a warning. The paths of two Effects, or of one Effect given in two
// places, are never equal, also where the component that renders them is given
// them.
func TestStateSlotsAsBeforeEffects(t *testing.T) {
	for _, c := range slotsBlocks {
		t.Run(c.name, func(t *testing.T) {
			for i, r := range renderSlots(t, c.block) {
				if got := strings.Join(r.Slots, " "); got != c.slots[i] {
					t.Errorf("render %d: the slots are\n%s, want\n%s", i, got, c.slots[i])
				}
				paths := make([]string, len(r.Paths))
				for j, p := range r.Paths {
					paths[j] = "unknown"
					if p != nil {
						paths[j] = *p
					}
				}
				if got := strings.Join(paths, " "); got != c.paths[i] {
					t.Errorf("render %d: the paths are\n%s, want\n%s", i, got, c.paths[i])
				}
			}
		})
	}
}

// A block of a shard whose component declares State stays on the server, as
// before, given to ui.NotFound or beside an Effect too; one with an Effect
// alone is built, and names its scopes for the Effect.
func TestShardEffectScopes(t *testing.T) {
	const source = `package slots

import (
	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

var board = ui.NewShard0("slots.board", Board)

templ Board() {
	{{ n := State(ctx, 1) }}
	if n.Get() > 0 {
		@ui.NotFound(%[1]s(n))
	} else {
		@%[1]s(n)
	}
}

templ counter(n Signal[int]) {
	{{ m := State(ctx, 0) }}
	<i>{ m.Get() }</i>
	@Effect(n.Get(), func(v int) { n.Set(v) })
}

templ note(n Signal[int]) {
	@Effect(n.Get(), func(v int) { n.Set(v) })
}
`
	_, files, warnings := generateSource(t, "slots.templ", fmt.Sprintf(source, "counter"))
	if len(warnings) != 1 || !strings.Contains(warnings[0].Msg, stopShardState) || strings.Contains(string(files["slots_templ.go"]), "BlockOpen(") {
		t.Errorf("State in a shard: warnings %v, want one that it %s, and no block", warnings, stopShardState)
	}
	js := tableSource(t, generatedGo(t, "slots.templ", fmt.Sprintf(source, "note")))
	if got, want := entered(t, js), "i0b0 c1 i0b1 c2"; got != want || strings.Contains(js, "b.enter(") {
		t.Errorf("the scopes of a shard's block are %q, want %q, for the Effect alone, in\n%s", got, want, js)
	}
}
