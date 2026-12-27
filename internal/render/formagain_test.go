package render

import (
	"reflect"
	"slices"
	"testing"
)

// After ui.Again a field the submission sent shows its value as Format
// writes it, the zero value included: a select marks the option of a bool's
// "false" or an int's "0", a text-like input writes "0", a checkbox or
// radio of the zero value is checked, and member o carries the text; a
// field it did not send shows nothing for the zero value, as before.
func TestAgainShowsAFieldSentAtItsZeroValue(t *testing.T) {
	type input struct {
		Yes   bool
		Count int
		Plan  string
		Other int
	}
	withOutcomeSpec[input](t)
	o := &FormOutcome{Name: "f", Input: reflect.ValueOf(input{Plan: "pro"}), Errors: map[string]string{}, Sent: map[string]bool{"Yes": true, "Count": true, "Plan": true}}
	for path, want := range map[string]string{"Yes": "false", "Count": "0", "Plan": "pro"} {
		if texts := o.FieldTexts(path); !slices.Equal(texts, []string{want}) {
			t.Errorf("FieldTexts(%s): %q, want %q", path, texts, want)
		}
	}
	if texts := o.FieldTexts("Other"); len(texts) != 0 {
		t.Errorf("FieldTexts(Other), not sent: %q", texts)
	}
	if got := o.FieldText("Count"); got != "0" {
		t.Errorf("FieldText(Count): %q", got)
	}
	if got := o.FieldText("Other"); got != "" {
		t.Errorf("FieldText(Other): %q", got)
	}
	if !o.FieldChecked("Count", "0") || o.FieldChecked("Count", "1") || o.FieldChecked("Other", "0") || !o.FieldChecked("Yes", "false") || o.FieldChecked("Yes", "true") {
		t.Error("FieldChecked: a sent zero value is checked, one not sent is not")
	}
	texts := o.shownTexts()
	for path, want := range map[string][]string{"Yes": {"false"}, "Count": {"0"}, "Plan": {"pro"}, "Other": nil} {
		if !slices.Equal(texts[path], want) {
			t.Errorf("member o, %s: %q, want %q", path, texts[path], want)
		}
	}
}

// After ui.Again a nil pointer field is a value not given: no text, no
// option or box marked, also when the submission sent the field, so the
// author's selected or checked stays; a pointer to a value shows that
// value as its element's type writes it, the zero value too.
func TestAgainShowsAPointerField(t *testing.T) {
	type input struct {
		Yes, No, Unset *bool
		Count          *int
	}
	withOutcomeSpec[input](t)
	no, zero := false, 0
	o := &FormOutcome{Name: "f", Input: reflect.ValueOf(input{No: &no, Count: &zero}), Errors: map[string]string{}, Sent: map[string]bool{"Yes": true}}
	for path, want := range map[string]string{"No": "false", "Count": "0"} {
		if texts := o.FieldTexts(path); !slices.Equal(texts, []string{want}) {
			t.Errorf("FieldTexts(%s): %q, want %q", path, texts, want)
		}
		if got := o.FieldText(path); got != want {
			t.Errorf("FieldText(%s): %q, want %q", path, got, want)
		}
	}
	for _, path := range []string{"Yes", "Unset"} {
		if texts := o.FieldTexts(path); len(texts) != 0 || o.FieldText(path) != "" || o.FieldChecked(path, "false") || o.FieldChecked(path, "true") {
			t.Errorf("%s, nil: %q, text %q", path, texts, o.FieldText(path))
		}
	}
	if !o.FieldChecked("No", "false") || o.FieldChecked("No", "true") || !o.FieldChecked("Count", "0") {
		t.Error("FieldChecked: a pointer's value is checked")
	}
	texts := o.shownTexts()
	for path, want := range map[string][]string{"No": {"false"}, "Count": {"0"}, "Yes": nil, "Unset": nil} {
		if !slices.Equal(texts[path], want) {
			t.Errorf("member o, %s: %q, want %q", path, texts[path], want)
		}
	}
}
