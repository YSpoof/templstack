package uitest

import (
	"net/http"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data"
)

// In middleware wrapped around a tree's Handler(), which does not know the
// route, ui.IsPrefetch is true for the runtime's GET prefetch, and for a
// page data request marked X-Templstack-Prefetch only while
// ServerNavigation(false) is set, as ui.IsDataRequest is there: the data
// request of an ssr=false page under the default ServerNavigation(true) is
// no prefetch outside the tree (docs/middlewareruns.md). Outside the tree
// a POST with the framework's headers may be a form submission of a tree
// that ignores them, which a GET never is, so IsPrefetch does not believe
// it there.
func TestIsPrefetchAroundHandler(t *testing.T) {
	var seen []bool
	app := fixture.App()
	c := New(t, http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		seen = append(seen, ui.IsPrefetch(r))
		app.ServeHTTP(rw, r)
	}))
	c.Header.Set("X-Templstack-Prefetch", "1")
	fixture.Mark(t, "/data/shares/{token}", gen.SSROff)
	sent := func(name string, send func() *Answer, want bool) {
		t.Helper()
		seen = nil
		// 405: the tree took the POST for no data request.
		if a := send(); len(seen) != 1 || seen[0] != want || a.Status == http.StatusMethodNotAllowed && want {
			t.Errorf("%s: %d %v, want %t", name, a.Status, seen, want)
		}
	}
	page := func() *Answer { return c.PageData("/data", Read(data.Posts, 1)) }
	marked := func() *Answer { return c.PageData("/data/shares/a", Read(data.Where)) }
	sent("page GET prefetch", func() *Answer { return c.Navigate("/data") }, true)
	sent("data request of a page not marked, ServerNavigation(true)", page, false)
	if a := marked(); a.Status == http.StatusMethodNotAllowed {
		t.Fatalf("the ssr=false page's data request is not answered: %d %q", a.Status, a.Body)
	}
	sent("data request of an ssr=false page, ServerNavigation(true)", marked, false)
	withPageData(t)
	sent("data request of a page not marked, ServerNavigation(false)", page, true)
	sent("data request of an ssr=false page, ServerNavigation(false)", marked, true)
}
