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

type hiddenInput struct {
	S     string
	N     int
	B     bool
	P     *bool
	Fixed bool
}

var formHidden = NewForm("uiFormHidden.carry", func(cx *Cx, in hiddenInput) error {
	formRuns.Add(1)
	if in.S == "again" {
		in.B = true
		return Again(in)
	}
	return Invalid("", "x")
})

// hiddenPage writes a hidden input of formHidden over each field, as the
// generator rewrites { f.Field(path)... } on one: kind "hidden" without a
// value of the author's, kind "name" beside value="true".
func hiddenPage() http.Handler {
	return Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for _, path := range []string{"S", "N", "B", "P"} {
				if _, err := io.WriteString(w, `<input type="hidden"`); err != nil {
					return err
				}
				if err := templruntime.RenderAttributes(ctx, w, w, "input", ref.FormField(ctx, formHidden, path, "hidden", "")); err != nil {
					return err
				}
				io.WriteString(w, ">")
			}
			io.WriteString(w, `<input type="hidden" value="true"`)
			if err := templruntime.RenderAttributes(ctx, w, w, "input", ref.FormField(ctx, formHidden, "Fixed", "name", "")); err != nil {
				return err
			}
			_, err := io.WriteString(w, ">")
			return err
		})
	})
}

// What a hidden input with Field writes over each type: nothing on the
// first render, so the browser sends "", which a string, an int and a
// *bool (nil) take and a bool refuses (is not yes or no); after a failure
// the text sent, after ui.Again the value as its type writes it. One with
// the author's value keeps that value whatever was sent.
func TestHiddenInputs(t *testing.T) {
	rw := httptest.NewRecorder()
	hiddenPage().ServeHTTP(rw, httptest.NewRequest("GET", "/h", nil))
	first := rw.Body.String()
	for _, want := range []string{`name="S">`, `name="N">`, `name="B">`, `name="P">`, `value="true" name="Fixed">`} {
		if !strings.Contains(first, want) {
			t.Errorf("first render: no %s in %q", want, first)
		}
	}
	// What the browser sends back from the first render.
	sent := submit(hiddenPage(), "/h?_form=uiFormHidden.carry", "S=&N=&B=&P=&Fixed=true", true, nil)
	if body := sent.Body.String(); sent.Code != http.StatusUnprocessableEntity || !strings.Contains(body, `"B":"is not yes or no"`) {
		t.Errorf("first render sent back: %d %q", sent.Code, body)
	}
	for body, want := range map[string][]string{
		// A failure gives back the text sent; the author's value stays.
		"S=a&N=2&B=true&P=false&Fixed=false": {`name="S" value="a">`, `name="N" value="2">`, `name="B" value="true">`, `name="P" value="false">`, `value="true" name="Fixed">`},
		// After ui.Again: the input's values, B set by the function.
		"S=again&N=0&P=": {`name="S" value="again">`, `name="N" value="0">`, `name="B" value="true">`, `name="P">`, `value="true" name="Fixed">`},
	} {
		rw := submit(hiddenPage(), "/h?_form=uiFormHidden.carry", body, false, nil)
		got := rw.Body.String()
		for _, w := range want {
			if rw.Code != http.StatusUnprocessableEntity || !strings.Contains(got, w) {
				t.Errorf("%s: %d, no %s in %q", body, rw.Code, w, got)
			}
		}
	}
}
