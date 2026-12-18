//go:build e2e

package e2e_test

import (
	"fmt"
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
	`[(value) => value.get(), ["st"]],` + // 1: the value as text
	`[() => (e) => { globalThis.e2eHeard.push(e.detail()); }, []]` + // 2: a region's server event handler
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
// connection, around a page region with a link to the other page and, when
// event is not "", a window handler of that server event, its only live
// name. Both pages announce one frame.
func regionStreamPage(name, token, next, event string) string {
	handler := ""
	if event != "" {
		handler = `<div data-ts-` + regionStreamKey + `.2="` + token + ` w ` + event + `/server []"></div>`
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><link rel="icon" href="data:,">` +
		`<script>` + recorder + `globalThis.e2eHeard = [];</script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + token + `" data-templstack-build="rst1" data-templstack-head="rsthead" data-templstack-frame="rstframe"></script>` +
		`<!--ts^ ` + token + `--><title>` + name + `</title><!--/ts^ ` + token + `--></head><body>` +
		`<p id="feed" data-ts-` + regionStreamKey + `.0="` + token + ` t mount ` + html.EscapeString(`[[0,"t",""],`+regionStreamEntry+`]`) + `">` +
		`<span id="value"><!--ts$ ` + token + ` ` + regionStreamKey + `.1 [[0,"t",""]]--><!--/ts$ ` + token + `--></span></p>` +
		`<!--ts& ` + token + ` page--><main><h1>` + name + `</h1><a id="next" href="/` + next + `">` + next + `</a>` + handler + `</main><!--/ts& ` + token + `-->` +
		`</body></html>`
}

// regionStreamServer serves the pages one and two, page one's region
// listening to the server event events[0] and two's to events[1] ("" for
// none), and /e2e/counts: the stream's starts, the live connections, the
// attaches and the updates of a connection's names; it returns the server
// and its mux, where a test adds routes of its own.
func regionStreamServer(t *testing.T, events [2]string) (*httptest.Server, *http.ServeMux) {
	gen.RegisterScript(regionStreamKey, regionStreamExpressions)
	regionStreamStarts.Store(0)
	var connections, attaches, updates atomic.Int64
	assets := anyBuild(ui.Assets())
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath+"pages.js", jsScript(`export default ["/one","/two"];`))
	mux.Handle(ui.AssetsPath, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == ui.AssetsPath+"live":
			connections.Add(1)
		case r.Method == http.MethodPost && r.URL.Path == ui.AssetsPath+"live/names":
			updates.Add(1)
		case r.Header.Get("X-Templstack-Attach") != "":
			attaches.Add(1)
		}
		assets.ServeHTTP(w, r)
	}))
	mux.HandleFunc("/e2e/counts", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%d %d %d %d", regionStreamStarts.Load(), connections.Load(), attaches.Load(), updates.Load())
	})
	pages := map[string][3]string{"one": {"REGIONSTREAMTOKENONEONEON2", "two", events[0]}, "two": {"REGIONSTREAMTOKENTWOTWOTW2", "one", events[1]}}
	mux.HandleFunc("/{page}", func(w http.ResponseWriter, r *http.Request) {
		p, ok := pages[r.PathValue("page")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "rst1")
		w.Write([]byte(regionStreamPage(r.PathValue("page"), p[0], p[1], p[2])))
	})
	server := loggedServer(t, mux)
	t.Cleanup(server.Close)
	t.Cleanup(server.CloseClientConnections)
	return server, mux
}

// TestLayoutStreamAcrossPageSwap: the layout's restarting stream keeps its
// connection and its run across a navigation between two pages of one frame
// without live names of their own: the page region alone is replaced, the
// value goes on rising, and the server sees no new start of the stream, no
// new live connection, no new attach and no update of the names.
func TestLayoutStreamAcrossPageSwap(t *testing.T) {
	server, _ := regionStreamServer(t, [2]string{})
	c, stop := openPageFor(t, server.URL+"/one", time.Minute)
	defer stop()
	perfOpen(t, c, server.URL+"/one")
	// The counts when the page shows its values, and after the navigation.
	got := c.evaluate(`(async () => {
  const until = async (done) => { for (let i = 0; i < 500 && !done(); i++) await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 10); return promise; })(); };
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

// The server events of the regions of TestLayoutStreamAcrossNamesSwap.
var (
	regionEventOne = ui.NewEvent("e2eRegion:one")
	regionEventTwo = ui.NewEvent("e2eRegion:two")
)

// TestLayoutStreamAcrossNamesSwap: pages whose regions listen to server
// events of their own; the navigation changes the connection's names in
// place: one update, no new connection, no new attach, no new start of the
// layout's stream, whose value goes on rising; the connection's state stays
// open throughout; afterwards the new region hears its event, each once,
// and the old region's event reaches no one.
func TestLayoutStreamAcrossNamesSwap(t *testing.T) {
	server, mux := regionStreamServer(t, [2]string{"e2eRegion:one", "e2eRegion:two"})
	var emitted atomic.Int64
	mux.HandleFunc("/e2e/emit", func(w http.ResponseWriter, r *http.Request) {
		n := strconv.FormatInt(emitted.Add(1), 10)
		ui.Emit(regionEventOne, "one "+n)
		ui.Emit(regionEventTwo, "two "+n)
	})
	c, stop := openPageFor(t, server.URL+"/one", time.Minute)
	defer stop()
	perfOpen(t, c, server.URL+"/one")
	got := c.evaluate(`(async () => {
  const wait = (ms) => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ms); return promise; };
  const until = async (done) => { for (let i = 0; i < 500 && !(await done()); i++) await wait(10); };
  const value = () => Number(document.getElementById("value").textContent || "-1");
  const counts = async () => (await fetch("/e2e/counts")).text().then((text) => text.split(" ").map(Number));
  const emitUntil = (word) => until(async () => { await fetch("/e2e/emit"); await wait(20); return globalThis.e2eHeard.some((d) => d.startsWith(word)); });
  await until(() => value() >= 3);
  await emitUntil("one");
  const heardBefore = globalThis.e2eHeard.length;
  const states = [];
  new MutationObserver(() => states.push(document.documentElement.getAttribute("data-templstack-live"))).observe(document.documentElement, { attributes: true, attributeFilter: ["data-templstack-live"] });
  const before = value();
  const counted = await counts();
  let lowest = Infinity;
  const watch = setInterval(() => (lowest = Math.min(lowest, value())), 5);
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", (event) => resolve(event.detail.swap), { once: true });
  document.getElementById("next").click();
  const swap = await promise;
  await emitUntil("two");
  await until(() => value() >= before + 10);
  clearInterval(watch);
  const after = await counts();
  const heard = globalThis.e2eHeard.slice(heardBefore);
  const twice = heard.filter((d, i) => heard.indexOf(d) !== i);
  return [swap, location.pathname, lowest >= before, value() >= before + 10,
    "starts " + (after[0] - counted[0]), "connections " + (after[1] - counted[1]), "attaches " + (after[2] - counted[2]), "updates " + (after[3] - counted[3]),
    "one " + heard.some((d) => d.startsWith("one")), "two " + heard.some((d) => d.startsWith("two")), "twice " + twice.length,
    "states " + states.filter((s) => s !== "open").join(","), document.documentElement.getAttribute("data-templstack-live"), globalThis.e2eErrors.join(" ")].join(" | ");
})()`)
	if want := `"page | /two | true | true | starts 0 | connections 0 | attaches 0 | updates 1 | one false | two true | twice 0 | states  | open | "`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
