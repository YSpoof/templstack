//go:build e2e

package e2e_test

// TestPerfBindInTheBrowser measures the runtime's work on pages of many
// rows: from an answer received to the page shown, for a navigation in place
// and for a shard rendered again, each with rows that carry no marker
// (plain) and with two markers a row (rows). It serves the runtime of
// several git revisions side by side, each on a server of its own, and
// measures them in turn for every case, so a comparison shares the
// machine's load. It takes minutes, so it runs only when asked:
//
//	TEMPLSTACK_PERF=1 PERF_REFS=e5c69550,work CAP_TIMEOUT=2400 \
//	  scripts/e2e.sh -run TestPerfBindInTheBrowser -v
//
// PERF_REFS names the revisions ("work" is the working tree; default
// "work"); PERF_ROUNDS the timed rounds of a case at 500 rows (default 7,
// half at 5000); PERF_SWEEPS how often each revision runs a case, in the
// order A B B A ... (default 2). A row's handler must work afterwards on
// every revision.

import (
	"cmp"
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed perfBindE2e.js
var perfBench string

// perfKey is the script key of the rows' expressions: 0 a row's class sel,
// 1 a row's click handler that selects it, 2 a button that sets the shard's
// argument.
const perfKey = "e2ef0a11"

const perfExpressions = `[` +
	`[(sel, id) => sel.get() === id, "si"],` +
	`[(sel, id) => () => { sel.set(id); }, "si"],` +
	`[(n, to) => () => { n.set(to); }, "si"]` +
	`]`

const perfToken = "PERFTOKENPERFTOKENPERFTOK1"

// perfPage writes a document of the one layout every page shares, so
// navigation between them happens in place; table is the signal table
// before the body's end, "" for none.
func perfPage(body, table string) string {
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><link rel="icon" href="data:,">` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + perfToken + `" data-templstack-build="perf1" data-templstack-head="perfhead1"></script>` +
		`<!--ts^ ` + perfToken + `--><title>Rows</title><!--/ts^ ` + perfToken + `--></head>` +
		`<body><nav><a href="/">Home</a></nav><main>` + body + `</main>` + table + `</body></html>`
}

// perfRows writes a table of n rows, each with a link to its item. With sel,
// the reference to the selection signal, a row carries a reactive class and
// its button a click handler, as a generated page's would.
func perfRows(n int, token, sel string) string {
	var b strings.Builder
	b.WriteString(`<table class="rows"><thead><tr><th>ID</th><th>Name</th><th>Owner</th><th>Amount</th><th>Due</th><th>Status</th><th>Link</th><th>Active</th><th>Action</th></tr></thead><tbody>`)
	owners := []string{"Ana Souza", "Bruno Lima", "Carla Dias", "Davi Rocha", "Elisa Prado"}
	statuses := []string{"open", "late", "done", "review"}
	for i := range n {
		id := strconv.Itoa(1000 + i)
		row, button := "", ""
		if sel != "" {
			marker := func(index, kind string) string {
				return ` data-ts-` + perfKey + `.` + index + `="` + html.EscapeString(token+" "+kind+" ["+sel+`,"`+id+`"]`) + `"`
			}
			row = ` class="row"` + marker("0", "c sel")
			button = marker("1", "e click")
		}
		checked := ""
		if i%3 == 0 {
			checked = " checked"
		}
		fmt.Fprintf(&b, `<tr id="row-%s"%s><td class="id">%s</td><td class="name">Item &amp; report %d</td><td class="owner">%s</td>`+
			`<td class="num">%d.%02d</td><td class="date">2026-%02d-%02d</td><td><span class="badge">%s</span></td>`+
			`<td><a href="/items/%s">open</a></td><td><input type="checkbox"%s></td><td><button type="button" data-id="%s"%s>Edit</button></td></tr>`,
			id, row, id, i, owners[i%len(owners)], i*7919%100000, i%100, 1+i%12, 1+i%28, statuses[i%len(statuses)], id, checked, id, button)
	}
	b.WriteString(`</tbody></table>`)
	return b.String()
}

// perfShardPage writes a page with the shard perf.rows, empty at first, and
// the buttons that render it again with n rows of kind (load) and empty
// (clear). The page has no signal table: its few markers declare inline.
func perfShardPage(kind string, n int) string {
	button := func(id string, to int) string {
		return `<button id="` + id + `" data-ts-` + perfKey + `.2="` + html.EscapeString(perfToken+` e click [[0,"i","0"],"`+strconv.Itoa(to)+`"]`) + `">` + id + `</button>`
	}
	return perfPage(button("load", n)+button("clear", 0)+
		`<div><!--ts# `+perfToken+` perf.rows 1 [[0,"i","0"],"`+kind+`"]--><p>empty</p><!--/ts# `+perfToken+`--></div>`, "")
}

// perfShard answers perf.rows with its rows, each answer with a token of its
// own; rows of kind "rows" refer to a signal of the instance, declared in
// the answer's table.
func perfShard() http.HandlerFunc {
	var mu sync.Mutex
	answers := 0
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Args []any `json:"args"`
		}
		if err := json.UnmarshalRead(r.Body, &body); err != nil || len(body.Args) != 2 {
			http.Error(w, fmt.Sprint(err), http.StatusBadRequest)
			return
		}
		n, _ := strconv.Atoi(fmt.Sprint(body.Args[0].([]any)[2]))
		mu.Lock()
		answers++
		token := fmt.Sprintf("PERFANSWER%016d", answers)
		mu.Unlock()
		content := `<p>empty</p>`
		switch {
		case n > 0 && body.Args[1] == "rows":
			content = perfRows(n, token, `["1:0"]`) + `<!--ts= ` + token + ` {"s":[["1:0","i","0"]]}-->`
		case n > 0:
			content = perfRows(n, token, "")
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Token", token)
		w.Write([]byte(content))
	}
}

