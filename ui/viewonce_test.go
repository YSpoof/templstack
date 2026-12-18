package ui

import (
	"testing"
)

// A view's handles function is called once (sync.OnceValues in addView):
// the start-up check, the forms each view navigation's request asks for
// (viewForms, from viewFormsPlaced) and the module served to each request
// share its one payload.
func TestViewHandlesCalledOnce(t *testing.T) {
	const key = "uiViewOnceTest.Page"
	save := NewForm("uiViewOnceTest.save", func(*Cx, struct{}) error { return nil })
	calls := 0
	addView(key, `[(c0) => (b) => "", ["F"]]`, "() => []", []string{"save"}, func() []any {
		calls++
		return []any{save}
	})
	forgetView(t, key)
	checkViews()
	for range 2 {
		if forms := viewForms(key); len(forms) != 1 || forms[0] != "uiViewOnceTest.save" {
			t.Errorf("forms %q", forms)
		}
		if body := viewsNamed(viewName(key))[0].module().body; len(body) == 0 {
			t.Error("empty module")
		}
	}
	if calls != 1 {
		t.Errorf("handles called %d times, want 1", calls)
	}
}
