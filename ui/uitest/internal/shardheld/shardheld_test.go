// Package shardheld_test serves a route tree whose page calls a component
// of another package, kit, that reads kit's unexported shard: kit's forms
// file registers the shard's handle (RegisterHandles) and the page's view
// holds it through that registry. Regenerate its Go with
//
//	go run ./cmd/templstack generate ui/uitest/internal/shardheld
package shardheld_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/uitest"
	"github.com/yspoof/templstack/ui/uitest/internal/shardheld"
)

// The page renders kit.Status with the shard's registered name, which
// kit's registry gives the page's view for kit's unexported feed: in each
// mode its reactive attribute and text carry ["shardheld.feed"], and in
// development the page's view record captures it; the page has a view.
func TestHeldShardHandle(t *testing.T) {
	for _, dev := range []bool{false, true} {
		t.Run(map[bool]string{false: "production", true: "development"}[dev], func(t *testing.T) {
			defer render.SwitchDev(dev)()
			c := uitest.New(t, shardheld.Handler())
			a := c.Get("/")
			body := strings.ReplaceAll(a.Body, render.PageToken(a.Body), "TOKEN")
			for _, want := range []string{
				`<p class="status" aria-busy="false" data-ts-0dd5303c.0="TOKEN b aria-busy [&#34;shardheld.feed&#34;]">`,
				`<!--ts$ TOKEN 0dd5303c.1 ["shardheld.feed"]-->`,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("no %s in\n%s", want, body)
				}
			}
			if view := `,["shardheld.feed"],[]]}-->`; a.Status != http.StatusOK || strings.Contains(body, view) != dev || !c.HasView("/") {
				t.Errorf("status %d, view record %v, HasView %v:\n%s", a.Status, strings.Contains(body, view), c.HasView("/"), body)
			}
		})
	}
}
