package templgen

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

// literalHead starts the sources of TestLiteralPasswords.
const literalHead = `package lit

import (
	"strings"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
	. "github.com/yspoof/templstack/rx"
)

type In struct {
	Pin, Code string
	Rows      []struct{ Pin string }
}

type Other struct{ Pin string }

type Gen[T any] struct{ Pin string }

var f = ui.NewForm("lit.f", func(*ui.Cx, In) error { return nil })

var g = ui.NewForm("lit.g", func(*ui.Cx, Other) error { return nil })

var k = ui.NewForm("lit.k", func(*ui.Cx, Gen[int]) error { return nil })

func name() string { return "Pin" }

func typ() string { return strings.ToLower("PASSWORD") }

func yes() bool { return true }

var _, _, _ = name, typ, yes
var _ templ.Attributes
var _ Signal[string]

templ field(typ, name string) {
	<input type={ typ } name={ name }/>
}

templ again(name string) {
	@field("password", name)
}

templ loose(attrs templ.Attributes) {
	<input name="Pin" { attrs... }/>
}

templ form[T any](h ui.Form[T]) {
	<form { h.Attrs()... }><input type="password" name="Pin"/><input type="password" name="Code"/></form>
}
`

// A password input written by hand inside the element that spreads the
// form's attributes registers its constant name, by the form's input type,
// as one written with Field does; one whose name or type the generator
// cannot read withholds the values of every form of that input, with a note
// at the input. A | in a body is a line break.
func TestLiteralPasswords(t *testing.T) {
	const withheld = "\ttemplstackui.WithholdValues((*In)(nil))\n"
	for what, c := range map[string]struct {
		body     string
		register string // the registration of the paths
		noted    int
		// unnamed counts the notes of password inputs of an input type the
		// generated code cannot name.
		unnamed int
	}{
		"a constant name":                  {body: `<form { f.Attrs()... }><p><input TYPE="PassWord" name="Pin"/></p></form>`, register: `(*In)(nil): {"Pin"},`},
		"outside the form":                 {body: `<form { f.Attrs()... }></form><input type="password" name="Pin"/>`},
		"another type":                     {body: `<form { f.Attrs()... }><input type="text" name="Pin"/><input name="Code"/></form>`},
		"no name":                          {body: `<form { f.Attrs()... }><input type="password"/></form>`},
		"a name that is no field":          {body: `<form { f.Attrs()... }><input type="password" name="Again"/><input type="password" name="Rows"/></form>`},
		"in a branch":                      {body: `<form { f.Attrs()... }>|if yes() {|<input type="password" name="Pin"/>|}|</form>`, register: `(*In)(nil): {"Pin"},`},
		"a type in a condition":            {body: `<form { f.Attrs()... }><input|if yes() {|type="password"|} else {|type="text"|}|name="Pin"/></form>`, register: `(*In)(nil): {"Pin"},`},
		"a name in a condition":            {body: `<form { f.Attrs()... }><input type="password"|if yes() {|name="Pin"|} else {|name="Code"|}|/></form>`, register: `(*In)(nil): {"Code", "Pin"},`},
		"a row's":                          {body: `<form { f.Attrs()... }>|for i := range 2 {|<input type="password" name={ f.Name("Rows", i, "Pin") }/>|}|</form>`, register: `(*In)(nil): {"Rows.0.Pin"},`},
		"a component's":                    {body: `<form { f.Attrs()... }>|@field("password", "Pin")|@field("text", "Code")|@again("Code")|</form>`, register: `(*In)(nil): {"Code", "Pin"},`},
		"in a component's children":        {body: `<form { f.Attrs()... }>|@wrap() {|<input type="password" name="Pin"/>|}|</form>`, register: `(*In)(nil): {"Pin"},`},
		"each form its own":                {body: `<form { f.Attrs()... }><input type="password" name="Code"/></form><form { g.Attrs()... }><input type="password" name="Pin"/></form>`, register: `(*In)(nil): {"Code"}, (*Other)(nil): {"Pin"},`},
		"a generic form's, by its caller":  {body: `@form(f)|@form(g)`, register: `(*In)(nil): {"Code", "Pin"}, (*Other)(nil): {"Pin"},`},
		"a type written before a spread":   {body: `<form { f.Attrs()... }><input type="password" name="Pin" { templ.Attributes{"type": "text"}... }/></form>`, register: `(*In)(nil): {"Pin"},`},
		"a reactive type, a binding":       {body: `{{ s := State(ctx, "") }}|<form { f.Attrs()... }><input type="password" name="Pin" { Bind(s)... } { Attr("type", s.Get())... }/></form>`, register: `(*In)(nil): {"Pin"},`},
		"a computed name":                  {body: `<form { f.Attrs()... }><input type="password" name={ name() }/></form>`, noted: 1},
		"a computed type":                  {body: `<form { f.Attrs()... }><input type={ typ() } name="Pin"/></form>`, noted: 1},
		"a type that is reactive alone":    {body: `{{ s := State(ctx, "") }}|<form { f.Attrs()... }><input name="Pin" { Attr("type", s.Get())... }/></form>`, noted: 1},
		"attributes passed in":             {body: `<form { f.Attrs()... }>|@loose(templ.Attributes{"type": "password"})|</form>`, register: `(*In)(nil): {"Pin"},`, noted: 1},
		"attributes beside Field":          {body: `<form { f.Attrs()... }><input { f.Field("Pin")... } { templ.Attributes{"type": typ()}... }/></form>`, noted: 1},
		"attributes written there":         {body: `<form { f.Attrs()... }><input { templ.Attributes{"title": name(), "type": "text"}... } name="Pin"/><input { templ.Attributes{"title": "x"}... } name="Pin"/></form>`},
		"a password type written there":    {body: `<form { f.Attrs()... }><input { templ.Attributes{"type": "password"}... } name="Pin"/></form>`, register: `(*In)(nil): {"Pin"},`},
		"a key computed there":             {body: `<form { f.Attrs()... }><input { templ.Attributes{name(): "x"}... } name="Pin"/></form>`, noted: 1},
		"a computed attribute":             {body: `<form { f.Attrs()... }><input type="password" { name() }="Pin"/></form>`, noted: 1},
		"an input type without a name":     {body: `<form { k.Attrs()... }><input type="password" name="Pin"/><input type="password" name="Code"/><input type="text" name="Pin"/></form>`, unnamed: 1},
		"a computed name there":            {body: `<form { k.Attrs()... }><input type="password" name={ name() }/></form>`, unnamed: 1},
		"a generic form's, of such a type": {body: `@form(k)`, unnamed: 1},
		"twice, noted once each":           {body: `<form { f.Attrs()... }><input type="password" name={ name() }/><input type="password" name={ name() }/><input type="password" name="Code"/></form>`, register: `(*In)(nil): {"Code"},`, noted: 2},
	} {
		files, _, notes := generateLiteral(t, literalHead+"\ntempl wrap() {\n\t{ children... }\n}\n\ntempl page() {\n\t"+strings.ReplaceAll(c.body, "|", "\n\t")+"\n}\n")
		if files == nil {
			continue
		}
		src := string(files["lit_templ.go"])
		_, after, found := strings.Cut(src, "templstackui.RegisterPasswords(map[any][]string{\n")
		got, _, _ := strings.Cut(after, "\t})")
		if found != (c.register != "") || strings.Join(strings.Fields(got), " ") != c.register {
			t.Errorf("%s: registers %q, want %q", what, strings.Join(strings.Fields(got), " "), c.register)
		}
		if strings.Contains(src, withheld) != (c.noted > 0) || strings.Contains(src, "WithholdValues") != (c.noted > 0) {
			t.Errorf("%s: withholds the values: want %v in\n%s", what, c.noted > 0, src)
		}
		unnamed := 0
		notes = slices.DeleteFunc(notes, func(n Error) bool {
			ok := strings.Contains(n.Msg, "cannot be registered") && strings.Contains(n.Msg, "Gen[int]") && strings.Contains(n.Msg, "ui.Sensitive") && n.Line > 49
			if ok {
				unnamed++
			}
			return ok
		})
		if unnamed != c.unnamed {
			t.Errorf("%s: %d notes of an unnamed type, want %d", what, unnamed, c.unnamed)
		}
		if len(notes) != c.noted || slices.ContainsFunc(notes, func(n Error) bool {
			return n.Line < 49 && what != "attributes passed in" || !strings.HasSuffix(n.File, "lit.templ") || !strings.HasPrefix(n.Msg, "after a failed submission the browser shows the form's initial values, not what was typed, ") || !strings.Contains(n.Msg, "f.Field(path)")
		}) {
			t.Errorf("%s: notes %v, want %d", what, notes, c.noted)
		}
	}
}

