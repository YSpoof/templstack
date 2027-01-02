package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// libSet is a package whose function and component give their parameter on to
// kit's Tell, neither of which sets it itself.
const libSet = `package lib

import (
	"github.com/a-h/templ"
	. "github.com/yspoof/templstack/rx"
	%KIT
)

// Sections gives p on.
func Sections(p Signal[bool]) []templ.Component { return []templ.Component{kit.Tell(p)} }

templ Wrap(p Signal[bool]) {
	@kit.Tell(p)
}
`

// wrapSet is libSet with the component alone, and wrapWarns the start of the
// warning at it (setLines).
const (
	wrapSet = `package lib

import (
	. "github.com/yspoof/templstack/rx"
	%KIT
)

templ Wrap(p Signal[bool]) {
	@kit.Tell(p)
}
`
	wrapWarns = "lib/lib.templ:9:3: warning: kit.Tell(p) runs"
)

// checkSets runs templstack generate args in dir and compares what it says of
// sets (setLines) with want; the run fails when a line of want is an error.
func checkSets(t *testing.T, dir string, want []string, args ...string) {
	t.Helper()
	status, stderr := runIn(t, dir, append([]string{"generate"}, args...)...)
	wanted, failed := strings.Join(want, "\n"), 0
	if fails(want) {
		failed = 1
	}
	if got := strings.Join(setLines(stderr), "\n"); status != failed || got != wanted {
		t.Errorf("status %d, sets\n%s\nwant\n%s\nstandard error\n%s", status, got, wanted, stderr)
	}
}

// goApp are the files of a tree (kitFiles) with lib and the package app: its
// page gives kit's setters and lib's a State, and body stands in a Go file,
// from line 11 on. Neither names lib when body does not.
func goApp(body string) map[string]string {
	head, src := "package app\n\nimport (\n", page("@kit.Tell(s)|@kit.Theme{}.Tell(s)", "")
	for _, line := range []string{"\"context\"", "\"github.com/a-h/templ\"", "\"%MOD/lib\"", "%KIT", ". \"github.com/yspoof/templstack/rx\""} {
		if name := strings.Trim(line[strings.LastIndex(line, "/")+1:], "\"%"); name == "rx" || strings.Contains(body, strings.ToLower(name)+".") {
			head += "\t" + line
		}
		head += "\n"
	}
	if strings.Contains(body, "lib.") {
		src = strings.Replace(page("@kit.Theme{}.Tell(s)|@lib.Wrap(s)", ""), "import (\n", "import (\n\t\"%MOD/lib\"\n", 1)
	}
	return map[string]string{"lib/lib.templ": libSet, "app/rows.go": head + ")\n\n" + body, "app/app.templ": src}
}

