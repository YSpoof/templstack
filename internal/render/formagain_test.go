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
		if text, ok := o.FieldSent(path); !ok || text != want {
			t.Errorf("FieldSent(%s): %q %v, want %q", path, text, ok, want)
		}
	}
	if text, ok := o.FieldSent("Other"); ok || text != "" {
		t.Errorf("FieldSent(Other), not sent: %q %v", text, ok)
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
