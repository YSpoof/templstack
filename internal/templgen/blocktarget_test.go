package templgen

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// foldedConsts are the constants the sources of these tests fold, declared
// in a file of one target or of every target.
const foldedConsts = `package p

import "time"

const (
	Wait  = 300 * time.Millisecond
	Key   = "enter"
	Kept  = "class"
	Name  = "title"
	Prop  = "width"
	Event = "my-event"
	Data  = "app:data"
	Start = 7

	Field  = "Pin1"
	Suffix = "1"
)
`

// foldedHead starts the template of these tests.
const foldedHead = `package p

import (
	"runtime"

	"github.com/a-h/templ"
	"github.com/yspoof/templstack/on"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

var (
	_ = runtime.GOOS
	_ templ.Component
	_ on.Option
	_ rx.BindOption
	_ ui.Event
)

`

// foldedPackage generates the package of the template src with foldedConsts
// in the file name, and returns the part of its Go that the browser gets,
// the whole Go, the warnings and the views' stops, and the error.
func foldedPackage(t *testing.T, name, src string) (script, code, said string, err error) {
	t.Helper()
	dir, err := os.MkdirTemp("testdata", "tmpblocksource")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	consts := foldedConsts
	if name == varsFile {
		consts = strings.Replace(consts, "const (", "var (", 1)
	}
	for file, text := range map[string]string{name: consts, "page.templ": src} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	g := sharedRun()
	files, warnings, err := g.Package(dir)
	for _, w := range warnings {
		said += w.Error() + "\n"
	}
	for _, v := range g.Verdicts() {
		said += v.Stop + "\n"
	}
	for _, n := range g.WithheldValues() {
		said += n.Error() + "\n"
	}
	code = string(files["page_templ.go"])
	return scriptOf(code), code, said, err
}

// varsFile is the name of the file that declares foldedConsts as variables.
const varsFile = "vars.go"

// targetFile is the name of a Go file that only this target compiles.
const targetFile = "consts_" + runtime.GOOS + ".go"

// What follows targetOf: where only a constant can stand (constAdvice, a key,
// a handle's initial value), and where a variable can too (varAdvice).
const (
	constAdvice = "the browser would get the value of the machine that generates the code; write a constant that is the same on every target"
	keyAdvice   = "the browser would get the value of the machine that generates the code; write a key that is the same on every target"
	valueAdvice = "the browser would get the value of the machine that generates the code; write a value that is the same on every target"
	varAdvice   = "the browser would get the value of the machine that generates the code; read it from a variable, whose value the server sends"
)

// targetOf is the translator's refusal of the constant name of targetFile.
func targetOf(name string) string {
	return "the constant " + name + ", declared in " + targetFile + ", a file with build constraints, depends on the target the binary is built for: "
}

