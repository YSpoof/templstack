//go:build e2e

package e2e_test

import (
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// refreshHiddenKey is the script key of the page's handlers.
const refreshHiddenKey = "e2ef7a10"

// refreshHiddenToken is the token of every render of the page.
const refreshHiddenToken = "REFRESHHIDDENTOKENTOKEN123"

const refreshHiddenExpressions = `[` +
	`[(el) => () => { el.showPopover(); }, ["r"]],` + // 0: show a popover
	`[(dialog) => () => { dialog.showModal(); }, ["r"]],` + // 1: open the dialog as a modal
	`[() => () => { $.refreshPage(); }, []]` + // 2: refresh the page in place
	`]`

// refreshHiddenPage writes the page: a toast popover and a modal dialog
// that a reset render renders hidden, as state a refresh reset; a popover
// every render shows; the button that refreshes inside the dialog. The
// popovers are manual: showing one closes no other.
func refreshHiddenPage(reset bool) string {
	hidden := ""
	if reset {
		hidden = " hidden"
	}
	marker := func(index, refs string) string {
		return ` data-ts-` + refreshHiddenKey + `.` + index + `="` + refreshHiddenToken + ` e click [` + refs + `]"`
	}
	ref := func(id string) string { return ` data-ts-ref="` + refreshHiddenToken + ` ` + id + `"` }
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><link rel="icon" href="data:,">` +
		`<script>` + recorder + `</script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + refreshHiddenToken + `" data-templstack-build="rh1" data-templstack-head="rhhead" data-templstack-frame="rhframe"></script>` +
		`<!--ts^ ` + refreshHiddenToken + `--><title>refresh</title><!--/ts^ ` + refreshHiddenToken + `--></head>` +
		`<body><!--ts& ` + refreshHiddenToken + ` page--><main>` +
		`<button id="openToast"` + marker("0", "0") + `>toast</button>` +
		`<div id="toast" popover="manual"` + hidden + ref("0") + `>saved</div>` +
		`<button id="openShown"` + marker("0", "1") + `>shown</button>` +
		`<div id="shown" popover="manual"` + ref("1") + `>shown</div>` +
		`<button id="openDialog"` + marker("1", "2") + `>dialog</button>` +
		`<dialog id="dialog"` + hidden + ref("2") + `><button id="refresh"` + marker("2", "") + `>refresh</button></dialog>` +
		`</main><!--/ts& ` + refreshHiddenToken + `--></body></html>`
}

// TestRefreshHiddenNotReopened: a refresh in place opens no popover or
// dialog again whose new render is hidden (its state was reset), and opens
// again one whose new render shows it.
func TestRefreshHiddenNotReopened(t *testing.T) {
	gen.RegisterScript(refreshHiddenKey, refreshHiddenExpressions)
	var reset atomic.Bool
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath+"pages.js", jsScript(`export default ["/page"];`))
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc("/page", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "rh1")
		w.Write([]byte(refreshHiddenPage(reset.Load())))
	})
	server := loggedServer(t, mux)
	t.Cleanup(server.Close)
	t.Cleanup(server.CloseClientConnections)
	c, stop := openPageFor(t, server.URL+"/page", time.Minute)
	t.Cleanup(stop)
	perfOpen(t, c, server.URL+"/page")
	regionKeptRun(t, c, `
  $("openToast").click();
  $("openShown").click();
  $("openDialog").click();
  return String(await until(() => $("toast").matches(":popover-open") && $("shown").matches(":popover-open") && $("dialog").open));`,
		"true")
	reset.Store(true) // the next render is the refresh's
	regionKeptRun(t, c, `
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", (event) => resolve(event.detail.swap), { once: true });
  $("refresh").click();
  const swap = await promise;
  return [swap, $("toast").hidden, $("toast").matches(":popover-open"), $("shown").matches(":popover-open"), $("dialog").hidden, $("dialog").open, globalThis.e2eErrors.join(" ")].join(" | ");`,
		"page | true | false | true | true | false | ")
}