// A Go function that returns no component runs while a template renders as
// one that does: URL state or stored state it declares, by any constructor, and
// gives to a setter, directly or through a function of its package or another, is
// refused at the call. What a literal it returns does may be a handler's.
func TestSetInAGoFunction(t *testing.T) {
	const own = "func own(p Signal[bool]) []templ.Component { return []templ.Component{kit.Tell(p)} }\n"
	const rows = "func rows(ctx context.Context) []templ.Component { "
	all := []string{"kit", "lib", "app"}
	var table []setRow
	for _, c := range []struct {
		name, body string
		dirs, want []string
	}{
		{"an exported passer", rows + "q := QueryFlag(ctx, \"q\"); return lib.Sections(q) }\n", all, []string{"app/rows.go:11:85: lib.Sections(q) writes"}},
		{"an unexported passer", rows + "q := QueryFlag(ctx, \"q\"); return own(q) }\n" + own, all, []string{"app/rows.go:11:85: own(q) writes"}},
		{"Query", rows + "return lib.Sections(Query(ctx, \"q\", false)) }\n", all, []string{"app/rows.go:11:59: lib.Sections(Query(ctx, \"q\", false)) writes"}},
		{"a handle", rows + "return lib.Sections(flag.Use(ctx)) }\n\nvar flag = NewQueryFlagState(\"q\")\n", all, []string{"app/rows.go:11:59: lib.Sections(flag.Use(ctx)) writes"}},
		{"a setter", "func reset(ctx context.Context) int { kit.Reset(QueryFlag(ctx, \"q\")); return 1 }\n", all, []string{"app/rows.go:11:39: kit.Reset(QueryFlag(ctx, \"q\")) writes"}},
		{"its own Set", "func direct(ctx context.Context) int { q := QueryFlag(ctx, \"q\"); q.Set(true); return 1 }\n", []string{"kit", "app"}, []string{"app/rows.go:11:66: q.Set writes"}},
		{"stored state", rows + "l := LocalStorage(ctx, \"l\", false); return lib.Sections(l) }\n", all, []string{"app/rows.go:11:95: lib.Sections(l) writes"}},
		{"a broadcast signal", rows + "b := Broadcast(ctx, \"b\", false); return lib.Sections(b) }\n", all, []string{"app/rows.go:11:92: lib.Sections(b) writes"}},
		{"a leader signal", rows + "l := Leader(ctx, \"l\"); return lib.Sections(l) }\n", all, []string{"app/rows.go:11:82: lib.Sections(l) writes a"}},
		{"a leader signal a helper only a literal calls sets", "func later(ctx context.Context) func() { l := Leader(ctx, \"l\"); return func() { clear(l) } }\n\nfunc clear(on Signal[bool]) { on.Set(false) }\n", []string{"kit", "app"}, nil},
		{"stored state set directly", "func direct(ctx context.Context) int { stored.Use(ctx).Set(true); return 1 }\n\nvar stored = NewMemoryState(\"m\", false)\n", []string{"kit", "app"}, []string{"app/rows.go:11:40: stored.Use(ctx).Set writes"}},
		{"stored state a helper only a literal calls sets", "func later(ctx context.Context) func() { m := Memory(ctx, \"m\", false); return func() { clear(m) } }\n\nfunc clear(on Signal[bool]) { on.Set(false) }\n", []string{"kit", "app"}, nil},
		{"a State", rows + "return own(State(ctx, false)) }\n" + own, []string{"kit", "app"}, nil},
		{"a helper only a literal calls", "func later(ctx context.Context) func() { q := QueryFlag(ctx, \"q\"); return func() { clear(q) } }\n\nfunc clear(on Signal[bool]) { on.Set(false) }\n", []string{"kit", "app"}, nil},
		{"a literal returned", "func later(ctx context.Context) func() { q := QueryFlag(ctx, \"q\"); return func() { kit.Reset(q) } }\n", []string{"kit", "app"}, nil},
	} {
		table = append(table, setRow{name: c.name, files: goApp(c.body), dirs: c.dirs, want: c.want})
	}
	checkSetRows(t, table)
}

// URL state or stored state given to a setter where the generator does not refuse it, in a
// literal that nothing it follows calls, is no checked call: the warning
// stands, whatever declares the state.
func TestSetURLStateNotJudged(t *testing.T) {
	var rows []setRow
	for name, state := range map[string]string{
		"Query": "Query(ctx, \"q\", false)", "QueryFlag": "QueryFlag(ctx, \"q\")", "a handle": "flag.Use(ctx)",
		"LocalStorage": "LocalStorage(ctx, \"q\", false)", "SessionStorage": "SessionStorage(ctx, \"q\", false)", "Memory": "Memory(ctx, \"q\", false)",
		"Broadcast": "Broadcast(ctx, \"q\", false)", "Leader": "Leader(ctx, \"q\")", "a stored handle": "kept.Use(ctx)",
		"a State": "State(ctx, false)", "a Snapshot": "Snapshot(ctx, \"q\", false)",
	} {
		body := "var made = map[string]func(context.Context) []templ.Component{\"a\": func(ctx context.Context) []templ.Component { return lib.Sections(" + state + ") }}\n\nvar flag = NewQueryFlagState(\"q\")\n\nvar kept = NewLocalState(\"q\", false)\n"
		row := setRow{name: name, files: goApp(body), dirs: []string{"kit", "lib", "app"}}
		if !strings.HasPrefix(name, "a S") {
			row.want = []string{tellWarns}
		}
		rows = append(rows, row)
	}
	checkSetRows(t, rows)
}

