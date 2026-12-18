package templgen

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A field written as a password input is registered, by its form's input
// type, wherever the generator can follow its type and its path: a
// branch the server does not render, a row's field through f.Name, a
// generic helper of the package and one of another package, whose calls
// resolve them (the helper's own file registers none), a field ui.Sensitive
// names already, a field of another package's input type, named through an
// import of the generated code's own; a call whose path the generator
// cannot follow, or whose input type it cannot name, stops the view. Every spread on a password input takes kind "password", in Go and
// in the browser's code.
func TestPasswordInputsRegistered(t *testing.T) {
	const dir = "testdata/passwords"
	g := NewRun()
	kit, _ := generateIn(t, g, dir+"/kit")
	if src := string(kit["kit_templ.go"]); strings.Contains(src, "RegisterPasswords") || !strings.Contains(src, `"password", "")`) {
		t.Errorf("the helper's file:\n%s", src)
	}
	if got := g.passwords["github.com/yspoof/templstack/internal/templgen/testdata/passwords/kit.PasswordField"]; !slices.Equal(got, []passwordField{{form: 0, param: 1}}) {
		t.Errorf("the helper leaves open %+v", got)
	}
	files, _ := generateIn(t, g, dir)
	src := string(files["pages_templ.go"])
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/passwords"
	registration := regexp.MustCompile(`(?s)templstackui\.RegisterPasswords\(map\[any\]\[\]string\{\n(.*?)\t\}\)`).FindStringSubmatch(src)
	want := []string{`(*Login)(nil): {"Password"},`, `(*SignUp)(nil): {"Code", "Password", "Secret", "Users.0.Pin"},`, `(*templstackh0.Card)(nil): {"Pin"},`}
	if registration == nil || !slices.Equal(strings.Fields(registration[1]), strings.Fields(strings.Join(want, " "))) ||
		!strings.Contains(src, "import templstackh0 \""+pkg+"/kit\"") {
		t.Errorf("the registration, want\n%s\nin\n%s", strings.Join(want, "\n"), src)
	}
	if strings.Count(src, `"password", "")`) != 4 {
		t.Errorf("FormField with kind password, want 4:\n%s", src)
	}
	verdicts := g.Verdicts()
	if v := verdicts[pkg+".Shown"]; v.Stop != "" {
		t.Errorf("Shown stops: %s", v.Stop)
	}
	if v := verdicts[pkg+".Computed"]; !strings.Contains(v.Stop, "writes a password input with secretField(signUp, computed()), whose path the generator cannot follow") {
		t.Errorf("Computed: %q", v.Stop)
	}
	if v := verdicts[pkg+".Unnamed"]; !strings.Contains(v.Stop, "writes a password input with kit.PasswordField(kit.CodeForm, \"Code\"), whose input type the generator cannot follow") {
		t.Errorf("Unnamed: %q", v.Stop)
	}
	if !strings.Contains(g.views[pkg+".Shown"].source, `b.formField(v_f, ((path) => path)(v_path), "password", "")`) {
		t.Errorf("the view:\n%s", g.views[pkg+".Shown"].source)
	}
}

const methodPasswordsSource = `package methods

import "github.com/yspoof/templstack/ui"

type In struct{ Pin, Code string }

var f = ui.NewForm("methods.f", func(*ui.Cx, In) error { return nil })

type panel struct{}

templ (p panel) Field(path string) {
	<input type="password" { f.Field(path)... }/>
}

type box[T any] struct{ v T }

templ (b *box[T]) Field(path string) {
	<input type="password" { f.Field(path)... }/>
}

templ Form() {
	@panel{}.Field("Pin")
	@(&box[int]{}).Field("Code")
}
`

// A method component that takes its password input's path from a
// parameter leaves it to its callers, on a plain receiver and on a
// generic one, as a function does: the call resolves it.
func TestMethodPasswordsOpen(t *testing.T) {
	_, files, _ := generateSource(t, "methods.templ", methodPasswordsSource)
	src := string(files["methods_templ.go"])
	if !strings.Contains(src, `(*In)(nil): {"Code", "Pin"},`) {
		t.Errorf("the registration:\n%s", src)
	}
}
