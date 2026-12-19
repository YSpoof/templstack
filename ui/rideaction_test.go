package ui

import (
	"context"
	"encoding/json/v2"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/rx/ref"
)

// The region of the ride tests: a live shard of rows, each placing an
// instance of rideSave, a form that refreshes the region.
var (
	rideRegion = NewShard0("uiRideTest.region", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for _, id := range []string{"a1", "b2"} {
				var b strings.Builder
				if err := templruntime.RenderAttributes(ctx, &b, &b, "form", ref.FormRef(ctx, rideSave.At(id))); err != nil {
					return err
				}
				_, _ = io.WriteString(w, "<form"+b.String()+"><button>"+id+"</button></form>")
			}
			return nil
		})
	}, Live())
	rideSave Form[struct{ Case string }]
	rideCall = NewProc0("uiRideTest.call", func(cx *Cx) int { cx.Refresh(rideRegion); return 1 }, Refreshes(rideRegion))
)

// The form refers to the region, whose render places it: assigned here
// to break the initialization cycle.
func init() {
	rideSave = NewForm("uiRideTest.save", func(cx *Cx, in struct{ Case string }) error {
		cx.Refresh(rideRegion)
		cx.Stay()
		return nil
	}, Refreshes(rideRegion))
}

// A shard's render is the same bytes whichever answer carries it: the
// render that rides in a form's stay answer (at any page address: a slash,
// a query, a parameter segment) or in a procedure's answer, and the
// shard's own answer, so the digest the ride reported gets a 204 from the
// shard's own request, which a live frame's change notice makes.
func TestRiddenRenderMatchesTheShardRequest(t *testing.T) {
	withTokens(t, false)
	captureCallLog(t)
	rider := riderJSON("uiRideTest.region", "1", "[]", "")
	own := postShard("uiRideTest.region", `{"instance":"1","args":[],"signals":{}}`, nil)
	if own.Code != http.StatusOK {
		t.Fatalf("shard request: %d %q", own.Code, own.Body)
	}
	carriers := map[string]func() (inlineEntry, string){}
	for _, page := range []string{"/", "/items", "/items/", "/items/7?q=go&n=1", "/items/7/?q=go"} {
		carriers["form at "+page] = func() (inlineEntry, string) {
			sep := "?"
			if strings.Contains(page, "?") {
				sep = "&"
			}
			rw := submit(editPage(false), page+sep+"_form=uiRideTest.save&_key=a1", "Case=x&"+shardsValue(rider), true, nil)
			var answer shardsAnswer
			if rw.Code != http.StatusOK || json.Unmarshal(rw.Body.Bytes(), &answer) != nil || len(answer.Shards) != 1 {
				return inlineEntry{}, rw.Body.String()
			}
			return answer.Shards[0], ""
		}
	}
	carriers["procedure"] = func() (inlineEntry, string) {
		rw := flightCall("uiRideTest.call", envelope("[]", rider))
		var answer shardsAnswer
		if rw.Code != http.StatusOK || json.Unmarshal(rw.Body.Bytes(), &answer) != nil || len(answer.Shards) != 1 {
			return inlineEntry{}, rw.Body.String()
		}
		return answer.Shards[0], ""
	}
	for name, carry := range carriers {
		entry, failed := carry()
		if failed != "" || entry.HTML == nil {
			t.Errorf("%s: no entry: %q", name, failed)
			continue
		}
		if *entry.HTML != own.Body.String() || entry.Digest != own.Header().Get(digestHeader) {
			t.Errorf("%s: the ride differs from the shard's own answer:\n ride %q %s\n  own %q %s", name, *entry.HTML, entry.Digest, own.Body, own.Header().Get(digestHeader))
		}
		again := postShard("uiRideTest.region", `{"instance":"1","args":[],"signals":{}}`, func(r *http.Request) { r.Header.Set(digestHeader, entry.Digest) })
		if again.Code != http.StatusNoContent || again.Body.Len() != 0 {
			t.Errorf("%s: the shard request with the ridden digest: %d, %d bytes", name, again.Code, again.Body.Len())
		}
	}
}
