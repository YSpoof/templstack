package render

import (
	"reflect"
	"strings"
	"testing"
)

// A sensitive slice field after a failed submission: the server's f.Values
// gives it empty and not nil (Shown), and member o, from which the
// browser's f.Values decodes the input, writes it [] whether the input
// held elements or nil, so the browser's is an empty array. A template
// reads both alike: len and range see no element, and the translator
// refuses comparing a slice with nil (testdata/rejected/composite.go), the
// one read that would tell nil from empty.
func TestSensitiveSliceShownEmpty(t *testing.T) {
	withOutcomeSpec[outcomeInput](t, "Tags")
	fields, _ := FormSpec("f")
	for _, tags := range [][]string{{"a", "b"}, nil} {
		in := outcomeInput{Title: "t", Tags: tags}
		shown := Shown(reflect.ValueOf(in), fields).Interface().(outcomeInput)
		if shown.Tags == nil || len(shown.Tags) != 0 {
			t.Errorf("%q: the server's Tags %#v", tags, shown.Tags)
		}
		withFormsInBrowser(t, true, nil)
		got := outcomeTable(t, &FormOutcome{Name: "f", Key: "k", Input: reflect.ValueOf(shown), Texts: map[string][]string{"Title": {"t"}, "Tags": {"a", "b"}}})
		if !strings.Contains(got, `"Tags":[]`) || strings.Contains(got, `"a"`) || strings.Contains(got, "null") {
			t.Errorf("%q: member o %s", tags, got)
		}
	}
}
