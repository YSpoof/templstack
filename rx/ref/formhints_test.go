package ref_test

import (
	"html"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

// Requirement "A field's hints stay described" (ui.DescribedBy): the ids
// of the hints come first in aria-describedby, the error's id last while
// one shows, and the marker carries them as its 4th member.
func TestFormFieldHints(t *testing.T) {
	marker := func(capture, key, path, hints string) string {
		id := render.FormErrorID("refForm.field", key, path)
		return ` data-ts-field="` + html.EscapeString(`[`+capture+`,"`+path+`","`+id+`","`+hints+`"]`) + `"`
	}
	failed := failedField(t, "", refFieldInput{Name: "Ann"}, map[string]string{"Name": "is taken"})
	shown := `["refForm.field",{"Name":"is taken"}]`
	for _, test := range []struct {
		what, want string
		got        func() string
	}{
		{"no error", ` name="Name" aria-describedby="nameHint"` + marker(`["refForm.field",{}]`, "", "Name", "nameHint"), func() string {
			return fieldHTML(renderCtx("/signup"), refField, "Name", "value", "", "nameHint")
		}},
		{"an error", ` name="Name" value="Ann" aria-invalid="true" aria-describedby="nameHint more ts:refForm.field:Name"` + marker(shown, "", "Name", "nameHint more"), func() string {
			return fieldHTML(failed, refField, "Name", "value", "", "nameHint", "more")
		}},
		{"another field's error", ` name="Age" aria-describedby="ageHint"` + marker(shown, "", "Age", "ageHint"), func() string {
			return fieldHTML(failed, refField, "Age", "value", "", "ageHint")
		}},
		{"an instance", ` name="Name" aria-describedby="h&lt;1&gt;"` + marker(`["refForm.field","7",{}]`, "7", "Name", "h<1>"), func() string {
			return fieldHTML(renderCtx("/signup"), refField.At("7"), "Name", "value", "", "h<1>")
		}},
		// A hidden input is described by nothing.
		{"hidden", ` name="Name"`, func() string { return fieldHTML(renderCtx("/signup"), refField, "Name", "hidden", "", "nameHint") }},
		{"name", ` name="Name"`, func() string { return fieldHTML(renderCtx("/signup"), refField, "Name", "name", "", "nameHint") }},
	} {
		if got := test.got(); got != test.want {
			t.Errorf("%s:\n%s\nwant\n%s", test.what, got, test.want)
		}
	}
}

// An id of ui.DescribedBy that is empty, holds whitespace or is no UTF-8
// panics, naming the form, rather than writing ids a screen reader splits
// otherwise.
func TestFormFieldBadHint(t *testing.T) {
	for _, id := range []string{"", "a b", "a\tb", "a\nb", "a\fb", "a\rb", "a\xffb"} {
		got := recoverText(func() { ref.FormField(renderCtx("/signup"), refField, "Name", "value", "", "ok", id) })
		if !strings.Contains(got, `form "refForm.field": Field: ui.DescribedBy: `+strconv.Quote(id)+" is no id: write a text without whitespace") {
			t.Errorf("%q: %s", id, got)
		}
	}
}
