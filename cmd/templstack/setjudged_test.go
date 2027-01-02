package main

import (
	"strings"
	"testing"
)

// kitSet is a kit whose components, one of them a method, set the parameter
// they are given, and a function that does.
const kitSet = `package kit

import . "github.com/yspoof/templstack/rx"

templ Tell(open Signal[bool]) {
	{{ open.Set(true) }}
}

type Theme struct{ Name string }

templ (t Theme) Tell(open Signal[bool]) {
	{{ open.Set(t.Name != "") }}
}

func Reset(open Signal[bool]) { open.Set(false) }
`

// The start of the warning at each component of kitSet (setLines).
const (
	tellWarns   = "kit/kit.templ:6:5: warning: open.Set runs"
	methodWarns = "kit/kit.templ:12:5: warning: open.Set runs"
)

// kitTree is a fresh tree with the package kit (kitSet) and files, whose
// %KIT and %MOD are the import paths of kit and of the tree.
func kitTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := copyTree(t)
	writeFiles(t, dir, kitFiles(importPathOf(t, dir), files))
	return dir
}

// kitFiles are the files of a tree of kitTree with the import path module.
func kitFiles(module string, files map[string]string) map[string]string {
	all := map[string]string{"kit/kit.templ": kitSet}
	for name, content := range files {
		all[name] = strings.NewReplacer("%KIT", `"`+module+`/kit"`, "%MOD", module).Replace(content)
	}
	return all
}

// page is a template file of the package app: body in Page, given a struct
// and a slice of signals, and more after it.
func page(body, more string) string {
	return "package app\n\nimport (\n\t. \"github.com/yspoof/templstack/rx\"\n\t%KIT\n)\n\ntype props struct{ Open Signal[bool] }\n\n" +
		"templ Page(given props, all []Signal[bool]) {\n\t{{ s := State(ctx, false) }}\n\t{{ q := QueryFlag(ctx, \"q\") }}\n\t<p>{ s.Get() } { q.Get() }</p>\n\t" +
		strings.ReplaceAll(body, "|", "\n\t") + "\n}\n" + more
}

// setLines returns the lines of stderr that speak of a set while rendering,
// cut after the call, sorted as printed.
func setLines(stderr string) []string {
	var lines []string
	for line := range strings.Lines(stderr) {
		for _, end := range []string{" runs while", " writes URL", " writes stored", " writes a leader", " sets an"} {
			if i := strings.Index(line, end); i >= 0 {
				lines = append(lines, line[:i]+end[:strings.LastIndexByte(end, ' ')])
			}
		}
	}
	return lines
}

// A setter's warning goes only when each call of it in the other packages of
// the run gives a signal the generator followed to its declaration; one it
// could not follow keeps the warning, beside another it could.
func TestSetJudgedCalls(t *testing.T) {
	const sections = "\nfunc sections(p Signal[bool]) []templ.Component { return []templ.Component{kit.Tell(p)} }\n"
	const helper = "\nfunc made(ctx context.Context) Signal[bool] { return State(ctx, false) }\n"
	const two = "\nfunc pair(s Signal[bool]) (Signal[bool], error) { return s, nil }\n"
	var rows []setRow
	for _, c := range []struct {
		name, body, more string
		tell             bool // the warning of Tell stands
	}{
		{"a State", "@kit.Tell(s)", "", false},
		{"a State through a variable", "{{ o := s }}|@kit.Tell(o)", "", false},
		{"a Snapshot", "{{ d := Snapshot(ctx, \"d\", false) }}|@kit.Tell(d)", "", false},
		{"what a function value returns", "@kit.Tell(func() Signal[bool] { return s }())", "", true},
		{"a field of a struct made here", "{{ p := props{Open: s} }}|@kit.Tell(p.Open)", "", false},
		{"a field of a struct passed on", "@kit.Tell(given.Open)", "", true},
		{"an element", "@kit.Tell(all[0])", "", true},
		{"a variable of a loop", "for _, o := range all {|@kit.Tell(o)|}", "", true},
		{"what a helper returns", "@kit.Tell(made(ctx))", helper, true},
		{"one of two results", "{{ o, _ := pair(s) }}|@kit.Tell(o)", two, true},
		{"one followed and one not", "@kit.Tell(s)|@kit.Tell(all[0])", "", true},
		{"through a component", "@inner(s)", "\ntempl inner(o Signal[bool]) {\n\t@kit.Tell(o)\n}\n", false},
		{"not followed through a component", "@inner(all[0])", "\ntempl inner(o Signal[bool]) {\n\t@kit.Tell(o)\n}\n", true},
		{"through a function", "for _, c := range sections(s) {|@c|}", sections, false},
		{"not followed through a function", "for _, c := range sections(all[0]) {|@c|}", sections, true},
		{"a function nobody calls", "", sections, true},
	} {
		src := page(c.body+"|@kit.Theme{}.Tell(s)", c.more)
		if c.more == sections {
			src = strings.Replace(src, "import (\n", "import (\n\t\"github.com/a-h/templ\"\n", 1)
		}
		if c.more == helper {
			src = strings.Replace(src, "import (\n", "import (\n\t\"context\"\n", 1)
		}
		row := setRow{name: c.name, files: map[string]string{"app/app.templ": src}, dirs: []string{"app", "kit"}}
		if c.tell {
			row.want = []string{tellWarns}
		}
		rows = append(rows, row)
	}
	checkSetRows(t, rows)
}