// perfFiles holds the runtime files of the revision ref.
type perfFiles struct {
	ref   string
	mu    sync.Mutex
	files map[string][]byte
}

// get returns the runtime file name: from the working tree for "work", else
// from git; ok is false for a file the revision lacks (exprs.js, which
// ui.Assets generates).
func (f *perfFiles) get(name string) ([]byte, bool) {
	if strings.Contains(name, "/") || !strings.HasSuffix(name, ".js") {
		return nil, false
	}
	if f.ref == "work" {
		src, err := os.ReadFile("../" + name)
		return src, err == nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	src, seen := f.files[name]
	if !seen {
		src, _ = exec.Command("git", "-C", "..", "show", f.ref+":browser/"+name).Output()
		f.files[name] = src
	}
	return src, len(src) > 0
}

// perfServer serves the pages with the runtime of ref.
func perfServer(t *testing.T, ref string) *httptest.Server {
	files := &perfFiles{ref: ref, files: map[string][]byte{}}
	assets := ui.Assets()
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath+"pages.js", jsScript(`export default ["/","/plain/{}","/rows/{}","/shard/{}/{}","/items/{}"];`))
	mux.Handle("POST "+ui.AssetsPath+"shard/perf.rows", perfShard())
	mux.HandleFunc(ui.AssetsPath, func(w http.ResponseWriter, r *http.Request) {
		if src, ok := files.get(strings.TrimPrefix(r.URL.Path, ui.AssetsPath)); ok {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write(src)
			return
		}
		assets.ServeHTTP(w, r)
	})
	mux.Handle("/e2e/perfbench.js", jsScript(perfBench))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		n, _ := strconv.Atoi(parts[len(parts)-1])
		page := perfPage(`<h1>Home</h1>`, "")
		switch {
		case parts[0] == "plain" && len(parts) == 2:
			page = perfPage(perfRows(n, perfToken, ""), "")
		case parts[0] == "rows" && len(parts) == 2:
			page = perfPage(perfRows(n, perfToken, "[0]"), `<!--ts= `+perfToken+` {"s":[[0,"i","0"]]}-->`)
		case parts[0] == "shard" && len(parts) == 3:
			page = perfShardPage(parts[1], n)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "perf1")
		w.Write([]byte(page))
	})
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

