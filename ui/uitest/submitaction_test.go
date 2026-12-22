package uitest

import (
	"net/http"
	"net/url"
	"slices"
	"testing"

	"github.com/yspoof/templstack/ui"
)

// submitActionForm is a form declared with ui.Action.
var submitActionForm = ui.NewForm("uitestSubmitAction.save", func(*ui.Cx, struct{ Email string }) error { return nil }, ui.Action("/?save"))

// Submit posts a form declared with ui.Action where the browser does: to
// its action with _form and _key appended, whatever the page, without
// JavaScript and in place alike.
func TestSubmitPostsToTheAction(t *testing.T) {
	var got []string
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.RequestURI())
		w.WriteHeader(http.StatusNoContent)
	})
	c := New(t, h)
	c.Submit("/other?x=1", submitActionForm, url.Values{"Email": {"a"}})
	c.Submit("/missing/path", submitActionForm.At("k 1"), url.Values{"Email": {"a"}}, InPlace())
	want := []string{"POST /?save&_form=uitestSubmitAction.save", "POST /?save&_form=uitestSubmitAction.save&_key=k+1"}
	if !slices.Equal(got, want) {
		t.Errorf("posted %q, want %q", got, want)
	}
}
