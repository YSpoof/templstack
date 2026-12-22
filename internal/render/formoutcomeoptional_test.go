package render

import (
	"reflect"
	"testing"
)

// outcomeChoice is a form's input with choices that must be made: optional
// values, nil when the control was absent or empty, one of them
// sensitive.
type outcomeChoice struct {
	Title string
	News  *bool
	Count *int
	Rate  *float64
	Pin   *int
}

// Rule "A 422 page carries what its controls show", for optional values:
// member o holds the input with null for a choice not made, the value of
// one made, and null for a sensitive one, as the view's f.Values decodes
// it.
func TestOutcomeMemberOptionalValues(t *testing.T) {
	withOutcomeSpec[outcomeChoice](t, "Pin")
	withFormsInBrowser(t, true, nil)
	for _, c := range []struct {
		in   outcomeChoice
		want string
	}{
		{outcomeChoice{Title: "a", Pin: new(1234)},
			`<!--ts= {"o":[["f","",{"Title":["a"]},{"Title":"a","News":null,"Count":null,"Rate":null,"Pin":null}]]}-->`},
		{outcomeChoice{News: new(false), Count: new(0), Rate: new(1.5)},
			`<!--ts= {"o":[["f","",{"Title":["a"]},{"Title":"","News":false,"Count":"0","Rate":"1.5","Pin":null}]]}-->`},
		{outcomeChoice{News: new(true), Count: new(-1)},
			`<!--ts= {"o":[["f","",{"Title":["a"]},{"Title":"","News":true,"Count":"\u002d1","Rate":null,"Pin":null}]]}-->`},
	} {
		o := &FormOutcome{Name: "f", Input: reflect.ValueOf(c.in), Errors: map[string]string{"News": "choose"}, Texts: map[string][]string{"Title": {"a"}}}
		if got := outcomeTable(t, o); got != c.want {
			t.Errorf("%+v:\n got %s\nwant %s", c.in, got, c.want)
		}
	}
}
