package render_test

import (
	"reflect"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// marks returns what Choose reports for each of values in turn.
func marks(rc *render.Context, values ...string) []bool {
	var got []bool
	for _, v := range values {
		got = append(got, rc.Choose(v))
	}
	return got
}

// A multiple select with a form's Field marks every option among the texts
// given back, duplicates too, and its author's selected gives way
// (Matched); a disabled one marks them too and keeps its author's; one
// whose texts are not given (no outcome, a sensitive field) marks nothing
// and keeps its author's; a single select after it marks the first match
// only.
func TestChooseInAMultipleSelect(t *testing.T) {
	rc := &render.Context{}
	rc.BoundTexts([]string{"b", "c"}, true)
	rc.OpenMultiple(false)
	if got, want := marks(rc, "a", "b", "c", "b"), []bool{false, true, true, true}; !reflect.DeepEqual(got, want) || !rc.Matched() {
		t.Errorf("enabled: %v, matched %v; want %v, true", got, rc.Matched(), want)
	}
	rc.CloseSelect()
	if rc.Matched() || rc.Choose("b") {
		t.Error("a closed select marks")
	}
	rc.BoundTexts([]string{"b"}, true)
	rc.OpenMultiple(true)
	if got, want := marks(rc, "a", "b"), []bool{false, true}; !reflect.DeepEqual(got, want) || rc.Matched() {
		t.Errorf("disabled: %v, matched %v; want %v, false", got, rc.Matched(), want)
	}
	rc.BoundTexts(nil, false)
	rc.OpenMultiple(false)
	if got, want := marks(rc, "", "a"), []bool{false, false}; !reflect.DeepEqual(got, want) || rc.Matched() {
		t.Errorf("not given: %v, matched %v; want %v, false", got, rc.Matched(), want)
	}
	rc.BoundTexts(nil, true)
	rc.OpenMultiple(false)
	if got := marks(rc, "", "a"); !reflect.DeepEqual(got, []bool{false, false}) || !rc.Matched() {
		t.Errorf("none sent: %v, matched %v; want none, true", got, rc.Matched())
	}
	rc.BoundTexts([]string{"b", "c"}, true)
	rc.OpenSelect()
	if got, want := marks(rc, "c", "b", "b"), []bool{false, true, false}; !reflect.DeepEqual(got, want) || !rc.Matched() {
		t.Errorf("single: %v, matched %v; want %v, true", got, rc.Matched(), want)
	}
}
