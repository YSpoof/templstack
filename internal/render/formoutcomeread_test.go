package render

import (
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// Member o travels, with the default, only where the browser may render
// what the failed submission of its form gives back: a binding or block that
// reads it (UseOutcome), or a page the browser renders from a view that
// reaches the form; never on a page without a failure, whose table is the
// same whatever its bindings read.
func TestOutcomeMemberWhereItIsRead(t *testing.T) {
	withOutcomeSpec[outcomeInput](t, "Password")
	withFormsInBrowser(t, false, map[string][]string{"view": {"f"}, "other": {"g"}})
	o := func() *FormOutcome {
		return &FormOutcome{Name: "f", Input: reflect.ValueOf(outcomeInput{Title: "t", Password: "hunter2"}), Texts: map[string][]string{"Title": {"t"}, "Password": {"hunter2"}}}
	}
	for name, c := range map[string]struct {
		note []string
		view string
		in   bool // the browser renders the page (ssr=false)
		want bool
	}{
		"nothing reads it":            {},
		"a binding reads it":          {note: []string{"g", "f", "f"}, want: true},
		"a binding of another form":   {note: []string{"g"}},
		"a page the browser renders":  {view: "view", in: true, want: true},
		"its view reaches another":    {view: "other", in: true},
		"a view the server navigates": {view: "view"},
	} {
		for _, failed := range []bool{true, false} {
			rc := tableRender(t)
			rc.Request, rc.RouteView, rc.BrowserView = httptest.NewRequest("POST", "/p", nil), c.view, c.in
			if failed {
				rc.Request = rc.Request.WithContext(WithFormOutcome(rc.Request.Context(), o()))
			}
			for _, form := range c.note {
				rc.UseOutcome(form)
			}
			got := rc.SignalTable()
			if strings.Contains(got, `"o":[["f","",{"Title":["t"]},{"Title":"t","Password":"",`) != (c.want && failed) || !failed && strings.Contains(got, `"o"`) || strings.Contains(got, "hunter2") {
				t.Errorf("%s, failed %v: %s", name, failed, got)
			}
		}
	}
	// Outside a render, and in one without a table, noting does nothing.
	(&Context{}).UseOutcome("f")
	(*Context)(nil).UseOutcome("f")
}