// Stored state given to a component or a function of another package that sets
// it is refused at the call, as URL state is, also through a component and a
// function of the package that give their parameter on; one a handler or an
// Effect gives is not. An optimistic value is refused in its own package,
// whatever its callers give.
func TestSetStoredStateAbroad(t *testing.T) {
	const stored = "\nvar stored = NewLocalState(\"stored\", false)\n"
	const inner = "\ntempl inner(o Signal[bool]) {\n\t@kit.Tell(o)\n}\n"
	const both = "\nfunc both(o Signal[bool]) (templ.Component, error) { return kit.Tell(o), nil }\n"
	var rows []setRow
	for _, c := range []struct{ name, body, more, want string }{
		{"LocalStorage", "{{ l := LocalStorage(ctx, \"l\", false) }}|@kit.Tell(l)", "", "15:3: kit.Tell(l) writes"},
		{"SessionStorage", "@kit.Tell(SessionStorage(ctx, \"l\", false))", "", "14:3: kit.Tell(SessionStorage(ctx, \"l\", false)) writes"},
		{"Memory by a computed key", "{{ m := Memory(ctx, \"m:\"+ctx.Err().Error(), false) }}|@kit.Tell(m)", "", "15:3: kit.Tell(m) writes"},
		{"Broadcast", "{{ b := Broadcast(ctx, \"b\", false) }}|@kit.Tell(b)", "", "15:3: kit.Tell(b) writes"},
		{"Leader", "{{ l := Leader(ctx, \"l\") }}|@kit.Tell(l)", "", "15:3: kit.Tell(l) writes a"},
		{"Leader through a component", "{{ l := Leader(ctx, \"l\") }}|@inner(l)", inner, "21:3: kit.Tell(o) writes a"},
		{"Leader in a handler", "{{ l := Leader(ctx, \"l\") }}|<button { on.Click(func() { l.Set(true) })... }></button>", "", "16:30: l.Set writes a"},
		{"a handle", "@kit.Tell(stored.Use(ctx))", stored, "14:3: kit.Tell(stored.Use(ctx)) writes"},
		{"a function", "{{ m := Memory(ctx, \"m\", false) }}|{{ kit.Reset(m) }}", "", "15:5: kit.Reset(m) writes"},
		{"through a component", "{{ m := Memory(ctx, \"m\", false) }}|@inner(m)", inner, "21:3: kit.Tell(o) writes"},
		{"through a function", "{{ m := Memory(ctx, \"m\", false) }}|{{ c, _ := both(m) }}|@c", both, "16:13: both(m) writes"},
		{"a handler and an Effect", "{{ m := Memory(ctx, \"m\", false) }}|<button { on.Click(func() { m.Set(true) })... }></button>|@Effect(m.Get(), func(v bool) { m.Set(v) })", "", ""},
		{"an optimistic value of a literal that handlers share", "{{ hold := func() { s.SetOptimistic(true) } }}|<button { on.Click(hold)... }></button>|<button { on.Click(func() { hold() })... }></button>", "", ""},
		// Not followed: the server's panic covers it.
		{"what a function returns", "{{ made(ctx).Set(true) }}", "\nfunc made(ctx context.Context) Signal[bool] { return Memory(ctx, \"m\", false) }\n", ""},
	} {
		src := page(c.body+"|@kit.Tell(s)|@kit.Theme{}.Tell(s)", c.more)
		for name, path := range map[string]string{"context.": "context", "templ.": "github.com/a-h/templ", "on.": "github.com/yspoof/templstack/on"} {
			if strings.Contains(strings.ReplaceAll(c.body+c.more, "|", " "), name) {
				src = strings.Replace(src, "import (\n", "import (\n\t\""+path+"\"\n", 1)
			}
		}
		row := setRow{name: c.name, files: map[string]string{"app/app.templ": src}, dirs: []string{"app", "kit"}}
		if c.want != "" {
			row.want = []string{"app/app.templ:" + c.want}
		}
		rows = append(rows, row)
	}
	kit := strings.Replace(kitSet, "open.Set(true)", "open.SetOptimistic(true)", 1)
	checkSetRows(t, append(rows, setRow{name: "an optimistic value",
		files: map[string]string{"kit/kit.templ": kit, "app/app.templ": page("@kit.Tell(s)|@kit.Theme{}.Tell(s)", "")},
		dirs:  []string{"kit", "app"}, want: []string{"kit/kit.templ:6:5: open.SetOptimistic sets"}}))
}

