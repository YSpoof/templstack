//go:build e2e

package e2e_test

// TestPerfRegionInTheBrowser measures a navigation in place between two
// light pages inside a heavy layout (2000 bound elements): from the click to
// templstack:navigate, when the destination announces the frame on screen
// (the page region alone is replaced and bound) and when it announces
// another (the body is replaced and the whole layout bound again, as every
// navigation did before page regions). Both answers are the same bytes but
// the digest. It runs only when asked:
//
//	TEMPLSTACK_PERF=1 scripts/e2e.sh -run TestPerfRegionInTheBrowser -v
//
// PERF_ROUNDS is the timed navigations of a case (default 15).

import (
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

const perfRegionToken = "PERFREGIONTOKENPERFREGION2"

// perfRegionLayout is the heavy layout: n rows, each with a reactive class
// and a click handler on the layout's selection, signal 0.
func perfRegionLayout(n int) string {
	var b strings.Builder
	b.WriteString(`<aside><ul>`)
	for i := range n {
		id := strconv.Itoa(i)
		marker := func(index, kind string) string {
			return ` data-ts-` + perfKey + `.` + index + `="` + html.EscapeString(perfRegionToken+" "+kind+` [[0],"`+id+`"]`) + `"`
		}
		fmt.Fprintf(&b, `<li%s><button type="button"%s>item %s</button></li>`, marker("0", "c sel"), marker("1", "e click"), id)
	}
	b.WriteString(`</ul></aside>`)
	return b.String()
}

// perfRegionPage writes page name in the heavy layout, announcing frame.
func perfRegionPage(layout, frame, name string) string {
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><link rel="icon" href="data:,">` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + perfRegionToken + `" data-templstack-build="perf1" data-templstack-head="perfhead1" data-templstack-frame="` + frame + `"></script>` +
		`<!--ts^ ` + perfRegionToken + `--><title>` + name + `</title><!--/ts^ ` + perfRegionToken + `--></head>` +
		`<body><nav><a id="one" href="/same/one">one</a> <a id="two" href="/same/two">two</a> <a id="otherOne" href="/other/one">one</a> <a id="otherTwo" href="/other/two">two</a></nav>` + layout +
		`<!--ts& ` + perfRegionToken + ` page--><main><h1>` + name + `</h1><p>A light page.</p></main><!--/ts& ` + perfRegionToken + `-->` +
		`<!--ts= ` + perfRegionToken + ` {"s":[[0,"i","0"]]}--></body></html>`
}

func TestPerfRegionInTheBrowser(t *testing.T) {
	if os.Getenv("TEMPLSTACK_PERF") == "" {
		t.Skip("set TEMPLSTACK_PERF=1 to measure")
	}
	gen.RegisterScript(perfKey, perfExpressions)
	rounds := perfEnv("PERF_ROUNDS", 15)
	layout := perfRegionLayout(2000)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath+"pages.js", jsScript(`export default ["/same/{}","/other/{}"];`))
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		frame := "frame1" // /same: one frame for every page
		if parts[0] == "other" {
			frame = "frame-" + parts[len(parts)-1] // /other: a frame per page
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "perf1")
		w.Write([]byte(perfRegionPage(layout, frame, parts[len(parts)-1])))
	})
	server := loggedServer(t, mux)
	defer server.Close()
	c, stop := openPageFor(t, server.URL+"/same/one", time.Hour)
	defer stop()
	// navigate follows the link to, the other page of the pair each time,
	// and returns the milliseconds to templstack:navigate and its swap.
	const navigate = `(async (ids, rounds) => {
  const samples = [];
  let swap = "";
  for (let i = 0; i < rounds; i++) {
    const { promise, resolve } = Promise.withResolvers();
    document.addEventListener("templstack:navigate", (event) => resolve(event.detail.swap), { once: true });
    const t0 = performance.now();
    document.getElementById(ids[i % 2]).click();
    swap = await promise;
    samples.push(performance.now() - t0);
    await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 30); return promise; })();
  }
  return { samples, swap };
})`
	var report strings.Builder
	report.WriteString("click -> templstack:navigate, ms: median [min-max]; layout of 2000 bound rows\n")
	for _, rate := range []int{1, 4} {
		c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": rate})
		for _, pair := range []struct{ name, start, ids string }{
			{"body swap (before)", "/other/one", `["otherTwo","otherOne"]`},
			{"page swap (after)", "/same/one", `["two","one"]`},
		} {
			perfOpen(t, c, server.URL+pair.start)
			var seen struct {
				Samples []float64 `json:"samples"`
				Swap    string    `json:"swap"`
			}
			if err := json.Unmarshal([]byte(c.evaluate(fmt.Sprintf(`%s(%s, %d)`, navigate, pair.ids, rounds+1))), &seen); err != nil {
				t.Fatal(err)
			}
			s := slices.Sorted(slices.Values(seen.Samples[1:])) // the first warms up
			fmt.Fprintf(&report, "%dx %-20s %-4s %.1f [%.1f-%.1f]\n", rate, pair.name, seen.Swap, s[len(s)/2], s[0], s[len(s)-1])
		}
	}
	c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": 1})
	t.Log("\n" + report.String())
}