// Rule: a constant whose value the builder itself folds into the text of a
// block is refused as the translator refuses it, when it depends on the
// build target: the block stops. An ordinary constant is folded as before.
// Every such site refuses a variable, so the message asks for a constant.
func TestTargetConstantFolded(t *testing.T) {
	for name, c := range map[string]struct{ element, constant, folded string }{
		"Keep":              {`<p { rx.Keep(Kept)... }></p>`, "Kept", `b.keep(\"class\")`},
		"Attr":              {`<p { rx.Attr(Name, "x")... }></p>`, "Name", `b.attrValue(\"title\", `},
		"Attrs":             {`<p { rx.Attrs("lang", "x", Name, n.Get())... }></p>`, "Name", `b.attr(\"title\", `},
		"on.Event":          {`<p { on.Event(Event, func() { n.Set(1) })... }></p>`, "Event", `b.on(\"e\", \"my-event\", `},
		"on.Interval":       {`<p { on.Interval(Wait, func() { n.Set(1) })... }></p>`, "Wait", `\"interval/every:300\"`},
		"on.Debounce":       {`<input { on.Input(func() { n.Set(1) }, on.Debounce(Wait))... }/>`, "Wait", `\"input/debounce:300\"`},
		"on.Throttle":       {`<input { on.Input(func() { n.Set(1) }, on.Throttle(Wait))... }/>`, "Wait", `\"input/throttle:300\"`},
		"on.Keys":           {`<input { on.KeyDown(func() { n.Set(1) }, on.Keys(Key))... }/>`, "Key", `\"keydown/keys:enter\"`},
		"Class, static":     {`<p { rx.Class("on-"+Name, "a", n.Get() > 1)... }></p>`, "Name", `b.classes(\"on-title\", `},
		"Class, toggled":    {`<p { rx.Class("", "on-"+Name, n.Get() > 1)... }></p>`, "Name", `[\"on-title\", `},
		"Style, static":     {`<p { rx.Style(Prop+": 1px", "height", "2px")... }></p>`, "Prop", `b.styles(\"width:1px;\", `},
		"Style, property":   {`<p { rx.Style("", Prop, "2px")... }></p>`, "Prop", `[\"width\", `},
		"rx.Debounce":       {`<input { rx.Bind(s, rx.Debounce(Wait))... }/>`, "Wait", `\"debounce:300\")`},
		"BindField":         {`<input { rx.BindField(f, "Name", rx.Debounce(Wait))... }/>`, "Wait", `\"debounce:300\")`},
		"spread's key":      {`<p { templ.Attributes{Name: "x"}... }></p>`, "Name", ` title=\\\"`},
		"passed on":         {`@passed(on.Input(func() { n.Set(1) }, on.Debounce(Wait)))`, "Wait", `\"input/debounce:300\"`},
		"in a component":    {`@inside()`, "Name", `[\"title\", null, `},
		"a derived literal": {`<p { rx.Class("", "w"+Prop, true)... }></p>`, "Prop", `[\"wwidth\", null, `},
	} {
		t.Run(name, func(t *testing.T) {
			src := foldedHead + "type row struct{ Name string }\n\ntempl Page() {\n\t{{ n := rx.State(ctx, 1) }}\n\t{{ s := rx.State(ctx, \"\") }}\n\t{{ f := rx.State(ctx, row{}) }}\n" +
				"\tif n.Get() > 0 || s.Get() == \"\" || f.Get().Name == \"\" {\n\t\t" + c.element + "\n\t}\n}\n\n" +
				"templ passed(a templ.Attributer) {\n\t<input { a... }/>\n}\n\ntempl inside() {\n\t<p { rx.Class(\"\", Name, true)... }></p>\n}\n"
			script, code, said, err := foldedPackage(t, "consts.go", src)
			if err != nil || !strings.Contains(code, "BlockOpen(") || !strings.Contains(script, c.folded) {
				t.Errorf("an ordinary constant: %v, %s, want %s in:\n%s", err, said, c.folded, script)
			}
			_, code, said, err = foldedPackage(t, targetFile, src)
			if err != nil || strings.Contains(code, "BlockOpen(") || !strings.Contains(said, "its body "+exprStop+targetOf(c.constant)+constAdvice+" (at page.templ:") {
				t.Errorf("a constant of the target: %v, %s", err, said)
			}
			// A variable is refused too: the message must not send the author to one.
			if _, code, _, err := foldedPackage(t, varsFile, src); err == nil && strings.Contains(code, "BlockOpen(") {
				t.Errorf("a variable is accepted here: the advice should name it")
			}
		})
	}
	_, code, said, err := foldedPackage(t, "consts.go", foldedHead+"templ Page() {\n\t{{ n := rx.State(ctx, 1) }}\n\tif n.Get() > 0 {\n\t\t<p { rx.Class(\"os-\" + runtime.GOOS, \"a\", true)... }></p>\n\t}\n}\n")
	if err != nil || strings.Contains(code, "BlockOpen(") || !strings.Contains(said, targetMessage) {
		t.Errorf("runtime.GOOS: %v, %s", err, said)
	}
}