// perfOpen loads url in c's page and waits for the runtime.
func perfOpen(t *testing.T, c *cdp, url string) {
	t.Helper()
	c.call("Page.navigate", map[string]any{"url": url})
	time.Sleep(50 * time.Millisecond) // the old page may still say ready
	for start := time.Now(); c.evaluate(`document.documentElement?.dataset.templstack === "ready" && location.href === `+strconv.Quote(url)) != "true"; {
		if time.Since(start) > 20*time.Second {
			t.Fatalf("%s: the runtime was not ready after 20 seconds: %s", url, c.evaluate(`[location.href, document.readyState, document.documentElement?.dataset.templstack, document.title]`))
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func perfEnv(name string, fallback int) int {
	if n, err := strconv.Atoi(os.Getenv(name)); err == nil && n > 0 {
		return n
	}
	return fallback
}

func TestPerfBindInTheBrowser(t *testing.T) {
	if os.Getenv("TEMPLSTACK_PERF") == "" {
		t.Skip("set TEMPLSTACK_PERF=1 to measure")
	}
	gen.RegisterScript(perfKey, perfExpressions)
	refs := strings.Split(cmp.Or(os.Getenv("PERF_REFS"), "work"), ",")
	rounds, sweeps := perfEnv("PERF_ROUNDS", 7), perfEnv("PERF_SWEEPS", 2)
	servers := make([]*httptest.Server, len(refs))
	for i, ref := range refs {
		servers[i] = perfServer(t, ref)
	}
	c, stop := openPageFor(t, servers[0].URL+"/", time.Hour)
	defer stop()
	t.Logf("where the members live: %s", c.evaluate(`(async () => (await import("/e2e/perfbench.js")).where(`+
		`["firstChild","nextSibling","parentNode","nodeType","ownerDocument","localName","namespaceURI","attributes","getAttributeNames","getAttribute","hasAttribute","closest","createTreeWalker"]))()`))
	var report strings.Builder
	fmt.Fprintf(&report, "answer received -> shown, ms: median [min-max] of samples; refs %v\n", refs)
	for _, rate := range []int{1, 4} {
		c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": rate})
		for _, n := range []int{500, 5000} {
			if rate > 1 && n > 500 {
				continue
			}
			r := rounds
			if n > 500 {
				r = max(2, rounds/2)
			}
			for _, mode := range []string{"navigate", "shard"} {
				for _, kind := range []string{"plain", "rows"} {
					samples := make([][]float64, len(refs))
					works := make([]bool, len(refs))
					for i := range works {
						works[i] = true
					}
					for sweep := range sweeps {
						for j := range refs {
							i := j
							if sweep%2 == 1 {
								i = len(refs) - 1 - j
							}
							var expression string
							if mode == "navigate" {
								perfOpen(t, c, servers[i].URL+"/")
								expression = fmt.Sprintf(`(async () => (await import("/e2e/perfbench.js")).navigate("/%s/%d", %d))()`, kind, n, r)
							} else {
								perfOpen(t, c, fmt.Sprintf("%s/shard/%s/%d", servers[i].URL, kind, n))
								expression = fmt.Sprintf(`(async () => (await import("/e2e/perfbench.js")).shard(%d))()`, r)
							}
							var seen struct {
								Samples []float64 `json:"samples"`
								Works   *bool     `json:"works"`
							}
							if err := json.Unmarshal([]byte(c.evaluate(expression)), &seen); err != nil {
								t.Fatal(err)
							}
							samples[i] = append(samples[i], seen.Samples...)
							if kind == "rows" && (seen.Works == nil || !*seen.Works) {
								works[i] = false
							}
						}
					}
					fmt.Fprintf(&report, "%dx %4d %-8s %-5s", rate, n, mode, kind)
					for i, ref := range refs {
						s := slices.Sorted(slices.Values(samples[i]))
						fmt.Fprintf(&report, " | %s %.1f [%.1f-%.1f]", ref, s[len(s)/2], s[0], s[len(s)-1])
						if !works[i] {
							fmt.Fprintf(&report, " HANDLER FAILED")
							t.Errorf("%s: %s %s %d: a row's handler does not work", ref, mode, kind, n)
						}
					}
					report.WriteString("\n")
				}
			}
		}
	}
	// The value decoder alone, on the page of each revision.
	for _, rate := range []int{1, 4} {
		c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": rate})
		for _, n := range []int{500, 5000} {
			fmt.Fprintf(&report, "%dx %4d decode   slice", rate, n)
			digests := map[string]bool{}
			for i, ref := range refs {
				perfOpen(t, c, servers[i].URL+"/")
				var seen struct {
					Samples []float64 `json:"samples"`
					Digest  string    `json:"digest"`
				}
				if err := json.Unmarshal([]byte(c.evaluate(fmt.Sprintf(`(async () => (await import("/e2e/perfbench.js")).decode(%d, %d))()`, n, 2*rounds+1))), &seen); err != nil {
					t.Fatal(err)
				}
				s := slices.Sorted(slices.Values(seen.Samples))
				fmt.Fprintf(&report, " | %s %.2f [%.2f-%.2f]", ref, s[len(s)/2], s[0], s[len(s)-1])
				digests[seen.Digest] = true
			}
			if len(digests) != 1 {
				t.Errorf("the revisions decode differently: %v", digests)
			}
			report.WriteString("\n")
		}
	}
	c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": 1})
	t.Log("\n" + report.String())
}
