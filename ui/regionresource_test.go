package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
)

// layoutWord is what resourceLayoutWord returns: the layout's followed read
// below shows only its length, so two values of one length render the same
// markup and differ only in the table's r member.
var layoutWord = "ab"

var resourceLayoutWord = NewResource0("uiRegionTest.layoutWord", func(cx *Cx) (string, error) { return layoutWord, nil })

// followedRows reads n rows of resourceRows as generated code writes a
// reactive read: a consumer read whose marker captures the resource.
func followedRows(n int) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return ref.TextRef("0000000a.3", len(resourceRows.Get(ref.Consumed(ctx), n)), resourceRows).Render(ctx, w)
	})
}

// layoutRead is a followed read of resourceLayoutWord outside the region.
var layoutRead = templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
	return ref.TextRef("0000000a.4", len(resourceLayoutWord.Get(ref.Consumed(ctx))), resourceLayoutWord).Render(ctx, w)
})

// regionResourcePage serves page in shownFrame's layout with outer before
// its region, inside the layout's children, and returns the page.
func regionResourcePage(t *testing.T, outer, page templ.Component) string {
	t.Helper()
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/x", nil)
	Page(func(*http.Request) templ.Component {
		return Wrap(layoutOf(shownFrame), templ.Join(outer, PageRegion(page)))
	}).ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	return rec.Body.String()
}

// The page's followed reads are the page's: two pages of one layout that
// read other sets carry them, and keep one frame, so a navigation between
// them swaps the region alone.
func TestFrameDigestLeavesPageResourcesOut(t *testing.T) {
	one := regionResourcePage(t, templ.NopComponent, followedRows(1))
	two := regionResourcePage(t, templ.NopComponent, followedRows(2))
	for name, page := range map[string]string{"one": one, "two": two} {
		if !strings.Contains(page, `"r":[["uiResourceTest.rows"`) {
			t.Errorf("%s: no member r:\n%s", name, page)
		}
	}
	if frameOf(one) == "" || frameOf(one) != frameOf(two) {
		t.Errorf("frames differ: %q %q", frameOf(one), frameOf(two))
	}
}

// A layout's followed read is part of the frame: a value that differs,
// even where the layout's markup does not, gives another frame, so the
// body is replaced and the layout binds the new value.
func TestFrameDigestCoversLayoutResources(t *testing.T) {
	t.Cleanup(func() { layoutWord = "ab" })
	first := regionResourcePage(t, layoutRead, followedRows(1))
	same := regionResourcePage(t, layoutRead, followedRows(2))
	layoutWord = "cd"
	other := regionResourcePage(t, layoutRead, followedRows(1))
	if frameOf(first) == "" || frameOf(first) != frameOf(same) {
		t.Errorf("the page's reads changed the frame: %q %q", frameOf(first), frameOf(same))
	}
	if frameOf(first) == frameOf(other) {
		t.Errorf("the layout's value changed and the frame did not: %q", frameOf(first))
	}
}

// Pages with followed reads and a region name exprs.js and pages.js by
// their content, the files of the build: the r member stays in the page's
// table, never in exprs.js, and two pages of one layout that read other
// sets keep one head digest and one frame.
func TestContentNamesWithResources(t *testing.T) {
	one := regionResourcePage(t, layoutRead, followedRows(1))
	two := regionResourcePage(t, layoutRead, followedRows(2))
	for name, page := range map[string]string{"one": one, "two": two} {
		if !strings.Contains(page, contentAttributes()+`></script>`) {
			t.Errorf("%s: no content names on the script element", name)
		}
		if !strings.Contains(page, `"r":[["uiRegionTest.layoutWord",[],"t","ab"],["uiResourceTest.rows",`) {
			t.Errorf("%s: no member r with both reads", name)
		}
	}
	headOne, headTwo := headDigestAttr.FindStringSubmatch(one), headDigestAttr.FindStringSubmatch(two)
	if headOne == nil || headTwo == nil || headOne[1] != headTwo[1] {
		t.Errorf("head digests differ: %v %v", headOne, headTwo)
	}
	if frameOf(one) == "" || frameOf(one) != frameOf(two) {
		t.Errorf("frames differ: %q %q", frameOf(one), frameOf(two))
	}
	rec := encodingGet(http.MethodGet, AssetsPath+runtimeDir()+"/"+contentName("exprs", exprsAsset()))
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "uiResourceTest") {
		t.Errorf("exprs-X.js: %d, names a resource: %v", rec.Code, strings.Contains(rec.Body.String(), "uiResourceTest"))
	}
}
