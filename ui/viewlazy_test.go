package ui

import (
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// registerView registers a view whose handles are given now, for the tests.
func registerView(key, source, reads string, handles []any) {
	addView(key, source, reads, nil, func() []any { return handles })
}

// forgetView removes the view key, which a test registered.
func forgetView(t *testing.T, key string) {
	t.Cleanup(func() {
		views.Lock()
		defer views.Unlock()
		delete(views.byKey, key)
		views.byName = nil
		views.version++
	})
}

// Rule "nothing a generated init registers reads another package-level
// value at registration": a view's handles are read, and their payload
// written, at first use. A procedure declared with ui.Refreshes(&list),
// list assigned by an init that runs after the view's registration (a
// later file of the package), registers; once list is assigned the
// view's module names it among the procedure's shards.
func TestViewHandlesReadAtFirstUse(t *testing.T) {
	const key = "uiViewTest.LateShard"
	var list Shard0
	add := NewProc0("uiViewTest.lateAdd", func(cx *Cx) bool { return true }, Refreshes(&list))
	addView(key, `[(c0) => (b) => "", ["p"]]`, "() => []", []string{"add"}, func() []any { return []any{add} })
	forgetView(t, key)
	list = NewShard0("uiViewTest.lateList", func() templ.Component { return templ.NopComponent })
	checkViews()
	if got := string(viewsNamed(viewName(key))[0].module().body); !strings.Contains(got, `export const handles = [["uiViewTest.lateAdd","overlap",["uiViewTest.lateList"]]];`) {
		t.Errorf("module:\n%s", got)
	}
}

// A view whose handle is still not created once every package's init ran
// fails at start-up, when a tree's Handler builds its assets (checkViews
// in Assets), naming the view and the handle; so does a handle the wire
// format cannot write.
func TestViewHandleNeverCreated(t *testing.T) {
	const key = "uiViewTest.NeverCreated"
	var save Proc0[int]
	addView(key, `[(c0) => (b) => "", ["p"]]`, "() => []", []string{"save"}, func() []any { return []any{save} })
	forgetView(t, key)
	mustPanic(t, "a handle never created", func() { Assets() }, key, "save", "never created")
	views.Lock()
	delete(views.byKey, key)
	views.Unlock()
	const bad = "uiViewTest.Bad"
	registerView(bad, "[]", "() => []", []any{func() {}})
	forgetView(t, bad)
	mustPanic(t, "a handle the wire cannot write", checkViews, bad, "handle 1")
}
