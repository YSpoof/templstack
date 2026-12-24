package templgen_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// The warnings of a value read once, which hold where the browser renders
// again: of a form's error given to a component as text, of a resource
// given to a component as a value, and of a value declared from state.
const (
	onceForm     = `form.Error("") is read once here: a component given the text does not show a later error of a form submitted in place; pass the form (templ Field[T any](f ui.Form[T], ...)) and read it in the component`
	onceResource = `posts.Get(ctx, 1) is read once here: a component given the value does not show a later refresh or argument change; read the resource in the component, or keep the first value with {{ v := posts.Get(ctx, 1) }}`
	onceDeclared = `failed is declared from form.Error(""), which is state: where the browser renders failed again it keeps the first render's value and does not follow form.Error(""); read form.Error("") where failed is used, or declare failed inside the block that uses it`
)

// What follows them in a template that is no page, or a csr=false page,
// which other markup may show.
const (
	onceFormElsewhere   = "; nothing to do where every page that shows it is marked csr=false (no form is submitted in place there)"
	onceRenderedNowhere = "; nothing to do where every page that shows it is marked csr=false (the browser renders nothing again there)"
)

// onceAll are the three warnings of onceBody in a page with the runtime,
// onceShown those in a template other markup may show.
var (
	onceAll   = []string{onceForm, onceResource, onceDeclared}
	onceShown = []string{onceForm + onceFormElsewhere, onceResource + onceRenderedNowhere, onceDeclared + onceRenderedNowhere}
)

// onceBody is markup that gets each of the three warnings.
const onceBody = `	@field(form.Error(""))
	@field(posts.Get(ctx, 1))
	{{ failed := form.Error("") }}
	if form.Failed() != "" {
		<p>{ failed }</p>
	}
`

const onceHead = `package page

import "github.com/yspoof/templstack/ui"

type Input struct{ Name string }

var form = ui.NewForm("templgenTest.once", func(cx *ui.Cx, in Input) error { return nil })

var posts = ui.NewResource1("templgenTest.oncePosts", func(cx *ui.Cx, n int) (string, error) { return "", nil })

templ field(text string) {
	<p>{ text }</p>
}
`

var warningPlace = regexp.MustCompile(`^page\.templ:\d+:\d+: `)

// onceCase checks the warnings of the template onceHead followed by src,
// without their places.
func onceCase(t *testing.T, src string, want []string) {
	t.Helper()
	_, warnings, err := generateTemplate(t, onceHead+src)
	if err != nil {
		t.Fatal(err)
	}
	sameWarnings(t, warnings, want)
}

// sameWarnings checks warnings without their places.
func sameWarnings(t *testing.T, warnings, want []string) {
	t.Helper()
	for i, w := range warnings {
		warnings[i] = warningPlace.ReplaceAllString(w, "")
	}
	if !slices.Equal(warnings, want) {
		t.Errorf("warnings:\n%q\nwant:\n%q", warnings, want)
	}
}

// TestReadOnceOnPages: a page marked csr=false is never rendered by the
// browser, so it gets none of the warnings of a value read once, unless the
// package places it in other markup.
func TestReadOnceOnPages(t *testing.T) {
	const csrOff = "\n//templstack:page csr=false\ntempl SignIn() {\n" + onceBody + "}\n"
	for name, c := range map[string]struct {
		src  string
		want []string
	}{
		"csr=false":                         {csrOff, nil},
		"default":                           {"\n//templstack:page\ntempl SignIn() {\n" + onceBody + "}\n", onceAll},
		"csr=false, placed by another page": {csrOff + "\n//templstack:page\ntempl Home() {\n\t@SignIn()\n}\n", onceShown},
		"a layout":                          {"\n//templstack:layout\ntempl Shell() {\n" + onceBody + "}\n", onceShown},
		"an error page":                     {"\n//templstack:error\ntempl Failed(status int) {\n" + onceBody + "}\n", onceAll},
	} {
		t.Run(name, func(t *testing.T) { onceCase(t, c.src, c.want) })
	}
}