// A block that calls a generic form whose password input is written by hand
// builds, whether or not the input type of the form it passes has a name:
// only a password input written with Field stops it.
func TestLiteralPasswordOfUnnamedTypeBuilds(t *testing.T) {
	for _, form := range []string{"f", "k"} {
		_, warnings, _ := generateLiteral(t, literalHead+"\ntempl page() {\n\t{{ s := State(ctx, true) }}\n\tif s.Get() {\n\t\t@form("+form+")\n\t}\n}\n")
		if len(warnings) > 0 {
			t.Errorf("%s: %v", form, warnings)
		}
	}
}

// literalLoader returns the loader the runs of generateLiteralFiles share, as
// NewRun sets it up.
var literalLoader = sync.OnceValue(func() *gosrc.Loader { return NewRun().loader })

// generateLiteral generates src as lit.templ of a package of its own and
// returns the files, the warnings and the notes about password inputs.
func generateLiteral(t *testing.T, src string) (map[string][]byte, ErrorList, ErrorList) {
	t.Helper()
	return generateLiteralFiles(t, map[string]string{"lit.templ": src})
}

// generateLiteralFiles is generateLiteral for the files sources of a
// package, lit.templ among them. Each package has a run of its own, which
// shares with the others only the loader, and so the imported packages,
// type-checked once: none of these packages imports another or is provided.
func generateLiteralFiles(t *testing.T, sources map[string]string) (map[string][]byte, ErrorList, ErrorList) {
	t.Helper()
	dir, err := os.MkdirTemp("testdata", "literal")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	for name, src := range sources {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	abs, _ := filepath.Abs(dir)
	g := NewRun()
	g.loader = literalLoader()
	files, warnings, err := g.Package(abs)
	if err != nil {
		_, page, _ := strings.Cut(sources["lit.templ"], "templ page()")
		t.Errorf("%.300v in %s", err, page)
		return nil, nil, nil
	}
	return files, warnings, g.WithheldValues()
}