// A setter, or a function of the package that gives its parameter to one,
// that is used as a value has calls the generator does not see: the warning
// stands beside a checked call.
func TestSetHeldAsAValue(t *testing.T) {
	const inner = "\ntempl inner(o Signal[bool]) {\n\t@kit.Tell(o)\n}\n"
	const given = "\nfunc both(o Signal[bool]) (templ.Component, error) { return kit.Tell(o), nil }\n"
	var rows []setRow
	for _, c := range []struct {
		name, body, more string
		tell             bool
	}{
		{"the component of the kit", "{{ f := kit.Tell }}|@kit.Tell(s)|@f(q)", "", true},
		{"a variable of the package", "@kit.Tell(s)|@tell(q)", "\nvar tell = kit.Tell\n", true},
		{"an argument", "@kit.Tell(s)|@call(kit.Tell, q)", "\nfunc call(f func(Signal[bool]) templ.Component, o Signal[bool]) templ.Component { return f(o) }\n", true},
		{"a component that gives it on", "{{ f := inner }}|@inner(s)|@f(q)", inner, true},
		{"a function that gives it on", "{{ f := both }}|{{ c, _ := both(s) }}|@c|{{ d, _ := f(q) }}|@d", given, true},
		{"called in parentheses", "@(kit.Tell)(s)|@(inner)(s)", inner, false},
	} {
		src := page(c.body+"|@kit.Theme{}.Tell(s)", c.more)
		if strings.Contains(c.more, "templ.Component") {
			src = strings.Replace(src, "import (\n", "import (\n\t\"github.com/a-h/templ\"\n", 1)
		}
		row := setRow{name: c.name, files: map[string]string{"app/app.templ": src}, dirs: []string{"kit", "app"}}
		if c.tell {
			row.want = []string{tellWarns}
		}
		rows = append(rows, row)
	}
	checkSetRows(t, append(rows, setRow{name: "in its own package",
		files: map[string]string{"kit/kit.templ": kitSet + "\nvar Held = Tell\n", "app/app.templ": page("@kit.Tell(s)|@kit.Theme{}.Tell(s)|@kit.Held(q)", "")},
		dirs:  []string{"kit", "app"}, want: []string{tellWarns}}))
}

// A shard of an instance of a generic component is one of the component: of
// another package or of its own, it is refused where the component sets its
// argument.
func TestSetShardOfAnInstance(t *testing.T) {
	const generic = "package gen\n\nimport . \"github.com/yspoof/templstack/rx\"\n\ntempl Dialogs[T any](open Signal[bool]) {\n\t{{ open.Set(true) }}\n}\n"
	dir := kitTree(t, map[string]string{"gen/gen.templ": generic,
		"app/app.templ": "package app\n\nimport (\n\t\"%MOD/gen\"\n\t. \"github.com/yspoof/templstack/rx\"\n\t\"github.com/yspoof/templstack/ui\"\n)\n\nvar far = ui.NewShard1(\"setUses.far\", gen.Dialogs[int])\nvar near = ui.NewShard1(\"setUses.near\", own[int])\n\ntempl own[T any](open Signal[bool]) {\n\t{{ open.Set(true) }}\n}\n"})
	checkSets(t, dir, []string{"app/app.templ:9:39: gen.Dialogs[int] sets", "app/app.templ:13:5: open.Set sets"}, "gen", "app")
}