// TestReadOnceInComponents: an unexported component that the package places
// only in markup the browser never renders gets none of the warnings; any
// other component gets them.
func TestReadOnceInComponents(t *testing.T) {
	const part = "\ntempl part() {\n" + onceBody + "}\n"
	page := func(mark, name, body string) string {
		return "\n//templstack:page" + mark + "\ntempl " + name + "() {\n\t" + body + "\n}\n"
	}
	quiet := page(" csr=false", "SignIn", "@part()")
	for name, c := range map[string]struct {
		src  string
		want []string
	}{
		"of a csr=false page":         {quiet + part, nil},
		"through another component":   {page(" csr=false", "SignIn", "@outer()") + "\ntempl outer() {\n\t@part()\n}\n" + part, nil},
		"placing itself":              {quiet + "\ntempl part() {\n\tif false {\n\t\t@part()\n\t}\n" + onceBody + "}\n", nil},
		"also of another page":        {quiet + page("", "Home", "@part()") + part, onceShown},
		"also of an exported one":     {quiet + "\ntempl Shown() {\n\t@part()\n}\n" + part, onceShown},
		"of an unexported error":      {page(" csr=false", "SignIn", "@failed(404)") + "\n//templstack:error\ntempl failed(status int) {\n" + onceBody + "}\n", onceAll},
		"a cycle placed nowhere":      {page(" csr=false", "SignIn", "<p></p>") + "\ntempl part() {\n\t@other()\n" + onceBody + "}\n\ntempl other() {\n\t@part()\n}\n", onceShown},
		"placing only itself":         {page(" csr=false", "SignIn", "<p></p>") + "\ntempl part() {\n\tif false {\n\t\t@part()\n\t}\n" + onceBody + "}\n", onceShown},
		"a cycle of a csr=false page": {quiet + "\ntempl part() {\n\tif false {\n\t\t@other()\n\t}\n" + onceBody + "}\n\ntempl other() {\n\t@part()\n}\n", nil},
		"placed nowhere":              {page(" csr=false", "SignIn", "<p></p>") + part, onceShown},
		"also used as a value":        {quiet + "\nvar held = part\n" + part, onceShown},
		"exported":                    {page(" csr=false", "SignIn", "@Part()") + "\ntempl Part() {\n" + onceBody + "}\n", onceShown},
	} {
		t.Run(name, func(t *testing.T) { onceCase(t, c.src, c.want) })
	}
}

// TestReadOnceSharedComponents: a method component, which a csr=false page
// may not call, and what it places are warned; a generic component is one
// function whatever its type arguments; a shard's function, what a shard's
// literal calls and a component a layout or an error page shares with a
// csr=false page are warned.
func TestReadOnceSharedComponents(t *testing.T) {
	const part = "\ntempl part() {\n" + onceBody + "}\n"
	const generic = "\ntempl part[T any](v T) {\n" + onceBody + "}\n"
	signIn := func(body string) string {
		return "\n//templstack:page csr=false\ntempl SignIn() {\n\t" + body + "\n}\n"
	}
	for name, c := range map[string]struct {
		src  string
		want []string
	}{
		"method":                      {signIn("<p></p>") + "\ntype view struct{}\n\ntempl (v view) part() {\n" + onceBody + "}\n", onceShown},
		"also placed by a method":     {signIn("@part()") + "\ntype view struct{}\n\ntempl (v view) shows() {\n\t@part()\n}\n" + part, onceShown},
		"generic":                     {signIn("@part(1)\n\t@part(\"a\")") + generic, nil},
		"generic of another page":     {signIn("@part(1)") + "\n//templstack:page\ntempl Home() {\n\t@part(\"a\")\n}\n" + generic, onceShown},
		"a shard's function":          {signIn("@part()") + "\nvar held = ui.NewShard0(\"templgenTest.onceFunc\", part)\n" + part, onceShown},
		"called in a shard's literal": {signIn("@part()") + "\nvar held = ui.NewShard0(\"templgenTest.onceLiteral\", func() templ.Component { return part() })\n" + part, onceShown},
		"shared with a layout":        {signIn("@part()") + "\n//templstack:layout\ntempl Shell() {\n\t@part()\n}\n" + part, onceShown},
		"shared with an error page":   {signIn("@part()") + "\n//templstack:error\ntempl Failed(status int) {\n\t@part()\n}\n" + part, onceShown},
	} {
		t.Run(name, func(t *testing.T) { onceCase(t, c.src, c.want) })
	}
}

// TestReadOnceHandWrittenRouteFile: a hand-written file that has the name of
// the route handler is Go as any other, whose calls place a component.
func TestReadOnceHandWrittenRouteFile(t *testing.T) {
	dir := filepath.Join("testdata", "tmpquiet")
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	for name, src := range map[string]string{
		"page.templ":           onceHead + "\n//templstack:page csr=false\ntempl SignIn() {\n\t@part()\n}\n\ntempl part() {\n" + onceBody + "}\n",
		"routes_templstack.go": "package page\n\nimport \"github.com/a-h/templ\"\n\nfunc Home() templ.Component { return part() }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	_, warns, err := generator.Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	var warnings []string
	for _, w := range warns {
		w.File = filepath.Base(w.File)
		warnings = append(warnings, w.Error())
	}
	sameWarnings(t, warnings, onceShown)
}
