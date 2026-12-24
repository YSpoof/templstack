package templgen

import (
	"slices"
	"strings"
	"testing"
)

// A component a page renders at page level whose reads are known before
// rendering (componentreads.go): its reads join the page's reads export,
// with the call's arguments for its parameters and the page's captures of
// its hidden handles, transitively through the components it renders, of
// its package or another. A component rendered in a branch, passed on as a
// value, or reading in a branch of its own or by a value only rendering
// gives keeps the page's navigation through the server, saying why.
func TestComponentReads(t *testing.T) {
	const dir = "testdata/compreads"
	g := NewRun()
	kit, _ := generateIn(t, g, dir+"/kit")
	golden(t, dir+"/kit/kit_templ.go", string(kit["kit_templ.go"]))
	golden(t, dir+"/kit/"+FormsFile, string(kit[FormsFile]))
	_, warns := generateIn(t, g, dir)
	golden(t, dir+"/reads.js.golden", g.views[compPkg+"Lifted"].reads+"\n")
	// The reads a view lists warn, at the page, of the fields their
	// components never read; Badge's result, a string, holds none.
	// Viewer, which this file's HeaderBranch follows, is warned of once,
	// as followed. HeaderDependent's p, declared from a read, is an
	// argument of a read the browser follows: it keeps its first value.
	for _, w := range []string{
		"pages.templ:23:5: p is declared from Viewer.Get(ctx, id), which is state: where the browser renders p again it keeps the first render's value and does not follow Viewer.Get(ctx, id); read Viewer.Get(ctx, id) where p is used, or declare p inside the block that uses it; nothing to do where every page that shows it is marked csr=false (the browser renders nothing again there)",
		"pages.templ:17:8: the resource Viewer is followed by the browser, so its whole result is written into the page: field Person.Email is read nowhere in this file; return a view type that holds only what the page shows",
		"pages.templ:43:7: the resource cards is read at internal/templgen/testdata/compreads/kit/kit.templ:6:10 by a component that the view of page Lifted renders, so its whole result reaches the browser on a navigation: field Card.Secret is read nowhere by that component; return a view type that holds only what the page shows",
	} {
		if !slices.Contains(warns, w) {
			t.Errorf("no warning %s\nin %q", w, warns)
		}
	}
	if len(warns) != 3 {
		t.Errorf("warnings %q, want 3", warns)
	}
	want := map[string]string{
		"Lifted":    "",
		"InBranch":  "reads Viewer through Header in a branch (at pages.templ:55:4)",
		"OwnBranch": "renders HeaderBranch, which reads Viewer in a branch (at pages.templ:17:8)",
		"Dependent": "renders HeaderDependent, which reads Viewer with an argument that depends on the read of Viewer (at pages.templ:24:7)",
		"AsValue":   "passes Header, which reads Viewer, to another component as a value, which renders it where and as often as it chooses (at pages.templ:77:8)",
	}
	for page, navigation := range want {
		v, ok := g.verdicts[compPkg+page]
		switch {
		case !ok:
			t.Errorf("%s: no verdict", page)
		case v.Stop != "":
			t.Errorf("%s: no view: %s", page, v.Stop)
		case v.Navigation != navigation:
			t.Errorf("%s: navigation %q\nwant %q", page, v.Navigation, navigation)
		}
		if reads := g.views[compPkg+page].reads; (navigation == "") != strings.HasPrefix(reads, "(") {
			t.Errorf("%s: reads %q for navigation %q", page, reads, navigation)
		}
	}
}

const compPkg = "github.com/yspoof/templstack/internal/templgen/testdata/compreads."
