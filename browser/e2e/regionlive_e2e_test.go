//go:build e2e

package e2e_test

import (
	"context"
	"html"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// regionLiveVersion is what the layout's live shard shows: one more after
// each invalidation.
var regionLiveVersion atomic.Int64

var regionLiveNow = ui.NewShard0("e2eRegionLive.now", func() templ.Component {
	return rawHTML(func(context.Context) string {
		return `<span id="now">` + strconv.FormatInt(regionLiveVersion.Load(), 10) + `</span>`
	})
}, ui.Live())

// regionLivePage is page name, rendered by ui.Page: a layout holding the
// live shard e2eRegionLive.now and a paragraph that reads the restarting
// stream of regionstream_e2e_test.go from its mount, around the page region
// with a link to next. The two pages' frames are equal while only the
// shard's generation and content change.
func regionLivePage(name, next string) templ.Component {
	return inOrder(
		rawHTML(func(context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><link rel="icon" href="data:,"><script>` + recorder + `</script>`
		}),
		ui.Scripts(),
		rawHTML(func(ctx context.Context) string {
			rc := render.From(ctx)
			return `<title>live</title></head><body>` +
				`<p id="feed" data-ts-` + regionStreamKey + `.0="` + html.EscapeString(rc.Marker(`t mount [[0,"t",""],`+regionStreamEntry+`]`)) + `">` +
				`<span id="value">` + render.CommentStart(ctx, "ts$", regionStreamKey+`.1 [[0,"t",""]]`) + render.CommentEnd(ctx, "ts$") + `</span></p>`
		}),
		regionLiveNow.Component(),
		ui.PageRegion(rawHTML(func(context.Context) string {
			return `<main><h1>` + name + `</h1><a id="next" href="/` + next + `">` + next + `</a></main>`
		})),
		rawHTML(func(context.Context) string { return `</body></html>` }),
	)
}

// TestLayoutLiveShardAcrossPageSwap: a layout's live shard does not make
// the frame differ. Invalidated while no navigation happens, the live
// connection's frame refreshes it; the next navigation shows the page
// region alone, asks nothing, and the layout's restarting stream keeps its
// run. Invalidated while its connection is closed (a missed frame), the
// next navigation still shows the region alone, and the shard asks once,
// in place, for the newest content.
func TestLayoutLiveShardAcrossPageSwap(t *testing.T) {
	gen.RegisterScript(regionStreamKey, regionStreamExpressions)
	regionStreamStarts.Store(0)
	regionLiveVersion.Store(1)
	var connections, attaches, requests atomic.Int64
	assets := ui.Assets()
	mux := http.NewServeMux()
	pages := jsScript(`export default ["/one","/two"];`)
	mux.Handle(ui.AssetsPath, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/pages.js") || pagesName.MatchString(r.URL.Path): // in the runtime's own directory, under its plain or its content name
			pages(w, r)
			return
		case r.Method == http.MethodPost && r.URL.Path == ui.AssetsPath+"live":
			connections.Add(1)
		case r.Method == http.MethodPost && r.URL.Path == ui.AssetsPath+"shard/e2eRegionLive.now":
			requests.Add(1)
		case r.Header.Get("X-Templstack-Attach") != "":
			attaches.Add(1)
		}
		assets.ServeHTTP(w, r)
	}))
	mux.HandleFunc("/e2e/counts", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strconv.FormatInt(regionStreamStarts.Load(), 10) + " " + strconv.FormatInt(connections.Load(), 10) + " " + strconv.FormatInt(attaches.Load(), 10)))
	})
	mux.HandleFunc("/e2e/requests", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strconv.FormatInt(requests.Load(), 10)))
	})
	mux.HandleFunc("/e2e/invalidate", func(w http.ResponseWriter, r *http.Request) {
		regionLiveVersion.Add(1)
		ui.Invalidate(regionLiveNow)
	})
	// An application without accounts names one visitor for everyone: the
	// frame then leaves the live shard's generation and content out.
	page := func(name, next string) http.Handler {
		return ui.Page(func(r *http.Request) templ.Component {
			ui.SnapshotVisitor(r.Context(), "everyone")
			return regionLivePage(name, next)
		})
	}
	mux.Handle("/one", page("one", "two"))
	mux.Handle("/two", page("two", "one"))
	server := loggedServer(t, mux)
	defer server.Close()
	defer server.CloseClientConnections()
	c, stop := openPageFor(t, server.URL+"/one", time.Minute)
	defer stop()
	perfOpen(t, c, server.URL+"/one")
	got := c.evaluate(`(async () => {
  const until = async (done) => { for (let i = 0; i < 500 && !done(); i++) await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 10); return promise; })(); return done(); };
  const pause = (ms) => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ms); return promise; };
  const $ = (id) => document.getElementById(id);
  const value = () => Number($("value").textContent || "-1");
  const text = async (path) => (await fetch(path)).text();
  const go = () => {
    const { promise, resolve } = Promise.withResolvers();
    document.addEventListener("templstack:navigate", (event) => resolve(event.detail.swap), { once: true });
    $("next").click();
    return promise;
  };
  await until(() => document.documentElement.getAttribute("data-templstack-live") === "open" && value() >= 3);
  const frame = document.querySelector("script[data-templstack-frame]").getAttribute("data-templstack-frame");
  // A frame while no navigation happens: the instance asks once.
  await text("/e2e/invalidate");
  const pushed = await until(() => $("now").textContent === "2");
  const asked = await text("/e2e/requests");
  const counted = await text("/e2e/counts");
  const before = value();
  const start = $("now").previousSibling;
  const first = await go();
  await pause(300);
  await until(() => value() >= before + 5);
  const firstSeen = [first, location.pathname, $("now").textContent, $("now").previousSibling === start, await text("/e2e/requests"), (await text("/e2e/counts")) === counted, value() >= before + 5];
  // A frame the closed connection missed: the swap asks once.
  window.dispatchEvent(new PageTransitionEvent("pagehide", { persisted: true }));
  await until(() => document.documentElement.getAttribute("data-templstack-live") !== "open");
  await text("/e2e/invalidate");
  await pause(200);
  const stale = $("now").textContent;
  const second = await go();
  const caught = await until(() => $("now").textContent === "3");
  await pause(300);
  const secondSeen = [second, location.pathname, stale, caught, $("now").previousSibling === start, await text("/e2e/requests")];
  return [frame.length, pushed, asked, firstSeen.join(","), secondSeen.join(","), globalThis.e2eErrors.join(" ")].join(" | ");
})()`)
	if want := `"32 | true | 1 | page,/two,2,true,1,true,true | page,/one,2,true,true,2 | "`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
