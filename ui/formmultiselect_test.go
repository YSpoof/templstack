package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/rx/ref"
)

type tagsInput struct {
	Name string
	Tags []string
	Nums []int
}

var formTags = NewForm("uiFormServe.tags", func(cx *Cx, in tagsInput) error {
	if in.Name == "" {
		return Invalid("Name", "name it")
	}
	return nil
})

// tagsPage writes, as the generator writes them, two multiple selects with
// formTags' Field: Tags, whose author selects a and c, and Nums over ints,
// whose author selects 2.
func tagsPage() http.Handler {
	return Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for _, s := range []struct {
				path            string
				values, initial []string
			}{
				{"Tags", []string{"a", "b", "c"}, []string{"a", "c"}},
				{"Nums", []string{"1", "2", "3"}, []string{"2"}},
			} {
				attrs := append(templ.OrderedAttributes{{Key: "multiple", Value: true}}, ref.FormField(ctx, formTags, s.path, "select", "").Items()...)
				if err := writeTag(ctx, w, "select", attrs, ""); err != nil {
					return err
				}
				ref.OpenMultipleRef(ctx, false)
				for _, v := range s.values {
					option := append(templ.OrderedAttributes{{Key: "value", Value: v}}, ref.OptionSelectedRef(ctx, v).Items()...)
					if err := writeTag(ctx, w, "option", append(option, ref.MultipleInitialRef(ctx, slices.Contains(s.initial, v), false).Items()...), "</option>"); err != nil {
						return err
					}
				}
				ref.CloseSelectRef(ctx)
				if _, err := io.WriteString(w, "</select>"); err != nil {
					return err
				}
			}
			_, err := io.WriteString(w, "<p>"+ref.FormError(ctx, formTags, "Name")+"</p>")
			return err
		})
	})
}

// writeTag writes the start tag of the element name with attrs, then end.
func writeTag(ctx context.Context, w io.Writer, name string, attrs templ.OrderedAttributes, end string) error {
	if _, err := io.WriteString(w, "<"+name); err != nil {
		return err
	}
	if err := templruntime.RenderAttributes(ctx, w, w, name, attrs); err != nil {
		return err
	}
	_, err := io.WriteString(w, ">"+end)
	return err
}

// selectedValues are the options a page marks selected: the value.
var selectedValues = regexp.MustCompile(`<option value="(\w+)" selected>`)

// Requirement "A form's select shows what was sent", a multiple one: a
// document submission that fails validation comes back with exactly the
// options sent selected, none for a select that sent nothing, also where
// its author selected some; before any submission the author's stay.
func TestFormMultipleSelectShowsWhatWasSent(t *testing.T) {
	got := func(rw *httptest.ResponseRecorder) []string {
		var values []string
		for _, m := range selectedValues.FindAllStringSubmatch(rw.Body.String(), -1) {
			values = append(values, m[1])
		}
		return values
	}
	rw := httptest.NewRecorder()
	tagsPage().ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "/tags", nil))
	if want := []string{"a", "c", "2"}; rw.Code != http.StatusOK || !slices.Equal(got(rw), want) {
		t.Errorf("first render: %d, selected %q, want %q", rw.Code, got(rw), want)
	}
	for body, want := range map[string][]string{
		"Tags=b&Tags=c&Nums=1&Nums=3": {"b", "c", "1", "3"},
		"Tags=b&Tags=zz":              {"b"},
		"Nums=2":                      {"2"},
		"":                            nil,
	} {
		rw := submit(tagsPage(), "/tags?_form=uiFormServe.tags", body, false, nil)
		if rw.Code != http.StatusUnprocessableEntity || !slices.Equal(got(rw), want) {
			t.Errorf("%q: %d, selected %q, want %q in %q", body, rw.Code, got(rw), want, rw.Body)
		}
	}
}
