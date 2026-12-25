//go:build e2e

package e2e_test

import (
	_ "embed"
	"net/http"
	"reflect"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed detailE2e.js
var detailDriver string

// detailKey is the script key of the page's expression table: 0 shows the
// pairing; 1 is the window handler of app:state, which reads it with
// rx.DetailOf; 2 dispatches a struct, as rx.Dispatch translates.
const detailKey = "e2ede7a2"

const (
	pairingType = `{State:t,Peer:t,LAN:b,Code:t}`
	pairingNone = `{"State":"none","Peer":"","LAN":false,"Code":""}`
	pairingCell = `[[1,"` + pairingType + `",` + pairingNone + `]]`
)

const detailExpressions = `[` +
	`[(s) => [s.get().State, s.get().Peer, $.formatBool(s.get().LAN), s.get().Code].join("|"), ["s` + pairingType + `"]],` +
	`[(s) => (e) => { s.set($.detailOf(e, ({State: "none", Peer: "", LAN: false, Code: ""}), "` + pairingType + `")); }, ["s` + pairingType + `"]],` +
	`[() => (e$) => { $.dispatch(e$, "app:track", ({ID: 7n, Title: null, Tags: ["a", "é"]})); }, []]` +
	`]`

var detailPage = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Details</title>` +
	`<script src="/e2e/recorder.js"></script>` +
	`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="detail1"></script></head><body>` +
	`<p id="seen"` + optionsMarkerOf(detailKey, "1", "w", "app:state", pairingCell) + `><!--ts$ ` + pageToken + ` ` + detailKey + `.0 ` + pairingCell + `-->none||false|<!--/ts$ ` + pageToken + `--></p>` +
	`<button id="send"` + optionsMarkerOf(detailKey, "2", "e", "click", `[]`) + `>send</button>` +
	`<script type="module" src="/e2e/detail.js"></script></body></html>`

// TestStructuredDetailsInTheBrowser: an object that the page's own script
// sends reaches a handler as a struct when it fits, and as the fallback when
// it does not; a struct a handler dispatches reaches the script as a plain
// object.
func TestStructuredDetailsInTheBrowser(t *testing.T) {
	gen.RegisterScript(detailKey, detailExpressions)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", e2eScript(recorder))
	mux.Handle("/e2e/detail.js", e2eScript(detailDriver))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(detailPage))
	})
	seen := realTimeResult(t, mux, "/")
	const none = "none||false|"
	want := map[string]any{
		"before":    none,
		"fits":      "paired|Galaxy de Ana|true|4821",
		"malformed": none,
		"again":     "waiting||false|7",
		"missing":   none,
		"received":  []any{`{"ID":7,"Title":null,"Tags":["a","é"]}`},
		"errors":    []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}
