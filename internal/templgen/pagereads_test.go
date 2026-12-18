package templgen

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Each page of testdata/pageviews that has a view either navigates in the
// browser, its reads known before rendering, or says why it navigates
// through the server; the reads functions themselves are in
// testdata/pageviews/views.js.golden.
func TestPageNavigation(t *testing.T) {
	g := New()
	var warnings []string
	for _, dir := range viewDirs {
		_, warns, err := g.Package(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range warns {
			warnings = append(warnings, filepath.Base(w.File)+":"+strconv.Itoa(w.Line)+":"+strconv.Itoa(w.Column)+": "+w.Msg)
		}
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/pageviews"
	want := map[string]string{
		pkg + ".Home":            "",
		pkg + ".Counter":         "",
		pkg + ".Live":            "",
		pkg + ".Foreign":         "",
		pkg + ".StatsPage":       "",
		pkg + ".EffectPage":      "",
		pkg + ".Called":          "reads countRows in a function literal, which rendering may call (at called.templ:10:40)",
		pkg + ".Twice":           "",
		pkg + ".Posts":           "",
		pkg + "/items/item.Item": "",
		pkg + ".Branch":          "reads countRows in a branch (at branch.templ:16:21)",
		pkg + ".RowPage":         "reads countRows in a row (at row.templ:11:33)",
		pkg + ".HandlerPage":     "",
		pkg + ".Dependent":       "reads listRows with an argument that depends on the read of countRows (at dependent.templ:16:24)",
		pkg + ".Operand":         "reads countRows in the second operand of && or ||, which may not run (at operand.templ:9:24)",
		pkg + ".Assigned":        "reads listRows with an argument that depends on query, which only rendering gives (at assigned.templ:13:24)",
		pkg + ".Counted":         "",
		pkg + ".DerivedPage":     "",
	}
	for component, navigation := range want {
		v, ok := g.verdicts[component]
		switch {
		case !ok:
			t.Errorf("%s: no verdict", component)
		case v.Stop != "":
			t.Errorf("%s: no view: %s", component, v.Stop)
		case v.Navigation != navigation:
			t.Errorf("%s: navigation %q, want %q", component, v.Navigation, navigation)
		}
		reads := g.views[component].reads
		if (navigation == "") != (reads != "null") || navigation == "" && !strings.HasPrefix(reads, "(") {
			t.Errorf("%s: reads %q for navigation %q", component, reads, navigation)
		}
	}
	// A read of a view that navigates in the browser publishes its whole
	// result as a followed read does, and warns as one, once per resource
	// and file, as followed when it is followed too.
	for _, w := range []string{
		"stats.templ:10:10: the resource statsRes is read by the view of page StatsPage, so its whole result reaches the browser on a navigation: field Stats.Drafts is read nowhere by the page; return a view type that holds only what the page shows",
		"twice.templ:18:21: the resource listRows is followed by the browser, so its whole result is written into the page: field Row.ID is read nowhere in this file; return a view type that holds only what the page shows",
	} {
		if !slices.Contains(warnings, w) {
			t.Errorf("no warning %s", w)
		}
	}
	for _, w := range warnings {
		if (strings.Contains(w, "twice.templ") || strings.Contains(w, "effect.templ")) && strings.Contains(w, "read by the view") {
			t.Errorf("doubled: %s", w)
		}
	}
	// A resource passed to a component is passed as the handle: the page
	// has a view, which navigates through the server, since the component
	// may read the resource while rendering.
	if v := g.verdicts[pkg+".Component"]; v.Stop != "" || !strings.HasPrefix(v.Navigation, "passes listRows on whole") {
		t.Errorf("Component: stop %q, navigation %q", v.Stop, v.Navigation)
	}
}
