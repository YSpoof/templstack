//go:build e2e

package e2e_test

import (
	"context"
	"html"
	"net/http"
	"reflect"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// lazyHiddenKey is the script key of this test's expression table.
const lazyHiddenKey = "e2e7a1e5"

// lazyHiddenExpressions is the table; the comment on each line gives its index.
const lazyHiddenExpressions = `[` +
	`[(tab) => () => { tab.set("docs"); }, "s"],` + // 0: the docs tab
	`[(tab) => () => { tab.set("files"); }, "s"],` + // 1: the files tab
	`[(tab) => tab.get() !== "docs", "s"],` + // 2: hidden?={ tab.Get() != "docs" }
	`[(tab) => tab.get() !== "files", "s"]` + // 3: hidden?={ tab.Get() != "files" }
	`]`

// lazyHiddenMarker writes the attribute of a marker of this test's table; the
// tab is the state of signal 0, "docs" at first.
func lazyHiddenMarker(ctx context.Context, index, spec string) string {
	return ` data-ts-` + lazyHiddenKey + `.` + index + `="` + html.EscapeString(render.From(ctx).Marker(spec+` [[0,"t","docs"]]`)) + `"`
}

// The two panels' islands: placed with Lazy at page level, each inside an
// element whose hidden attribute follows the tab.
var (
	lazyHiddenDocs = ui.NewShard0("e2eLazyHidden.docs", func() templ.Component {
		return rawHTML(func(ctx context.Context) string { return `<p id="docsContent">docs</p>` })
	})
	lazyHiddenFiles = ui.NewShard0("e2eLazyHidden.files", func() templ.Component {
		return rawHTML(func(ctx context.Context) string { return `<p id="filesContent">files</p>` })
	})
)

// lazyHiddenPage is two tabs and two panels. The docs panel is shown at first,
// the files panel hidden:
//
//	<button { OnClick(tab.Set("files")) }>Files</button>
//	<div hidden?={ tab.Get() != "files" }>@files.Lazy(Spinner())</div>
func lazyHiddenPage() templ.Component {
	buttons := rawHTML(func(ctx context.Context) string {
		return `<button id="tabDocs"` + lazyHiddenMarker(ctx, "0", "e click") + `>Docs</button>` +
			`<button id="tabFiles"` + lazyHiddenMarker(ctx, "1", "e click") + `>Files</button>`
	})
	docs := inOrder(
		rawHTML(func(ctx context.Context) string {
			return `<div id="docsPanel"` + lazyHiddenMarker(ctx, "2", "b hidden") + `>`
		}),
		lazyHiddenDocs.Lazy(rawHTML(func(ctx context.Context) string { return `<p id="docsFallback">loading</p>` })),
		rawHTML(func(ctx context.Context) string { return `</div>` }),
	)
	files := inOrder(
		rawHTML(func(ctx context.Context) string {
			return `<div id="filesPanel" hidden` + lazyHiddenMarker(ctx, "3", "b hidden") + `>`
		}),
		lazyHiddenFiles.Lazy(rawHTML(func(ctx context.Context) string { return `<p id="filesFallback">loading</p>` })),
		rawHTML(func(ctx context.Context) string { return `</div>` }),
	)
	head := rawHTML(func(ctx context.Context) string {
		return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Lazy hidden</title><script src="/e2e/recorder.js"></script>`
	})
	open := rawHTML(func(ctx context.Context) string { return `</head><body>` })
	end := rawHTML(func(ctx context.Context) string {
		return `<script type="module" src="/e2e/lazyHidden.js"></script></body></html>`
	})
	return inOrder(head, ui.Scripts(), open, buttons, docs, files, end)
}

// lazyHiddenDriver acts as a visitor: it counts the shard requests by name
// after each step. It runs in real time (?real), where IntersectionObserver
// reports, and posts what it saw.
const lazyHiddenDriver = `const wait = (ms) => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ms); return promise; };
const until = async (check, what) => {
  for (let i = 0; i < 300; i++) {
    if (check()) return;
    await wait(10);
  }
  throw new Error("timed out waiting for " + what);
};
const one = (selector) => document.querySelector(selector);
const requested = () => performance.getEntriesByType("resource").filter((e) => e.name.includes("/_templstack/shard/")).map((e) => new URL(e.name).pathname.split("/").at(-1));
const seen = {};
try {
  seen.ready = await e2eReady();
  globalThis.sameDocument = true;
  // At load: the visible tab's island is requested, the hidden one waits.
  await until(() => one("#docsContent") !== null, "the docs content");
  await wait(500);
  seen.atLoad = requested();
  seen.filesWaits = one("#filesContent") === null && one("#filesPanel").hidden && one("#filesFallback") !== null;
  // The switch: a click, no navigation; the files island loads on its first show.
  one("#tabFiles").click();
  await until(() => one("#filesContent") !== null, "the files content");
  seen.afterSwitch = requested();
  seen.switched = one("#docsPanel").hidden && !one("#filesPanel").hidden;
  // Back and forth: no request, the contents stay.
  one("#tabDocs").click();
  await wait(500);
  one("#tabFiles").click();
  await wait(500);
  one("#tabDocs").click();
  await wait(500);
  seen.afterBack = requested();
  seen.contentsStay = one("#docsContent") !== null && one("#filesContent") !== null && !one("#docsPanel").hidden && one("#filesPanel").hidden;
  seen.noNavigation = globalThis.sameDocument === true && performance.getEntriesByType("navigation").length === 1;
} catch (error) {
  seen.failure = String(error);
}
seen.consoleErrors = globalThis.e2eErrors;
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
`

// TestLazyShardBehindHiddenInRealTime is the recipe "show a shard by client
// state": tabs whose panels are Lazy islands inside elements with a reactive
// hidden attribute. A Lazy island under a hidden element waits for its first
// show (the observer reports no intersection for an element without a box),
// loads once, and stays mounted when hidden again. Real time, because
// IntersectionObserver reports only where frames are rendered.
func TestLazyShardBehindHiddenInRealTime(t *testing.T) {
	gen.RegisterScript(lazyHiddenKey, lazyHiddenExpressions)
	mux := shardsServer()
	mux.HandleFunc("/e2e/lazyHidden.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(lazyHiddenDriver))
	})
	mux.Handle("GET /lazyHidden", ui.Page(func(r *http.Request) templ.Component { return lazyHiddenPage() }))
	seen := realTimeResult(t, mux, "/lazyHidden?real")
	want := map[string]any{
		"ready":         true,
		"atLoad":        []any{"e2eLazyHidden.docs"},
		"filesWaits":    true,
		"afterSwitch":   []any{"e2eLazyHidden.docs", "e2eLazyHidden.files"},
		"switched":      true,
		"afterBack":     []any{"e2eLazyHidden.docs", "e2eLazyHidden.files"},
		"contentsStay":  true,
		"noNavigation":  true,
		"consoleErrors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}
