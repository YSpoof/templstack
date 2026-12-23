package templgen

import (
	"slices"
	"testing"
)

// RenderKey.InLayout tells the keys a layout reads where its frame counts
// them (docs/layouts.md, "The rule"), whose change may replace the layouts
// with the page: not those it shows through markers the browser follows
// alone, itself or through a component it gives the signal to
// (testdata/layoutframe, a key per shape).
func TestLayoutFrameCountsAKey(t *testing.T) {
	const root = "testdata/layoutframe"
	g := NewRun()
	if _, _, err := g.RootPackage(root); err != nil {
		t.Fatal(err)
	}
	followed := []string{"attribute", "box", "check", "derivedText", "followedByCallee", "handler", "text", "textInABlock", "toggle"}
	counted := []string{
		"area", "argument", "block", "blockInCallee", "blockOnDerived", "className", "conditional", "elseIf", "givenInABlock", "goComponent",
		"readInABlock", "resource", "selectInCallee", "selected", "shard", "spread", "statement", "static",
	}
	var gotFollowed, gotCounted []string
	for _, k := range g.RenderKeys()["github.com/yspoof/templstack/internal/templgen/"+root+".Page"] {
		if k.InLayout {
			gotCounted = append(gotCounted, k.Key)
		} else {
			gotFollowed = append(gotFollowed, k.Key)
		}
	}
	slices.Sort(gotFollowed)
	slices.Sort(gotCounted)
	if !slices.Equal(gotFollowed, followed) {
		t.Errorf("followed %q,\nwant %q", gotFollowed, followed)
	}
	if !slices.Equal(gotCounted, counted) {
		t.Errorf("counted %q,\nwant %q", gotCounted, counted)
	}
}