// Rule: where the translator folds a value, a variable can stand, whose value
// the server sends: there the message says so.
func TestTargetConstantOrVariable(t *testing.T) {
	for _, element := range []string{
		`<p>{ Name }</p>`,
		`<p title={ Name }></p>`,
		`<p { rx.Attr("title", Name)... }></p>`,
		`<p { rx.Class("", "a", Name == "x")... }></p>`,
		`<p { rx.Style("", "width", Name)... }></p>`,
		`<p { templ.Attributes{"title": Name}... }></p>`,
	} {
		src := foldedHead + "templ Page() {\n\t{{ n := rx.State(ctx, 1) }}\n\tif n.Get() > 0 {\n\t\t" + element + "\n\t}\n}\n"
		if _, code, said, err := foldedPackage(t, targetFile, src); err != nil || strings.Contains(code, "BlockOpen(") || !strings.Contains(said, targetOf("Name")+varAdvice) {
			t.Errorf("%s, a constant of the target: %v, %s", element, err, said)
		}
		if _, code, said, err := foldedPackage(t, varsFile, src); err != nil || !strings.Contains(code, "BlockOpen(") {
			t.Errorf("%s, a variable: %v, %s", element, err, said)
		}
	}
}

// Rule: outside a block the browser gets what the server's Go writes, so a
// marker there may name a constant of the build target.
func TestTargetConstantOutsideBlock(t *testing.T) {
	src := foldedHead + "templ Page() {\n\t{{ n := rx.State(ctx, 1) }}\n\t<input { on.Input(func() { n.Set(1) }, on.Debounce(Wait))... } { on.KeyDown(func() { n.Set(2) }, on.Keys(Key))... } { rx.Class(\"os-\"+runtime.GOOS, \"a\", n.Get() > 1)... }/>\n}\n"
	_, code, said, err := foldedPackage(t, targetFile, src)
	if err != nil || strings.TrimSpace(said) != "" || !strings.Contains(code, "on.Debounce(Wait)") || !strings.Contains(code, "on.Keys(Key)") || !strings.Contains(code, `"os-"+runtime.GOOS`) {
		t.Errorf("%v, %s, code:\n%s", err, said, code)
	}
}

// Rule: a page's view stops at a constant of the build target that its
// package folds into it: a shard's name and the durations of its options,
// placed or held, a server event's name. The stop stands at the use and
// names the declaration.
func TestTargetConstantFoldedInView(t *testing.T) {
	const shard = "templ Rows() {\n\t<p>x</p>\n}\n\n"
	for name, c := range map[string]struct{ decls, body, constant, folded string }{
		"shard's name":   {shard + "var rows = ui.NewShard0(\"a\"+Name, Rows)\n", "@rows.Defer(nil)", "Name", `b.island(\"defer\", \"atitle\", `},
		"shard's option": {shard + "var rows = ui.NewShard0(\"rows\", Rows, ui.Every(Wait*10))\n", "@rows.Defer(nil)", "Wait", `\"every=3000\"`},
		"shard, held":    {shard + "var rows = ui.NewShard0(\"a\"+Name, Rows)\n", "<button { on.Click(func() { rows.Refresh() })... }>a</button>", "Name", `[]any{"atitle"}`},
		"server event":   {"var arrived = ui.NewEvent(Data)\n", "<p { on.Window(on.Event(arrived, func(e rx.Event) { n.Set(1) }))... }></p>", "Data", `\"app:data/server\"`},
	} {
		t.Run(name, func(t *testing.T) {
			src := foldedHead + c.decls + "\n//templstack:page\ntempl Page() {\n\t{{ n := rx.State(ctx, 1) }}\n\t<b>{ n.Get() }</b>\n\t" + c.body + "\n}\n"
			script, _, said, err := foldedPackage(t, "consts.go", src)
			if err != nil || !strings.Contains(script, "RegisterView(") || !strings.Contains(script, c.folded) {
				t.Errorf("an ordinary constant: %v, %s, want %s in:\n%s", err, said, c.folded, script)
			}
			script, _, said, err = foldedPackage(t, targetFile, src)
			if err != nil || strings.Contains(script, "RegisterView(") || !strings.Contains(said, exprStop+targetOf(c.constant)+constAdvice+" (at ") || !strings.Contains(said, " (at page.templ:") {
				t.Errorf("a constant of the target: %v, %s", err, said)
			}
			// A variable is refused too: the message must not send the author to one.
			if script, _, _, err := foldedPackage(t, varsFile, src); err == nil && strings.Contains(script, "RegisterView(") {
				t.Errorf("a variable is accepted here: the advice should name it")
			}
		})
	}
}

