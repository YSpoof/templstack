package ui

import (
	"sync"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// Two pages of one route tree whose views have equal text, two placeholder
// pages say, share their content name. When one of them is marked
// ssr=false, the module of that name is the view the browser renders at a
// document load: the tree's handler serves it for that page, whichever of
// the two views the registry lists first, or the page's region would stay
// empty for ever.
func TestViewSameTextOneTreeBrowserPage(t *testing.T) {
	var s treeSet
	spec := treeSpec(webRoot)
	spec.Pages = []string{"/soon", "/later"}
	spec.Views = map[string]string{"/soon": "uiViewTest.Soon", "/later": "uiViewTest.Later"}
	spec.Modes = map[string]link.PageMode{"/later": link.SSROff}
	web := s.addTree(spec)
	viewOf := func(key string) *view {
		v := &view{key: key, source: `[() => (b) => "<h1>Soon</h1>", []]`, reads: "() => []", handles: func() (viewHandleSet, error) { return viewHandleSet{payload: "[]"}, nil }, pkgs: []string{uiPkg, webRoot + "/soon", "runtime"}, inits: []string{webRoot + "/soon"}}
		v.module = sync.OnceValue(v.text)
		return v
	}
	soon, later := viewOf("uiViewTest.Soon"), viewOf("uiViewTest.Later")
	setViews := func(add bool) {
		views.Lock()
		defer views.Unlock()
		for _, v := range []*view{soon, later} {
			if add {
				views.byKey[v.key] = v
			} else {
				delete(views.byKey, v.key)
			}
		}
		views.byName = nil
	}
	setViews(true)
	t.Cleanup(func() { setViews(false) })
	name := later.name()
	if soon.name() != name {
		t.Fatalf("names %q and %q", soon.name(), name)
	}
	// The registry lists the views of a name in the order of a map: every
	// order answers alike.
	for range 64 {
		views.Lock()
		views.byName = nil
		views.Unlock()
		if got := s.viewNamed(web, name); !browserRenders(web, got) {
			t.Fatalf("the module %s of the ssr=false page /later is the view %v, which no ssr=false page of the tree has: it would answer 404", name, got)
		}
	}
}