// A struct's variable that is also given a value the generator does not read
// may hold any signal in its fields: a call that gives one is not checked.
// The same of a variable that a loop sets.
func TestSetFieldOfAReassignedStruct(t *testing.T) {
	const two = "\nfunc pair(p props) (props, error) { return p, nil }\n"
	var rows []setRow
	for _, c := range []struct {
		name, body, more string
		tell             bool
	}{
		{"another struct", "{{ p := props{Open: s} }}|{{ if s.Get() {|p = given|} }}|@kit.Tell(p.Open)", "", true},
		{"before the literal", "{{ p := given }}|{{ if s.Get() {|p = props{Open: s}|} }}|@kit.Tell(p.Open)", "", true},
		{"one of two results", "@rows(ctx)|@kit.Tell(s)", "\nfunc rows(ctx context.Context) templ.Component { p := props{Open: State(ctx, false)}; p, _ = pair(p); return kit.Tell(p.Open) }\n" + two, true},
		{"a parameter", "@rows(props{})|@kit.Tell(s)", "\nfunc rows(p props) templ.Component { if p.On { p = props{Open: p.Open} }; return kit.Tell(p.Open) }\n", true},
		{"a parameter given a literal", "@rows(ctx, props{})|@kit.Tell(s)", "\nfunc rows(ctx context.Context, p props) templ.Component { if p.On { p = props{Open: State(ctx, false)} }; return kit.Tell(p.Open) }\n", true},
		{"a loop over structs", "@rows(ctx, nil)|@kit.Tell(s)", "\nfunc rows(ctx context.Context, all []props) templ.Component { p := props{Open: State(ctx, false)}; for _, p = range all { }; return kit.Tell(p.Open) }\n", true},
		{"a loop over signals", "@rows(ctx, nil)|@kit.Tell(s)", "\nfunc rows(ctx context.Context, all []Signal[bool]) templ.Component { o := State(ctx, false); for _, o = range all { }; return kit.Tell(o) }\n", true},
		{"another literal", "{{ p := props{Open: s} }}|{{ if s.Get() {|p = props{Open: State(ctx, true)}|} }}|@kit.Tell(p.Open)", "", false},
	} {
		src := strings.Replace(page(c.body+"|@kit.Theme{}.Tell(s)", c.more), "props struct{ Open Signal[bool] }", "props struct{ Open Signal[bool]; On bool }", 1)
		for _, path := range []string{"context", "github.com/a-h/templ"} {
			if strings.Contains(c.more, filepath.Base(path)+".") {
				src = strings.Replace(src, "import (\n", "import (\n\t\""+path+"\"\n", 1)
			}
		}
		row := setRow{name: c.name, files: map[string]string{"app/app.templ": src}, dirs: []string{"kit", "app"}}
		if c.tell {
			row.want = []string{tellWarns}
		}
		rows = append(rows, row)
	}
	checkSetRows(t, rows)
}

// Calls in a package of the module that the run was not given, which it
// generates to know what its components set, do not count: here kit's Tell is
// called by lib alone.
func TestSetCallersAsideDoNotCount(t *testing.T) {
	lib := wrapSet + "\ntempl Own() {\n\t{{ s := State(ctx, false) }}\n\t@kit.Tell(s)\n}\n"
	app := strings.Replace(page("@lib.Wrap(s)|@kit.Theme{}.Tell(s)", ""), "import (\n", "import (\n\t\"%MOD/lib\"\n", 1)
	dir := kitTree(t, map[string]string{"lib/lib.templ": lib, "app/app.templ": app})
	generateOK(t, dir, "kit", "lib")
	checkSets(t, dir, []string{tellWarns}, "kit", "app")
	checkSets(t, dir, nil, "kit", "lib", "app")
}

// An exported component that gives its parameter to a setter of another
// package takes the setter's warning on itself, and keeps it while a call of
// its own is not checked.
func TestSetExportedPasserKeepsItsWarning(t *testing.T) {
	var rows []setRow
	for signal, want := range map[string][]string{"all[0]": {wrapWarns}, "s": nil} {
		app := strings.Replace(page("@lib.Wrap("+signal+")|@kit.Theme{}.Tell(s)", ""), "import (\n", "import (\n\t\"%MOD/lib\"\n", 1)
		rows = append(rows, setRow{name: signal, files: map[string]string{"lib/lib.templ": wrapSet, "app/app.templ": app},
			dirs: []string{"kit", "lib", "app"}, want: want})
	}
	checkSetRows(t, rows)
}

