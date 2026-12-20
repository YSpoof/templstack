package ui

import (
	"context"
	"io"
	"net/http"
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
