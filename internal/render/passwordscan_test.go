package render

import (
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// scanInput is the input of the form f of these tests.
type scanInput struct {
	Pin, Code, Note string
	Rows            []struct{ Pin, Name string }
}

// scanned returns a render that shows a failed submission of f, whose Texts
// are of every field, and its outcome; page has TOKEN for its token.
func scanned(t *testing.T, page string) (*Context, *FormOutcome, []byte) {
	t.Helper()
	withOutcomeSpec[scanInput](t)
	withFormsInBrowser(t, true, nil)
	in := scanInput{Pin: "p", Code: "c", Rows: []struct{ Pin, Name string }{{"rp", "rn"}}}
	o := &FormOutcome{Name: "f", Input: reflect.ValueOf(in), Texts: map[string][]string{"Pin": {"p"}, "Code": {"c"}, "Note": {""}, "Rows.0.Pin": {"rp"}, "Rows.0.Name": {"rn"}}}
	rc := tableRender(t)
	tokens := MarkerTokens
	MarkerTokens = true
	t.Cleanup(func() { MarkerTokens = tokens })
	r := httptest.NewRequest("POST", "/p", nil)
	rc.Request = r.WithContext(WithFormOutcome(r.Context(), o))
	return rc, o, []byte(strings.ReplaceAll(page, "TOKEN", rc.Token()))
}

// formTag returns the start tag of the form name as a page holds it.
func formTag(name string) string {
	return `<form method="post" data-ts-form="TOKEN [&#34;` + name + `&#34;]">`
}

// A password input withholds its field from the outcome of the form it
// stands in, as an HTML parser associates it; one the scan cannot place in
// another marked form counts for every form.
func TestPasswordInputsByForm(t *testing.T) {
	const pin = `<input type="password" name="Pin">`
	for what, c := range map[string]struct {
		page string
		want bool // Pin withheld from f
	}{
		"in the form":                      {formTag("f") + pin + `</form>`, true},
		"in an instance of it":             {`<form data-ts-form="TOKEN [&#34;f&#34;,0,&#34;k&#34;]">` + pin + `</form>`, true},
		"in another":                       {formTag("g") + pin + `</form>` + formTag("f") + `<input name="Pin"></form>`, false},
		"in another, in a noscript":        {formTag("g") + `<noscript>` + pin + `</noscript></form>`, false},
		"outside":                          {formTag("g") + `</form>` + pin, true},
		"in a form without a marker":       {`<form>` + pin + `</form>`, true},
		"in a form of a forged marker":     {`<form data-ts-form="X [&#34;g&#34;]">` + pin + `</form>`, true},
		"in a form of a broken marker":     {`<form data-ts-form="TOKEN g">` + pin + `</form>`, true},
		"of another form by its attribute": {formTag("g") + `<input type="password" name="Pin" form="x"></form>`, true},
		// A form's start tag inside a form is no form to the parser, and the
		// first end tag closes the outer one.
		"in a form nested in another": {formTag("f") + formTag("g") + pin + `</form></form>`, true},
		"after a nested form's end":   {formTag("g") + formTag("g") + `</form>` + pin + `</form>`, true},
		// A template's content is inert: whatever a script makes of it.
		"in a template": {formTag("g") + `<template>` + pin + `</template></form>`, true},
	} {
		rc, o, page := scanned(t, c.page)
		rc.WithholdPasswords(page)
		if _, travels := o.shownTexts()["Pin"]; travels == c.want {
			t.Errorf("%s: withheld %v, want %v", what, !travels, c.want)
		}
		if _, travels := o.shownTexts()["Code"]; !travels {
			t.Errorf("%s: Code is withheld", what)
		}
	}
}

// UnshownFields are the fields whose text travels though no control of the
// form names them, a row's once, without an index.
func TestUnshownFields(t *testing.T) {
	for what, c := range map[string]struct {
		page string
		want []string
	}{
		"none rendered":      {"", []string{"Code", "Pin", "Rows.Name", "Rows.Pin"}},
		"of another form":    {formTag("g") + `<input name="Pin"></form>`, []string{"Code", "Pin", "Rows.Name", "Rows.Pin"}},
		"controls of a kind": {formTag("f") + `<input name="Pin"><select name="Code"></select><textarea name="Rows.4.Name"></textarea><button name="Rows.0.Pin"></button></form>`, nil},
		"a password's":       {formTag("f") + `<input type="password" name="Pin"><input name=Code><p name="Rows.0.Pin"></p></form>`, []string{"Rows.Name", "Rows.Pin"}},
	} {
		rc, _, page := scanned(t, c.page)
		rc.WithholdPasswords(page)
		if form, got := rc.UnshownFields(page); form != "f" || !slices.Equal(got, c.want) {
			t.Errorf("%s: %s %v, want f %v", what, form, got, c.want)
		}
	}
	// Nothing travels: nothing to tell.
	rc, _, _ := scanned(t, "")
	withFormsInBrowser(t, false, nil)
	if form, got := rc.UnshownFields(nil); form != "" || got != nil {
		t.Errorf("without member o: %s %v", form, got)
	}
}
