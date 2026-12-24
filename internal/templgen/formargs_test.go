package templgen_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestFormReadAsArgument: the read of a form (Error, Pending, Failed) that a
// component receives as a plain value is reported at the argument, once per
// argument, also nested in another expression; the form itself, a read in
// a function literal, a read that is no plain value and the arguments of
// rx's reactive forms, which the rewrite makes reactive, are not.
func TestFormReadAsArgument(t *testing.T) {
	const head = `package page

import (
	"strings"

	"github.com/yspoof/templstack/ui"
	. "github.com/yspoof/templstack/rx"
)

type Input struct{ Name string }

var _ Signal[int]

var form = ui.NewForm("templgenTest.formargs", func(cx *ui.Cx, in Input) error { return nil })

templ Field(name, text string) {
	<p>{ name }{ text }</p>
}

templ Flag(on bool) {
	<p></p>
}

templ Generic[T any](f ui.Form[T], name string) {
	<p>{ f.Error(name) }</p>
}

templ Wrap(c templ.Component) {
	@c
}

templ Handler(run func()) {
	<p>{ strings.ToUpper("x") }</p>
}

templ Page() {
`
	const warn = " is read once here: a component given "
	const tail = " does not show a later "
	const rest = " of a form submitted in place; pass the form (templ Field[T any](f ui.Form[T], ...)) and read it in the component; nothing to do where every page that shows it is marked csr=false (no form is submitted in place there)"
	for name, c := range map[string]struct {
		body string
		want []string
	}{
		"error":      {`@Field("Name", form.Error("Name"))`, []string{`page.templ:37:17: form.Error("Name")` + warn + "the text" + tail + "error" + rest}},
		"pending":    {`@Flag(form.Pending())`, []string{`page.templ:37:8: form.Pending()` + warn + "the flag" + tail + "pending state" + rest}},
		"failed":     {`@Field("Name", form.Failed())`, []string{`page.templ:37:17: form.Failed()` + warn + "the text" + tail + "failure" + rest}},
		"comparison": {`@Flag(form.Error("Name") != "")`, []string{`page.templ:37:8: form.Error("Name")` + warn + "the text" + tail + "error" + rest}},
		"nested":     {`@Field("Name", strings.ToUpper(form.Error("Name")))`, []string{`page.templ:37:17: form.Error("Name")` + warn + "the text" + tail + "error" + rest}},
		"two":        {`@Field(form.Error("Name"), form.Error("Name"))`, []string{`page.templ:37:9: form.Error("Name")` + warn + "the text" + tail + "error" + rest, `page.templ:37:29: form.Error("Name")` + warn + "the text" + tail + "error" + rest}},
		"children":   {"@Field(\"Name\", form.Error(\"Name\")) {\n\t\t\tx\n\t\t}", []string{`page.templ:37:17: form.Error("Name")` + warn + "the text" + tail + "error" + rest}},
		"component":  {`@Wrap(Field("Name", form.Error("Name")))`, []string{`page.templ:37:22: form.Error("Name")` + warn + "the text" + tail + "error" + rest}},
		"call":       {`{! Field("Name", form.Error("Name")) }`, []string{`page.templ:37:19: form.Error("Name")` + warn + "the text" + tail + "error" + rest}},
		"multiline":  {"@Field(\n\t\t\t\"Name\",\n\t\t\tform.Error(\"Name\"),\n\t\t)", []string{`page.templ:39:4: form.Error("Name")` + warn + "the text" + tail + "error" + rest}},
		"form":       {`@Generic(form, "Name")`, nil},
		"handler":    {`@Handler(func() { form.Reset(); _ = form.Error("Name") })`, nil},
		"constant":   {`@Field("Name", "x")`, nil},
		"templ read": {`<p>{ form.Error("Name") }</p>`, nil},
		"effect":     {`@Effect(form.Pending(), func(v bool) { _ = v })`, nil},
		"effect cmp": {`@Effect(form.Error("Name") != "", func(v bool) { _ = v })`, nil},
		"text":       {`@Text(form.Error("Name"))`, nil},
		"text if":    {`@Text(If(form.Pending(), "saving", form.Failed()))`, nil},
		"text fmt":   {`@Text(Format(form.Error("Name")))`, nil},
		"attr":       {`<button { Attr("disabled", form.Pending())... }></button>`, nil},
		"class":      {`<p { Class("", "busy", form.Pending())... }></p>`, nil},
		"in effect":  {`@Wrap(Field("Name", form.Error("Name")))` + "\n\t" + `@Effect(form.Pending(), func(v bool) { _ = v })`, []string{`page.templ:37:22: form.Error("Name")` + warn + "the text" + tail + "error" + rest}},
	} {
		t.Run(name, func(t *testing.T) {
			_, warnings, err := generateTemplate(t, head+"\t"+c.body+"\n}\n")
			if err != nil {
				t.Fatal(err)
			}
			if got, want := strings.Join(warnings, "\n"), strings.Join(c.want, "\n"); got != want {
				t.Errorf("warnings:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// TestCrossPackageField: a generic component of a package that does not
// hold the form, which reads f.Error(name), generates as the file beside it
// says (UPDATE_GOLDEN=1 writes it); golden crossform renders it from the
// package of the form.
func TestCrossPackageField(t *testing.T) {
	const dir = "testdata/golden/crossform/shared"
	files, _, err := generator.Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := files["field_templ.go"]
	path := filepath.Join(dir, "field_templ.go")
	if *update {
		if err := os.WriteFile(path, got, 0o666); err != nil {
			t.Fatal(err)
		}
	}
	if want, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
		t.Errorf("%s is not what the generator writes (%v); run the test with UPDATE_GOLDEN=1", path, err)
	}
	if !strings.Contains(string(got), "FormError(ctx, f, name)") {
		t.Errorf("the component does not read the form's error:\n%s", got)
	}
}
