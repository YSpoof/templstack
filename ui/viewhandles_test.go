package ui

import (
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// Rule "every kind of handle a view may hold is checked at start-up": a
// procedure, a stream, a shard, a resource or a form never created (its
// variable never assigned) fails the view's handles, naming the view and
// the handle, by its variable or, unnamed, by its position; a created one
// of each kind passes.
func TestViewHandleOfEachKindNeverCreated(t *testing.T) {
	const key = "uiViewHandlesTest.Page"
	never := map[string]any{
		"procedure": Proc0[int]{},
		"stream":    Stream0[int]{},
		"shard":     Shard0{},
		"resource":  Resource0[int]{},
		"form":      Form[struct{}]{},
	}
	for kind, h := range never {
		handles := func() []any { return []any{1, h} }
		_, err := viewHandles(key, []string{"n", "late"}, handles)
		want := "ui: the view of page " + key + ": its handle late was never created: assign it in its declaration, or in an init function of its package"
		if err == nil || err.Error() != want {
			t.Errorf("%s named: %v", kind, err)
		}
		_, err = viewHandles(key, nil, handles)
		if err == nil || !strings.Contains(err.Error(), "its handle 2 was never created") {
			t.Errorf("%s unnamed: %v", kind, err)
		}
	}
	created := []any{
		NewProc0("uiViewHandlesTest.proc", func(*Cx) int { return 1 }),
		NewStream0("uiViewHandlesTest.stream", func(*Cx, func(int) error) error { return nil }),
		NewShard0("uiViewHandlesTest.shard", func() templ.Component { return templ.NopComponent }),
		NewResource0("uiViewHandlesTest.resource", func(*Cx) (int, error) { return 1, nil }),
		NewForm("uiViewHandlesTest.form", func(*Cx, struct{}) error { return nil }),
	}
	for _, h := range created {
		if _, err := viewHandles(key, nil, func() []any { return []any{h} }); err != nil {
			t.Errorf("%T created: %v", h, err)
		}
	}
}

// A view holding a shard never created fails at start-up (checkViews in
// Assets), not at its first use.
func TestViewShardNeverCreatedAtStartUp(t *testing.T) {
	const key = "uiViewHandlesTest.NeverShard"
	var list Shard1[int]
	addView(key, `[(c0) => (b) => "", ["h"]]`, "() => []", []string{"list"}, func() []any { return []any{list} })
	forgetView(t, key)
	mustPanic(t, "a shard never created", func() { Assets() }, key, "its handle list was never created")
	views.Lock()
	delete(views.byKey, key)
	views.Unlock()
}
