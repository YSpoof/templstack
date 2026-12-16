//go:build e2e

package e2e_test

import (
	"html"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// regionStreamKey is the script key of the layout's expressions.
const regionStreamKey = "e2e7e9a1"

const regionStreamExpressions = `[` +
	`[(value, s) => async () => { (await s.each((v) => { value.set(v); })); }, ["st", "p"]],` + // 0: on.Mount reads the stream
	`[(value) => value.get(), ["st"]]` + // 1: the value as text
	`]`

// regionStreamStarts counts the starts of the layout's stream.
var regionStreamStarts atomic.Int64

var _ = ui.NewStream0("e2eRegionStream.ticks", func(cx *ui.Cx, send func(string) error) error {
	regionStreamStarts.Add(1)
	for n := 0; ; n++ {
		if err := send(strconv.Itoa(n)); err != nil {
			return nil
		}
		select {
		case <-cx.Done():
			return nil
		case <-time.After(50 * time.Millisecond):
		}
	}
}, ui.StreamLimits{Duration: ui.NoLimit, Values: ui.NoLimit}, ui.Restart)

const regionStreamEntry = `["e2eRegionStream.ticks","latest","restart"]`

// regionStreamPage writes page name, rendered with token: a layout whose
// paragraph reads a restarting stream from its mount, which rides the live
// connection, around a page region with a link to the other page and no
// live names of its own. Both pages announce one frame.
func regionStreamPage(name, token, next string) string {
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><link rel="icon" href="data:,">` +
		`<script>` + recorder + `</script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + token + `" data-templstack-build="rst1" data-templstack-head="rsthead" data-templstack-frame="rstframe"></script>` +
		`<!--ts^ ` + token + `--><title>` + name + `</title><!--/ts^ ` + token + `--></head><body>` +
		`<p id="feed" data-ts-` + regionStreamKey + `.0="` + token + ` t mount ` + html.EscapeString(`[[0,"t",""],`+regionStreamEntry+`]`) + `">` +
		`<span id="value"><!--ts$ ` + token + ` ` + regionStreamKey + `.1 [[0,"t",""]]--><!--/ts$ ` + token + `--></span></p>` +
		`<!--ts& ` + token + ` page--><main><h1>` + name + `</h1><a id="next" href="/` + next + `">` + next + `</a></main><!--/ts& ` + token + `-->` +
		`</body></html>`
}

// TestLayoutStreamAcrossPageSwap: the layout's restarting stream keeps its
// connection and its run across a navigation between two pages of one frame
// without live names of their own: the page region alone is replaced, the
// value goes on rising, and the server sees no new start of the stream, no
// new live connection and no new attach.
func TestLayoutStreamAcrossPageSwap(t *testing.T) {
	gen.RegisterScript(regionStreamKey, regionStreamExpressions)
	regionStreamStarts.Store(0)
	var connections, attaches atomic.Int64
	assets := anyBuild(ui.Assets())
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath+"pages.js", jsScript(`export default ["/one","/two"];`))
	mux.Handle(ui.AssetsPath, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == ui.AssetsPath+"live":
			connections.Add(1)
		case r.Header.Get("X-Templstack-Attach") != "":
			attaches.Add(1)
		}
		assets.ServeHTTP(w, r)
	}))
	mux.HandleFunc("/e2e/counts", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strconv.FormatInt(regionStreamStarts.Load(), 10) + " " + strconv.FormatInt(connections.Load(), 10) + " " + strconv.FormatInt(attaches.Load(), 10)))
	})
	pages := map[string][2]string{"one": {"REGIONSTREAMTOKENONEONEON2", "two"}, "two": {"REGIONSTREAMTOKENTWOTWOTW2", "one"}}
	mux.HandleFunc("/{page}", func(w http.ResponseWriter, r *http.Request) {
		p, ok := pages[r.PathValue("page")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "rst1")
		w.Write([]byte(regionStreamPage(r.PathValue("page"), p[0], p[1])))
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	defer server.CloseClientConnections()
	c, stop := openPageFor(t, server.URL+"/one", time.Minute)
	defer stop()
	perfOpen(t, c, server.URL+"/one")
	// The counts when the page shows its values, and after the navigation.
	got := c.evaluate(`(async () => {
  const until = async (done) => { for (let i = 0; i < 500 && !done(); i++) await new Promise((r) => setTimeout(r, 10)); };
  const value = () => Number(document.getElementById("value").textContent || "-1");
  const counts = async () => (await fetch("/e2e/counts")).text();
  await until(() => value() >= 3);
  const before = value();
  const counted = await counts();
  const feed = document.getElementById("feed");
  let lowest = Infinity;
  const watch = setInterval(() => (lowest = Math.min(lowest, value())), 5);
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", (event) => resolve(event.detail.swap), { once: true });
  document.getElementById("next").click();
  const swap = await promise;
  await until(() => value() >= before + 10);
  clearInterval(watch);
  const after = await counts();
  return [swap, location.pathname, document.querySelector("h1").textContent, document.getElementById("feed") === feed, lowest >= before, value() >= before + 10, after === counted, globalThis.e2eErrors.join(" ")].join(" | ");
})()`)
	if want := `"page | /two | two | true | true | true | true | "`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
