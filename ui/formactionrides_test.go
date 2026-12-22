package ui

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

var (
	actionRideShard = NewShard0("uiAction.rideShard", func() templ.Component { return text("<ul>ridden</ul>") })
	actionRides     = NewForm("uiAction.rides", func(cx *Cx, _ struct{ A string }) error {
		cx.Refresh(actionRideShard)
		cx.Stay()
		return nil
	}, Action("/other"), Refreshes(actionRideShard))
)

// A shard of ui.Refreshes behind middleware that did not run for the
// action's page, a shard of a subdirectory for a root layout's form posted
// to `/` say, is not rendered in the stay answer (204, its new content
// comes in a second request) and the server logs it once, however often
// the form is submitted; a shard with no middleware of its own rides.
func TestActionShardBehindOtherMiddlewareIsNotRidden(t *testing.T) {
	withTokens(t, false)
	log := captureShardLog(t)
	h := actionTree()
	body := url.Values{"A": {"1"}, "_shards": {"[" + riderJSON("uiAction.rideShard", "1", "[]", "") + "]"}}.Encode()
	const target = "/other?_form=uiAction.rides"

	rw := sendAction(h, target, actionEncoded, body, true)
	if rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "ridden") || rw.Header().Get(stayHeader) == "" {
		t.Errorf("a shard with no middleware: %d %q %v", rw.Code, rw.Body, rw.Header())
	}
	if strings.Contains(log.String(), "did not run for the call or submission") {
		t.Errorf("warned for a shard that rides: %s", log)
	}

	withGuard(t, shardEndpoint.key, "uiAction.rideShard", &link.Middleware{Package: "test uiAction.rideShard", Own: []func(http.Handler) http.Handler{passOn}})
	for range 2 {
		rw = sendAction(h, target, actionEncoded, body, true)
		if rw.Code != http.StatusNoContent || rw.Body.Len() != 0 || rw.Header().Get(stayHeader) == "" {
			t.Errorf("a shard behind other middleware: %d %q %v, want the stay with no body", rw.Code, rw.Body, rw.Header())
		}
	}
	if n := strings.Count(log.String(), "did not run for the call or submission"); n != 1 || !strings.Contains(log.String(), "uiAction.rideShard") || !strings.Contains(log.String(), "uiAction.rides") {
		t.Errorf("%d warnings, want 1 naming the form and the shard: %s", n, log)
	}
}