// Rule: the key and the initial value of a handle's declaration may not
// depend on the build target, nor come from a variable: generation fails at
// the use with the translator's message and what a declaration can hold.
func TestTargetConstantInHandle(t *testing.T) {
	for name, c := range map[string]struct{ decl, constant, advice string }{
		"key":            {"var kept = rx.NewMemoryState(Name, 1)", "Name", keyAdvice},
		"initial":        {"var kept = rx.NewLocalState(\"kept\", Start)", "Start", valueAdvice},
		"query, key":     {"var kept = rx.NewQueryState(Name, 1)", "Name", keyAdvice},
		"query, initial": {"var kept = rx.NewQueryState(\"kept\", Start)", "Start", valueAdvice},
	} {
		t.Run(name, func(t *testing.T) {
			src := foldedHead + c.decl + "\n\n//templstack:page\ntempl Page() {\n\t{{ k := kept.Use(ctx) }}\n\t<b>{ k.Get() }</b>\n}\n"
			if script, _, said, err := foldedPackage(t, "consts.go", src); err != nil || !strings.Contains(script, "RegisterView(") {
				t.Errorf("an ordinary constant: %v, %s", err, said)
			}
			if _, _, _, err := foldedPackage(t, targetFile, src); err == nil || !strings.Contains(err.Error(), "kept.Use: in the declaration of the handle at ") || !strings.HasSuffix(err.Error(), ", "+targetOf(c.constant)+c.advice) {
				t.Errorf("a constant of the target: %v", err)
			}
		})
	}
}

// Rule: the server's Go never holds the value a constant of the build target
// has where the generator runs. Keep's names stay the expressions written.
func TestTargetConstantInServerGo(t *testing.T) {
	keep := foldedHead + "templ Page() {\n\t<p { rx.Keep(Kept, \"open\", \"data-\"+runtime.GOOS)... }></p>\n}\n"
	if _, code, said, err := foldedPackage(t, targetFile, keep); err != nil || strings.TrimSpace(said) != "" || !strings.Contains(code, `KeepRef(ctx, Kept, "open", "data-"+runtime.GOOS)`) {
		t.Errorf("Keep: %v, %s, code:\n%s", err, said, code)
	}
	for name, seed := range map[string]string{
		"Query":      "{{ q := rx.Query(ctx, Name, \"a\") }}\n\t{{ s := rx.State(ctx, q.Get()) }}",
		"QueryFlag":  "{{ q := rx.QueryFlag(ctx, Name) }}\n\t{{ s := rx.State(ctx, q.Peek()) }}",
		"by Derived": "{{ q := rx.Query(ctx, Name, \"a\") }}\n\t{{ d := rx.Derived(ctx, q.Get() + \"b\") }}\n\t{{ s := rx.State(ctx, d.Get()) }}",
	} {
		src := foldedHead + "templ Page() {\n\t" + seed + "\n\t<b>{ s.Get() }</b>\n}\n"
		if _, code, said, err := foldedPackage(t, "consts.go", src); err != nil || !regexp.MustCompile(`SeedKeys\(.*, "[0-9a-f]{8}:0", "title"\)`).MatchString(code) {
			t.Errorf("%s, an ordinary constant: %v, %s, code:\n%s", name, err, said, code)
		}
		if _, _, _, err := foldedPackage(t, targetFile, src); err == nil || !strings.Contains(err.Error(), "page.templ:21:") || strings.Count(err.Error(), targetOf("Name")) != 1 || !strings.HasSuffix(err.Error(), targetOf("Name")+keyAdvice) {
			t.Errorf("%s, a constant of the target: %v", name, err)
		}
	}
	// A key no State's seed reads is the server's own.
	if _, _, said, err := foldedPackage(t, targetFile, foldedHead+"templ Page() {\n\t{{ q := rx.Query(ctx, Name, \"a\") }}\n\t<b>{ q.Get() }</b>\n}\n"); err != nil {
		t.Errorf("no seed: %v, %s", err, said)
	}
}

