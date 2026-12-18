package uitest

import (
	"net/http"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed"
)

// Several route trees of the test binary have the page / (the fixture's
// and slashed among them): a client whose handler hands the address to
// none of them asks every tree, finds more than one, and HasView and
// RendersInBrowser fail the test, rather than answering for one of them.
func TestOnePageOfSeveralTrees(t *testing.T) {
	withPageData(t)
	_, _ = fixture.App(), slashed.Handler() // both trees registered
	c := New(t, http.NotFoundHandler())
	const reached = ` route trees have a page "/", and the client's handler hands its address to none: make the client of one tree's Handler`
	mustFail(t, func(ft testing.TB) { c.With(ft).HasView("/") }, "uitest.HasView: ", reached)
	mustFail(t, func(ft testing.TB) { c.With(ft).RendersInBrowser("/") }, "uitest.RendersInBrowser: ", reached)
}