// A component that is a method of a type of another package is a setter as
// any other: a State silences its warning, URL state is refused.
func TestSetMethodComponent(t *testing.T) {
	dir := kitTree(t, map[string]string{"app/app.templ": page("{{ k := kit.Theme{Name: \"x\"} }}|@k.Tell(q)|@kit.Tell(s)", "")})
	status, stderr := runIn(t, dir, "generate", "kit", "app")
	if got, want := strings.Join(setLines(stderr), "\n"), "app/app.templ:15:3: k.Tell(q) writes"; status != 1 || got != want || !strings.Contains(stderr, "/kit/kit.templ:12:5)") {
		t.Errorf("status %d, sets\n%s\nwant\n%s\nstandard error\n%s", status, got, want, stderr)
	}
	status, stderr = runIn(t, dir, "generate", "kit")
	if got, want := strings.Join(setLines(stderr), "\n"), tellWarns+"\n"+methodWarns; status != 0 || got != want {
		t.Errorf("kit alone: status %d, sets\n%s\nwant\n%s", status, got, want)
	}
}

// A Go function that gives its parameter to a component that sets it sets it
// too, whatever it returns: a call that gives it URL state is refused, in
// its package and from another, where a State is given freely.
func TestSetThroughAFunction(t *testing.T) {
	const lib = "package lib\n\nimport (\n\t\"github.com/a-h/templ\"\n\t. \"github.com/yspoof/templstack/rx\"\n\t%KIT\n)\n\n" +
		"// Sections gives p on.\nfunc Sections(p Signal[bool]) []templ.Component {\n\treturn []templ.Component{kit.Tell(p), inner(p)}\n}\n\n" +
		"templ inner(p Signal[bool]) {\n\t{{ p.Set(false) }}\n}\n"
	const own = "\nfunc both(p Signal[bool]) (templ.Component, error) { return inner(p), nil }\n\ntempl inner(p Signal[bool]) {\n\t{{ p.Set(false) }}\n}\n"
	source := func(signal string) string {
		src := page("for _, c := range lib.Sections("+signal+") {|@c|}|{{ c, _ := both("+signal+") }}|@c|@kit.Theme{}.Tell(s)", own)
		return strings.Replace(src, "import (\n", "import (\n\t\"github.com/a-h/templ\"\n\t\"%MOD/lib\"\n", 1)
	}
	for signal, want := range map[string]string{
		"s": "",
		"q": "app/app.templ:16:20: lib.Sections(q) writes\napp/app.templ:19:13: both(q) writes",
	} {
		dir := kitTree(t, map[string]string{"lib/lib.templ": lib, "app/app.templ": source(signal)})
		status, stderr := runIn(t, dir, "generate", "app", "lib", "kit")
		if got := strings.Join(setLines(stderr), "\n"); (status == 0) != (want == "") || got != want {
			t.Errorf("%s: status %d, sets\n%s\nwant\n%s\nstandard error\n%s", signal, status, got, want, stderr)
		}
	}
}

// A run given app alone knows what the components and the functions of kit,
// a package of the module it was not given, set, and refuses a call that
// gives them URL state; it warns of nothing in kit, whose callers may be
// packages it was not given either.
func TestSetCallersPartialRun(t *testing.T) {
	good, bad := page("@kit.Tell(s)", ""), page("{{ kit.Reset(q) }}|@kit.Tell(q)", "")
	dir := kitTree(t, map[string]string{"app/app.templ": good, "reset/reset.templ": strings.Replace(page("{{ kit.Reset(q) }}", ""), "package app", "package reset", 1)})
	generateOK(t, dir, "kit") // app is checked against the files on disk
	if status, stderr := runIn(t, dir, "generate", "app"); status != 0 || len(setLines(stderr)) > 0 {
		t.Errorf("a State: status %d, standard error\n%s", status, stderr)
	}
	status, stderr := runIn(t, dir, "generate", "reset")
	if got, want := strings.Join(setLines(stderr), "\n"), "reset/reset.templ:14:5: kit.Reset(q) writes"; status != 1 || got != want {
		t.Errorf("a function alone: status %d, sets\n%s\nwant\n%s", status, got, want)
	}
	writeFiles(t, dir, map[string]string{"app/app.templ": strings.ReplaceAll(bad, "%KIT", `"`+importPathOf(t, dir)+`/kit"`)})
	status, stderr = runIn(t, dir, "generate", "app")
	if got, want := strings.Join(setLines(stderr), "\n"), "app/app.templ:14:5: kit.Reset(q) writes\napp/app.templ:15:3: kit.Tell(q) writes"; status != 1 || got != want {
		t.Errorf("URL state: status %d, sets\n%s\nwant\n%s\nstandard error\n%s", status, got, want, stderr)
	}
}
