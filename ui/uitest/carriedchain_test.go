package uitest

import (
	"net/http"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data/guarded"
)

// Carried returns nil for a set whose resource's own middleware answered
// itself: the call's answer stands, and the resource's own request gets
// the middleware's answer. Once the middleware hands the request on, the
// same set rides.
func TestCarriedOwnChainAnswers(t *testing.T) {
	c := New(t, fixture.App())
	a := c.ShowingResources(Shown(guarded.Secret)).Call(fixture.RideSecret)
	if a.Status != http.StatusOK || Value[int](a) != 1 {
		t.Fatalf("the call: %d %q", a.Status, a.Body)
	}
	if a.Carried(guarded.Secret) != nil {
		t.Errorf("the guard answered itself, yet the set rides: %s", a.Body)
	}
	if s := c.Resource(guarded.Secret).Status; s != http.StatusForbidden {
		t.Errorf("the resource's own request: %d", s)
	}
	c.SetCookie("member", "1")
	a = c.ShowingResources(Shown(guarded.Secret)).Call(fixture.RideSecret)
	if got := a.Carried(guarded.Secret); got == nil || Value[string](got) != "the members' secret" {
		t.Errorf("a member: %d %q", a.Status, a.Body)
	}
}