// passwordTargetHead starts the templates of TestTargetConstantInPasswordPath.
const passwordTargetHead = foldedHead + `type row struct{ Pin1 string }

type in struct {
	Pin1 string
	Rows []row
}

var f = ui.NewForm("p.f", func(*ui.Cx, in) error { return nil })

templ secret(path string) {
	<input type="password" { f.Field(path)... }/>
}

templ again(path string) {
	@secret(path)
	@secret(path)
}

templ generic[T any](g ui.Form[T], path string) {
	<input type="password" { g.Field(path)... }/>
}

templ wrap() {
	<form { f.Attrs()... }>
		{ children... }
	</form>
}

`

// Rule: the path of a password input that names a constant of the build target
// is registered as this build has it, and the values of its input type are
// withheld, with a note, for a server of another target: also where the input
// stands outside the element of its form, and in a component that takes the
// path, or the form too.
func TestTargetConstantInPasswordPath(t *testing.T) {
	for name, element := range map[string]string{
		"a constant":       `<input type="password" { f.Field(Field)... }/>`,
		"joined":           `<input type="password" { f.Field("Pin" + Suffix)... }/>`,
		"of f.Name":        `<input type="password" { f.Field(f.Name("Rows", i, Field))... }/>`,
		"passed on":        `@secret(Field)`,
		"passed twice":     `@again(Field)`,
		"with the form":    `@generic(f, Field)`,
		"form in a caller": "@wrap() {\n\t\t@secret(Field)\n\t}",
	} {
		t.Run(name, func(t *testing.T) {
			src := passwordTargetHead + "templ Page(i int) {\n\t" + element + "\n}\n"
			if _, code, said, err := foldedPackage(t, "consts.go", src); err != nil || !strings.Contains(code, "Pin1\"},") || strings.Contains(code, "WithholdValues(") || strings.Contains(said, pathOfTarget) {
				t.Errorf("an ordinary constant: %v, %s, code:\n%s", err, said, code)
			}
			if _, code, said, err := foldedPackage(t, targetFile, src); err != nil || !strings.Contains(code, "Pin1\"},") || !strings.Contains(code, "WithholdValues((*in)(nil))") || strings.Count(said, "page.templ:") != 1 || strings.Count(said, pathOfTarget) != 1 || !strings.HasSuffix(said, constAdvice+"; f.Values on the server may still give the password on another target: name the field in ui.Sensitive, with a constant that is the same on every target\n") {
				t.Errorf("a constant of the target: %v, %s, code:\n%s", err, said, code)
			}
		})
	}
	// Another input's path registers nothing, and withholds nothing.
	src := passwordTargetHead + "templ Page() {\n\t<input type=\"text\" { f.Field(Field)... }/>\n}\n"
	if _, code, said, err := foldedPackage(t, targetFile, src); err != nil || strings.Contains(code, "WithholdValues(") {
		t.Errorf("no password input: %v, %s", err, said)
	}
}
