package templgen

import (
	"fmt"
	"strings"
	"testing"
)

// formPaths are spreads of a form's Field and ErrorFor in a block, with
// whether the block builds. The server refuses a path its input lacks
// (render.KnownField); the browser knows the grammar of a path only. So a
// path of a form with an input type builds only when the generator checked
// it: a constant, or f.Name with constant rows and field. A form whose type
// holds a type parameter has no input in its helper: its callers pass the
// path, which they check as theirs.
var formPaths = []struct {
	params, body string
	builds       bool
}{
	{"name string", `<p { Signups.ErrorFor("Email")... }></p>`, true},
	{"name string", `<p { Signups.ErrorFor("Items.3.Title")... }></p>`, true},
	{"name string", `<p { Signups.ErrorFor(Signups.Name("Items", len(name), "Title"))... }></p>`, true},
	{"name string", `<select { Signups.Field("Email")... }></select>`, true},
	{"name string", `<input type="text" { Signups.Field(Signups.Name("Items", len(name), "Title"))... }/>`, true},
	{"name string", `@genericError(Signups, "Email")`, true},
	{"name string", `@genericError(Signups, Signups.Name("Items", len(name), "Title"))`, true},
	{"name string", `@genericSelect(Signups, "Email")`, true},
	{"name string", `@genericHinted(Signups, "Email")`, true},
	{"name string", `<input type="text" { Signups.Field("Email", ui.DescribedBy("emailHint", name))... }/>`, true},
	// A path that is no constant: of ErrorFor, and of Field on every kind
	// of control.
	{"name string", `<p { Signups.ErrorFor(name)... }></p>`, false},
	{"name string", `<p { Signups.ErrorFor("Em" + name)... }></p>`, false},
	{"name string", `<p { Signups.ErrorFor(Signups.Name(name, 0, "Title"))... }></p>`, false},
	{"name string", `<p { Signups.ErrorFor(Signups.Name("Items", 0, name))... }></p>`, false},
	{"name string", `<input type="text" { Signups.Field(name)... }/>`, false},
	{"name string", `<select { Signups.Field(name)... }></select>`, false},
	{"name string", `<textarea { Signups.Field(name)... }></textarea>`, false},
	{"name string", `<input type="password" { Signups.Field(name)... }/>`, false},
	{"name string", `<input type="hidden" value="x" { Signups.Field(name)... }/>`, false},
	{"name string", "{{ rf := Signups.At(\"k\") }}\n\t\t<p { rf.ErrorFor(name)... }></p>", false},
	{"name string", `@signupError(Signups, name)`, false},
	// A generic helper's path, which its callers pass (helperpaths.go).
	{"name string", `@genericError(Signups, name)`, false},
	{"name string", `@genericSelect(Signups, name)`, false},
	{"name string", `@genericHinted(Signups, name)`, false},
	{"name string", `<input type="text" { Signups.Field(name, ui.DescribedBy("emailHint"))... }/>`, false},
}

const formPathsHead = `package p

import (
	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

type Signup struct {
	Email string
	Items []SignupItem
}

type SignupItem struct{ Title string }

var Signups = ui.NewForm("p.signup", func(cx *ui.Cx, in Signup) error { return nil })

templ genericError[T any](f ui.Form[T], name string) {
	<p { f.ErrorFor(name)... }>{ f.Error(name) }</p>
}

templ genericSelect[T any](f ui.Form[T], name string) {
	<select { f.Field(name)... }></select>
}

templ genericHinted[T any](f ui.Form[T], name string) {
	<select { f.Field(name, ui.DescribedBy("hint-" + name))... }></select>
}

templ signupError(f ui.Form[Signup], name string) {
	<p { f.ErrorFor(name)... }></p>
}
`

func TestBlockFormPaths(t *testing.T) {
	var b strings.Builder
	b.WriteString(formPathsHead)
	lines := make([]int, len(formPaths))
	for i, c := range formPaths {
		fmt.Fprintf(&b, "\ntempl T%d(%s) {\n\t{{ n := State(ctx, 0) }}\n", i, c.params)
		lines[i] = strings.Count(b.String(), "\n") + 1
		fmt.Fprintf(&b, "\tif n.Get() >= 0 {\n\t\t%s\n\t}\n}\n", c.body)
	}
	_, files, warnings := generateSource(t, "paths.templ", b.String())
	built := strings.Count(string(files["paths_templ.go"]), "templstackref.BlockOpen(")
	want := 0
	for i, c := range formPaths {
		at := fmt.Sprintf("paths.templ:%d:", lines[i])
		stop := ""
		for _, w := range warnings {
			if text := w.Error(); strings.Contains(text, at) && strings.Contains(text, "the browser cannot render it again because its body ") {
				stop = text
			}
		}
		switch {
		case c.builds && stop != "":
			t.Errorf("T%d: %s stops:\n%s", i, c.body, stop)
		case !c.builds && stop == "":
			t.Errorf("T%d: %s builds, with a path the generator did not check against the form's input", i, c.body)
		case !c.builds && !strings.Contains(stop, "with a path the generator cannot follow: write a constant path, or f.Name with constant parts"):
			t.Errorf("T%d: %s stops, but not for its path:\n%s", i, c.body, stop)
		}
		if c.builds {
			want++
		}
	}
	if built != want {
		t.Errorf("%d blocks built, want %d", built, want)
	}
}
