package templgen

import (
	"strings"
	"testing"
)

// A generic component over ui.Form[T] that reads the form's Name stops
// with the form's own type-parameter phrase (typeParamPhrase): Name is not
// one of what such a component may read, as At and Values. The rows path
// is no constant: a constant one is refused first, as T has no such row
// field.
func TestGenericFormNameStops(t *testing.T) {
	dir := tempModule(t, map[string]string{
		"page/data.go": "package page\n\nimport \"github.com/yspoof/templstack/ui\"\n\ntype Signup struct{ Email string }\n\n" +
			"var signup = ui.NewForm(\"page.signup\", func(cx *ui.Cx, in Signup) error { return nil })\n",
		"page/page.templ": "package page\n\nimport (\n\t\"github.com/yspoof/templstack/ui\"\n\n\t. \"github.com/yspoof/templstack/rx\"\n)\n\n" +
			"templ Named() {\n\t{{ shown := State(ctx, true) }}\n\tif shown.Get() {\n\t\t@nameOf(signup, \"Items\")\n\t}\n}\n\n" +
			"templ nameOf[T any](f ui.Form[T], rows string) {\n\t<input name={ f.Name(rows, 0, \"Email\") }/>\n}\n",
	})
	_, warnings := generateIn(t, NewRun(), dir+"/page")
	all := strings.Join(warnings, "\n")
	want := "because its body reads f of type ui.Form[T], which holds a type parameter: a generic component may only read Error, ErrorFor, Pending, Failed, Attrs, Progress, Sent and Total of such a form"
	if !strings.Contains(all, want) {
		t.Errorf("no warning with\n%s\nin\n%s", want, all)
	}
}
