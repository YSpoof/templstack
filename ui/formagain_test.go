package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/rx/ref"
)

type againChoice struct {
	Yes   bool
	Count int
}

var formAgainChoice = NewForm("uiFormAgain.choice", func(cx *Cx, in againChoice) error { return Again(in) })

// againChoicePage writes the attributes of a select of formAgainChoice's Yes, whose author
// selects "true", and a text input of its Count.
func againChoicePage() http.Handler {
	return Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if err := templruntime.RenderAttributes(ctx, w, w, "select", ref.FormField(ctx, formAgainChoice, "Yes", "select", "")); err != nil {
				return err
			}
			ref.OpenSelectRef(ctx)
			for _, v := range []string{"true", "false"} {
				attrs := append(templ.OrderedAttributes{{Key: "value", Value: v}}, ref.OptionSelectedRef(ctx, v).Items()...)
				if err := templruntime.RenderAttributes(ctx, w, w, "option", append(attrs, ref.OptionInitialRef(ctx, v == "true").Items()...)); err != nil {
					return err
				}
			}
			ref.CloseSelectRef(ctx)
			return templruntime.RenderAttributes(ctx, w, w, "input", ref.FormField(ctx, formAgainChoice, "Count", "value", ""))
		})
	})
}

// After ui.Again a field the visitor sent shows its value, the zero value
// too: the select marks "false", the input writes "0"; a field not sent
// keeps the author's selected and writes no value.
func TestAgainShowsTheFieldsSent(t *testing.T) {
	page := againChoicePage()
	for body, want := range map[string][]string{
		"Yes=false&Count=0": {` value="false" selected`, `name="Count" value="0"`},
		"Count=2":           {` value="true" selected`, `name="Count" value="2"`},
	} {
		rw := submit(page, "/c?_form=uiFormAgain.choice", body, false, nil)
		got := rw.Body.String()
		for _, w := range want {
			if rw.Code != http.StatusUnprocessableEntity || !strings.Contains(got, w) {
				t.Errorf("%s: %d, no %s in %q", body, rw.Code, w, got)
			}
		}
	}
}

type againFill struct{ Name, Token, Secret string }

var formAgainFill = NewForm("uiFormAgain.fill", func(cx *Cx, in againFill) error {
	in.Token, in.Secret = "t0k3n", "hunter2"
	return Again(in)
}, Sensitive("Secret"))

// A field the function of an ui.Again filled and no control shows travels in
// member o, a sensitive one does not: on the document's 422 page and in the
// answer in place.
func TestAgainFieldWithoutAControlTravels(t *testing.T) {
	withPageData(t)
	page := Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if _, err := io.WriteString(w, "<form"); err != nil {
				return err
			}
			if err := templruntime.RenderAttributes(ctx, w, w, "form", ref.FormRef(ctx, formAgainFill)); err != nil {
				return err
			}
			_, err := io.WriteString(w, `><input name="Name"></form>`)
			return err
		})
	})
	const target, body = "/c?_form=uiFormAgain.fill", "Name=ann"
	const want = `"o":[["uiFormAgain.fill","",{"Name":["ann"],"Token":["t0k3n"]},{"Name":"ann","Token":"t0k3n","Secret":""}]]`
	for what, rw := range map[string]*httptest.ResponseRecorder{
		"the page": submit(page, target, body, false, nil),
		"in place": submit(page, target, body, true, func(r *http.Request) { r.Header.Set(valuesHeader, "1") }),
	} {
		if got := rw.Body.String(); rw.Code != http.StatusUnprocessableEntity || !strings.Contains(got, want) || strings.Contains(got, "hunter2") {
			t.Errorf("%s: %d %s", what, rw.Code, got)
		}
	}
}