// One Set that several exported components lead to is judged for each: URL
// state is refused at the call of each, and the one warning at the Set, which
// names the first whose calls are not all checked, goes only with the last.
func TestSetThroughSeveralComponents(t *testing.T) {
	const several = "package several\n\nimport . \"github.com/yspoof/templstack/rx\"\n\ntempl One(p Signal[bool]) {\n\t@inner(p)\n}\n\ntempl Two(p Signal[bool]) {\n\t@inner(p)\n}\n\ntempl inner(p Signal[bool]) {\n\t{{ p.Set(true) }}\n}\n\ntempl Plain() {\n\t<p></p>\n}\n"
	var rows []setRow
	for _, c := range []struct {
		name, body, names string
		want              []string
	}{
		{"neither called", "@several.Plain()", "One", []string{"several/several.templ:14:5: warning: p.Set runs"}},
		{"one called", "@several.One(s)", "Two", []string{"several/several.templ:14:5: warning: p.Set runs"}},
		{"one not checked", "@several.One(s)|@several.Two(all[0])", "Two", []string{"several/several.templ:14:5: warning: p.Set runs"}},
		{"both checked", "@several.One(s)|@several.Two(s)", "", nil},
		{"URL state", "@several.One(q)|@several.Two(q)", "", []string{"app/app.templ:14:3: several.One(q) writes", "app/app.templ:15:3: several.Two(q) writes"}},
	} {
		src := strings.Replace(page(c.body, ""), "%KIT", "\"%MOD/several\"", 1)
		row := setRow{name: c.name, files: map[string]string{"several/several.templ": several, "app/app.templ": src}, dirs: []string{"several", "app"}, want: c.want}
		if c.names != "" {
			row.says = "on a parameter of " + c.names + ","
		}
		rows = append(rows, row)
	}
	checkSetRows(t, rows)
}

// modules is a fresh tree with the module kit (kitSet), generated, and a
// function that adds to it, for the test given, a module for each of apps, by
// name, whose page gives kit's Tell the signal named.
func modules(t *testing.T) (dir string, add func(t *testing.T, apps map[string]string)) {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	sum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	mod := func(name, more string) string {
		return "module example.org/" + name + "\n\ngo 1.27\n\nrequire (\n\tgithub.com/a-h/templ v0.3.1118\n\tgithub.com/yspoof/templstack v0.0.0\n" + more + ")\n\nreplace (\n\tgithub.com/yspoof/templstack => " + root + "\n\texample.org/kit => ../kit\n)\n"
	}
	dir = copyTree(t)
	writeFiles(t, dir, map[string]string{"kit/go.mod": mod("kit", ""), "kit/go.sum": string(sum), "kit/kit.templ": kitSet})
	generateOK(t, filepath.Join(dir, "kit"))
	return dir, func(t *testing.T, apps map[string]string) {
		t.Helper()
		for app, signal := range apps {
			t.Cleanup(func() { os.RemoveAll(filepath.Join(dir, app)) }) // the next row's tree holds its own alone
			writeFiles(t, filepath.Join(dir, app), map[string]string{"go.mod": mod(app, "\texample.org/kit v0.0.0\n"), "go.sum": string(sum),
				"app.templ": strings.ReplaceAll(page("@kit.Tell("+signal+")", ""), "%KIT", `"example.org/kit"`)})
			t.Chdir(filepath.Join(dir, app)) // the go command resolves kit from here
		}
	}
}

// The order a run reads its packages in follows their directories' names and
// the imports inside a module, not the order of the arguments, and an import
// of another module does not count: another is read before kit, later after
// it. A call read before its callee's package is not judged, one that gives
// URL state neither, and is no checked call: the callee's warning stands, also
// beside a checked one read later. A call read after is judged.
func TestSetCallersTwoModules(t *testing.T) {
	dir, add := modules(t)
	for _, c := range []struct {
		name string
		apps map[string]string
		want []string
	}{
		{"a State read before", map[string]string{"another": "s"}, []string{tellWarns, methodWarns}},
		{"a State read after", map[string]string{"later": "s"}, []string{methodWarns}},
		{"URL state read before", map[string]string{"another": "q"}, []string{tellWarns, methodWarns}},
		{"URL state read after", map[string]string{"later": "q"}, []string{"later/app.templ:14:3: kit.Tell(q) writes"}},
		{"URL state before, a State after", map[string]string{"another": "q", "later": "s"}, []string{tellWarns, methodWarns}},
	} {
		t.Run(c.name, func(t *testing.T) {
			args := []string{"kit"}
			for app := range c.apps {
				args = append(args, app)
			}
			add(t, c.apps)
			checkSets(t, dir, c.want, args...)
		})
	}
}
