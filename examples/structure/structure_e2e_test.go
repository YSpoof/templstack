//go:build e2e

package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// newServer starts the example and counts the requests after the page's
// load that are not a page or a module: shard requests and calls.
func newServer(t *testing.T) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			calls.Add(1)
		}
		Handler().ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

// Scenario "A filtered list": typing filters the rows with no request; the
// field keeps its focus and caret, a kept row keeps its typed note, and a
// row's button picks its own word.
func TestFilterInTheBrowser(t *testing.T) {
	srv, calls := newServer(t)
	c := openPage(t, srv.URL+"/")
	c.typeInto(`[data-templstack-key="2"] .note`, "dried")
	c.typeInto(`#query`, "ap")
	c.waitFor(`document.querySelectorAll("#words li").length === 3`)
	if got := c.evaluate(`[...document.querySelectorAll("#words li")].map((li) => li.firstChild.textContent.trim()).join(",")`); got != `"apple,apricot,grape"` {
		t.Errorf("rows for ap: %s", got)
	}
	if got := c.evaluate(`[document.activeElement.id, document.activeElement.selectionStart, document.querySelector('[data-templstack-key="2"] .note').value].join("|")`); got != `"query|2|dried"` {
		t.Errorf("focus, caret and the kept row's note: %s", got)
	}
	c.click(`[data-templstack-key="6"] button`)
	c.waitFor(`document.querySelector("#picked").textContent === "Picked: grape"`)
	c.typeInto(`#query`, "zz")
	c.waitFor(`document.querySelector(".none") !== null && document.querySelectorAll("#words li").length === 0`)
	c.evaluate(`(() => { const el = document.querySelector("#query"); el.value = ""; el.dispatchEvent(new Event("input", { bubbles: true })); })()`)
	c.waitFor(`document.querySelectorAll("#words li").length === 6 && document.querySelector(".none") === null`)
	if calls.Load() != 0 {
		t.Errorf("%d requests while filtering", calls.Load())
	}
	c.noErrors()
}

// Scenario "A panel" and requirement "Disposal of a body": the panel's
// content is made in the browser and its handlers work. Once it closed, the
// ui.After timer a handler started still fires, as in a shard (the run
// belongs to the page), and writes saved, declared outside the panel; the
// timer an Effect inside the panel started does not.
func TestPanelInTheBrowser(t *testing.T) {
	srv, calls := newServer(t)
	c := openPage(t, srv.URL+"/")
	if got := c.evaluate(`document.querySelector("#details") === null && !document.documentElement.outerHTML.includes("Made in the browser")`); got != "true" {
		t.Fatal("the server wrote the closed panel's content")
	}
	c.click(`#toggle`)
	c.waitFor(`document.querySelector("#details") !== null && document.querySelector("#toggle").textContent === "Close"`)
	c.click(`#save`)
	c.click(`#note`)
	c.click(`#toggle`)
	c.waitFor(`document.querySelector("#details") === null`)
	c.waitFor(`document.querySelector("#saved").textContent === "Saved 1 times"`, 5*time.Second)
	c.sleep(500 * time.Millisecond)
	if got := c.evaluate(`document.querySelector("#noted").textContent`); got != `"Noted 0 times"` {
		t.Errorf("a closed panel's Effect timer fired: %s", got)
	}
	c.click(`#toggle`)
	c.waitFor(`document.querySelector("#save") !== null`)
	c.click(`#save`)
	c.waitFor(`document.querySelector("#saved").textContent === "Saved 2 times"`, 5*time.Second)
	c.click(`#note`)
	c.waitFor(`document.querySelector("#noted").textContent === "Noted 2 times"`, 5*time.Second)
	if calls.Load() != 0 {
		t.Errorf("%d requests for the panel", calls.Load())
	}
	c.noErrors()
}

// A list kept in localStorage shows at bind, before data-templstack-stored is
// set, with no request; after a reload too.
func TestStoredListInTheBrowser(t *testing.T) {
	srv, calls := newServer(t)
	// Before every document: the list in storage, and what #favs held when
	// the runtime marked the page as having read storage.
	c := openPageWith(t, srv.URL+"/", `localStorage.setItem("structure:favs", '["cherry","apple"]');
		new MutationObserver((records, observer) => {
			if (!document.documentElement.hasAttribute("data-templstack-stored")) return;
			globalThis.e2eAtStored = [...document.querySelectorAll("#favs li")].map((li) => li.textContent).join(",");
			observer.disconnect();
		}).observe(document, { attributes: true, subtree: true, attributeFilter: ["data-templstack-stored"] });`)
	if got := c.evaluate(`[globalThis.e2eAtStored, [...document.querySelectorAll("#favs li")].map((li) => li.textContent).join(",")].join("|")`); got != `"cherry,apple|cherry,apple"` {
		t.Errorf("stored list at the mark and after: %s", got)
	}
	c.click(`.fav[data-id="banana"]`)
	c.waitFor(`document.querySelectorAll("#favs li").length === 3`)
	if got := c.evaluate(`localStorage.getItem("structure:favs")`); got != `"[\"cherry\",\"apple\",\"banana\"]"` {
		t.Errorf("storage after a click: %s", got)
	}
	if calls.Load() != 0 {
		t.Errorf("%d requests for the stored list", calls.Load())
	}
	c.noErrors()
}

// Requirement "Rows and state in a body": a row's state is its own, kept by
// key when the rows move, and fresh when the row comes back.
func TestRowStateInTheBrowser(t *testing.T) {
	srv, calls := newServer(t)
	c := openPage(t, srv.URL+"/")
	counts := `[...document.querySelectorAll("#counters li")].map((li) => li.id.slice(4) + "=" + li.querySelector(".n").textContent).join(",")`
	c.click(`#row-b button`)
	c.click(`#row-b button`)
	c.waitFor(counts + ` === "a=0,b=2,c=0"`)
	c.click(`#row-c button`)
	c.click(`#reverse`)
	c.waitFor(counts + ` === "c=1,b=2,a=0"`)
	c.click(`#row-a button`)
	c.waitFor(counts + ` === "c=1,b=2,a=1"`)
	c.click(`#drop`)
	c.waitFor(counts + ` === "c=1,a=1"`)
	c.click(`#drop`)
	c.waitFor(counts + ` === "c=1,a=1,b=0"`)
	c.click(`#row-b button`)
	c.waitFor(counts + ` === "c=1,a=1,b=1"`)
	// The same with the state in the component each row calls.
	counted := `[...document.querySelectorAll("#counted li")].map((li) => li.id.slice(8) + "=" + li.querySelector(".n").textContent).join(",")`
	c.click(`#counted-a button`)
	c.click(`#counted-a button`)
	c.click(`#counted-b button`)
	c.waitFor(counted + ` === "c=0,a=2,b=1"`)
	c.click(`#reverse`)
	c.waitFor(counted + ` === "b=1,a=2,c=0"`)
	if calls.Load() != 0 {
		t.Errorf("%d requests for the rows", calls.Load())
	}
	c.noErrors()
}

// A block inside a shard: it follows its state with no request; the shard's
// answer replaces the region, with the block open as the request sent it,
// and the block follows its state after the answer.
func TestBlockInShardInTheBrowser(t *testing.T) {
	srv, calls := newServer(t)
	c := openPage(t, srv.URL+"/")
	c.click(`#peek`)
	c.waitFor(`document.querySelector("#inside")?.textContent === "Inside a shelf of 1"`)
	if calls.Load() != 0 {
		t.Errorf("%d requests for the block", calls.Load())
	}
	// The block follows the new size in the browser before the answer comes:
	// the shard's event proves the request ended.
	c.evaluate(`(globalThis.e2eShards = 0, document.addEventListener("templstack:shard", () => globalThis.e2eShards++), 0)`)
	c.click(`#grow`)
	c.waitFor(`globalThis.e2eShards > 0 && document.querySelector("#size").textContent === "Size 2" && document.querySelector("#inside")?.textContent === "Inside a shelf of 2"`)
	if calls.Load() != 1 {
		t.Errorf("%d requests for the shard", calls.Load())
	}
	c.click(`#peek`)
	c.waitFor(`document.querySelector("#inside") === null`)
	if calls.Load() != 1 {
		t.Errorf("%d requests after the answer", calls.Load())
	}
	c.noErrors()
}

// Blocks in the page region (keep-layouts-on-navigation with
// add-reactive-structure): / and /many share the layout, so a link between
// them replaces the page region alone. The rows the visitor changed on / do
// not come back after /many and back: the page's blocks start again from the
// server's state, they follow their state as before, and nothing is
// reported. The layout's list of rows keeps its elements across the swaps,
// and a row added after them is the only one made (rows rendered alone).
func TestBlocksAcrossPageSwaps(t *testing.T) {
	srv, _ := newServer(t)
	c := openPage(t, srv.URL+"/")
	c.evaluate(`(globalThis.e2eSwaps = [], document.addEventListener("templstack:navigate", (event) => globalThis.e2eSwaps.push(event.detail.swap)), 0)`)
	counts := `[...document.querySelectorAll("#counters li")].map((li) => li.id.slice(4) + "=" + li.querySelector(".n").textContent).join(",")`
	c.click(`#row-b button`)
	c.click(`#row-b button`)
	c.click(`#reverse`)
	c.waitFor(counts + ` === "c=0,b=2,a=0"`)
	c.typeInto(`#query`, "ap")
	c.waitFor(`document.querySelectorAll("#words li").length === 3`)
	trail := `[...document.querySelectorAll("#trail li")]`
	c.click(`#mark`)
	c.waitFor(trail + `.length === 2`)
	c.evaluate(trail + `.forEach((li) => (li.e2eKept = li.textContent))`)
	c.click(`nav a[href="/many"]`)
	c.waitFor(`location.pathname === "/many" && document.querySelectorAll("#rows li").length === 1000 && document.querySelector("#counters") === null`)
	c.click(`#hundred`)
	c.waitFor(`document.querySelectorAll("#rows li").length === 100`)
	c.click(`nav a[href="/"]`)
	c.waitFor(`location.pathname === "/" && document.querySelector("#rows") === null && document.querySelector("#counters") !== null`)
	c.waitFor(counts + ` === "a=0,b=0,c=0"`)
	if got := c.evaluate(`[document.querySelectorAll("#words li").length, document.querySelector("#query").value, globalThis.e2eSwaps.join(",")].join("|")`); got != `"6||page,page"` {
		t.Errorf("rows, query and swaps after /many and back: %s", got)
	}
	c.click(`#row-a button`)
	c.click(`#reverse`)
	c.waitFor(counts + ` === "c=0,b=0,a=1"`)
	c.typeInto(`#query`, "ap")
	c.waitFor(`document.querySelectorAll("#words li").length === 3`)
	c.click(`#mark`)
	c.waitFor(trail + `.length === 3`)
	if got := c.evaluate(trail + `.map((li) => li.textContent + "=" + (li.e2eKept ?? "new")).join(",")`); got != `"m0=m0,m1=m1,m2=new"` {
		t.Errorf("the layout's rows after two page swaps and a row added: %s", got)
	}
	c.noErrors()
}

// Finding "rows parsed in the list's parent": circles added to or moved in
// an svg list, in a block that stands in HTML, are SVG elements that draw.
func TestShapesInTheBrowser(t *testing.T) {
	srv, _ := newServer(t)
	c := openPage(t, srv.URL+"/")
	circles := `[...document.querySelectorAll("#shapes circle")]`
	drawn := circles + `.every((el) => el.namespaceURI === "http://www.w3.org/2000/svg" && el.getBBox().width > 0)`
	for _, step := range []struct{ button, cx string }{{"point", "10,30,50"}, {"nudge", "15,30,50"}, {"point", "15,30,50,70"}} {
		c.click(`#` + step.button)
		c.waitFor(circles + `.map((el) => el.getAttribute("cx")).join() === "` + step.cx + `"`)
		if got := c.evaluate(drawn); got != "true" {
			t.Errorf("after %s the circles are not all SVG elements that draw", step.button)
		}
	}
	c.noErrors()
}

// Finding "rows of a table without its tbody": rows added to a <table>
// written without a <tbody>, empty on the server, stand in one <tbody>.
func TestGridInTheBrowser(t *testing.T) {
	srv, _ := newServer(t)
	c := openPage(t, srv.URL+"/")
	for _, n := range []string{"1", "2", "3"} {
		c.click(`#cell`)
		c.waitFor(`document.querySelectorAll("#grid tr").length === ` + n)
		if got := c.evaluate(`[document.querySelectorAll("#grid > tbody").length, [...document.querySelectorAll("#grid tr")].every((tr) => tr.parentElement.localName === "tbody")].join()`); got != `"1,true"` {
			t.Errorf("after %s rows: tbody count, rows in it: %s", n, got)
		}
	}
	c.noErrors()
}

// Requirement "Rows rendered again alone": after each change of /many, a
// row's button picks its own row, and the rows show what the list holds.
func TestManyRowsInTheBrowser(t *testing.T) {
	srv, calls := newServer(t)
	c := openPage(t, srv.URL+"/many")
	c.click(`#hundred`)
	c.waitFor(`document.querySelectorAll("#rows li").length === 100`)
	rows := `[...document.querySelectorAll("#rows li")]`
	for _, step := range []struct{ button, count, first, last string }{
		{"tick", "100", "0", "99"},
		{"edit", "100", "0", "99"},
		{"add", "101", "0", "extra"},
		{"remove", "100", "0", "99"},
		{"half", "50", "0", "98"},
		{"reverse", "50", "98", "0"},
		{"count", "50", "98", "0"},
		{"add", "51", "98", "extra"},
		{"remove", "50", "98", "0"},
		{"thousand", "1000", "0", "999"},
	} {
		c.click(`#` + step.button)
		c.waitFor(rows + `.length === ` + step.count + ` && ` + rows + `[0].dataset.templstackKey === "` + step.first + `" && ` + rows + `.at(-1).dataset.templstackKey === "` + step.last + `"`)
		for _, at := range []string{"0", "Math.floor(" + rows + ".length / 2)", rows + ".length - 1"} {
			key := c.evaluate(rows + `[` + at + `].dataset.templstackKey`)
			c.evaluate(rows + `[` + at + `].querySelector("button").click()`)
			c.waitFor(`document.querySelector("#picked").textContent === ` + key)
		}
		if got := c.evaluate(`document.querySelector('#rows [data-templstack-key="50"]')?.firstChild.textContent.trim()`); step.button == "edit" && got != `"row 50!"` {
			t.Errorf("the edited row shows %s", got)
		}
		if got := c.evaluate(`document.querySelector("#left")?.textContent ?? ""`); step.button != "thousand" && step.button != "tick" && got != `""` && got != `"`+step.count+` rows"` {
			t.Errorf("after %s the count shows %s", step.button, got)
		}
	}
	if calls.Load() != 0 {
		t.Errorf("%d requests for the rows", calls.Load())
	}
	c.noErrors()
}

// costKinds are the changes TestManyRowsCost measures: the button clicked,
// and the button that undoes it before the next one, or "". The kinds named
// "counted" run with the count of the rows shown in the block.
var costKinds = []struct{ name, button, before, after string }{
	{"same", "tick", "", ""},
	{"edit", "edit", "", ""},
	{"add", "add", "", "remove"},
	{"remove", "remove", "add", ""},
	{"half", "half", "", "SIZE"},
	{"reverse", "reverse", "", ""},
	{"add,counted", "add", "", "remove"},
	{"remove,counted", "remove", "add", ""},
}

// costSteps are the parts of a render the runtime may measure with
// performance.measure; rest is the click's task without them.
var costSteps = []string{"ts:fn", "ts:parse", "ts:dispose", "ts:morph", "ts:bind"}

// TestManyRowsCost measures each change of /many (costKinds) for 100 and
// 1000 rows, at full speed and with the CPU throttled four times: the median
// of 20 clicks, from the click to the end of the task, which holds the
// handler, the render, the morph and the bindings, with the minimum and the
// maximum, and the median of each step the runtime measured. With
// STRUCTURE_PROFILE=1 it logs the functions with the most self time over 20
// renders of the same rows, 1000 rows at 4x. It runs only with
// STRUCTURE_COST=1.
func TestManyRowsCost(t *testing.T) {
	if os.Getenv("STRUCTURE_COST") != "1" {
		t.Skip("set STRUCTURE_COST=1 to measure")
	}
	srv, _ := newServer(t)
	c := openPage(t, srv.URL+"/many")
	t.Logf("COST page bytes=%s", c.evaluate(`document.documentElement.outerHTML.length`))
	click := func(id string) string {
		return c.evaluate(`(() => { const { promise, resolve } = Promise.withResolvers(); performance.clearMeasures(); const t0 = performance.now(); document.querySelector("#` + id + `").click(); setTimeout(() => resolve(JSON.stringify([performance.now() - t0, ...` + quote(strings.Join(costSteps, " ")) + `.split(" ").map((name) => performance.getEntriesByName(name).reduce((sum, e) => sum + e.duration, 0))]))); return promise; })()`)
	}
	median := func(xs []float64) float64 {
		slices.Sort(xs)
		return (xs[len(xs)/2-1] + xs[len(xs)/2]) / 2
	}
	for _, rate := range []int{1, 4} {
		c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": rate})
		for _, size := range []string{"hundred", "thousand"} {
			for _, kind := range costKinds {
				c.evaluate(`document.querySelector("#` + size + `").click()`)
				counted := strings.HasSuffix(kind.name, "counted")
				if counted {
					click("count")
				}
				c.sleep(300 * time.Millisecond)
				steps := make([][]float64, len(costSteps)+1)
				for range 20 {
					if kind.before != "" {
						click(kind.before)
					}
					var got []float64
					var text string
					if err := json.Unmarshal([]byte(click(kind.button)), &text); err != nil {
						t.Fatal(err)
					}
					if err := json.Unmarshal([]byte(text), &got); err != nil {
						t.Fatal(err)
					}
					for i, ms := range got {
						steps[i] = append(steps[i], ms)
					}
					switch kind.after {
					case "":
					case "SIZE":
						click(size)
					default:
						click(kind.after)
					}
				}
				if counted {
					click("count")
				}
				total := slices.Clone(steps[0])
				slices.Sort(total)
				line := fmt.Sprintf("COST %s rows=%s cpu=%dx median=%.1fms min=%.1fms max=%.1fms", kind.name, map[string]string{"hundred": "100", "thousand": "1000"}[size], rate, median(slices.Clone(steps[0])), total[0], total[len(total)-1])
				for i, name := range costSteps {
					line += fmt.Sprintf(" %s=%.1f", strings.TrimPrefix(name, "ts:"), median(steps[i+1]))
				}
				t.Log(line)
			}
		}
	}
	if os.Getenv("STRUCTURE_PROFILE") == "1" {
		c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": 4})
		c.evaluate(`document.querySelector("#thousand").click()`)
		c.sleep(300 * time.Millisecond)
		c.call("Profiler.enable", map[string]any{})
		c.call("Profiler.setSamplingInterval", map[string]any{"interval": 100})
		c.call("Profiler.start", map[string]any{})
		for range 20 {
			click("tick")
		}
		var stopped struct {
			Profile struct {
				Nodes []struct {
					ID        int `json:"id"`
					CallFrame struct {
						FunctionName string `json:"functionName"`
						URL          string `json:"url"`
						LineNumber   int    `json:"lineNumber"`
					} `json:"callFrame"`
				} `json:"nodes"`
				Samples    []int `json:"samples"`
				TimeDeltas []int `json:"timeDeltas"`
			} `json:"profile"`
		}
		if err := json.Unmarshal(c.call("Profiler.stop", map[string]any{}), &stopped); err != nil {
			t.Fatal(err)
		}
		c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": 1})
		names := map[int]string{}
		for _, n := range stopped.Profile.Nodes {
			file := n.CallFrame.URL[strings.LastIndex(n.CallFrame.URL, "/")+1:]
			names[n.ID] = fmt.Sprintf("%s %s:%d", n.CallFrame.FunctionName, file, n.CallFrame.LineNumber+1)
		}
		self := map[string]float64{}
		all := 0.0
		for i, id := range stopped.Profile.Samples {
			ms := float64(stopped.Profile.TimeDeltas[i]) / 1000
			self[names[id]] += ms
			all += ms
		}
		keys := slices.Collect(maps.Keys(self))
		slices.SortFunc(keys, func(a, b string) int { return cmp.Compare(self[b], self[a]) })
		for _, k := range keys[:min(30, len(keys))] {
			t.Logf("PROFILE %6.1fms %4.1f%% %s", self[k], 100*self[k]/all, k)
		}
	}
	c.noErrors()
}

// noErrors fails the test on an error the page reported.
func (c *cdp) noErrors() {
	c.t.Helper()
	if got := c.evaluate(`globalThis.e2eErrors.join(" | ")`); got != `""` {
		c.t.Errorf("the page reported: %s", got)
	}
}

// cdp is a small client of the Chrome DevTools Protocol over
// --remote-debugging-pipe, as examples/form_rows' test: JSON messages,
// each ended by a NUL byte, written to Chrome's descriptor 3 and read from
// its descriptor 4.
type cdp struct {
	t       *testing.T
	in      *os.File
	out     *bufio.Reader
	next    int
	session string
}

// call sends method with params in the attached session and returns its
// result; events and other answers are skipped.
func (c *cdp) call(method string, params map[string]any) jsontext.Value {
	c.t.Helper()
	result, err := c.try(method, params)
	if err != nil {
		c.t.Fatalf("%s: %v", method, err)
	}
	return result
}

// try is call, with the protocol's error returned: an evaluation while a
// document loads may find no context.
func (c *cdp) try(method string, params map[string]any) (jsontext.Value, error) {
	c.next++
	message := map[string]any{"id": c.next, "method": method, "params": params}
	if c.session != "" {
		message["sessionId"] = c.session
	}
	data, err := json.Marshal(message)
	if err != nil {
		return nil, err
	}
	if _, err := c.in.Write(append(data, 0)); err != nil {
		return nil, err
	}
	for {
		line, err := c.out.ReadBytes(0)
		if err != nil {
			return nil, err
		}
		var answer struct {
			ID     int            `json:"id"`
			Result jsontext.Value `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(bytes.TrimSuffix(line, []byte{0}), &answer); err != nil {
			return nil, err
		}
		if answer.ID != c.next {
			continue
		}
		if answer.Error != nil {
			return nil, errors.New(answer.Error.Message)
		}
		return answer.Result, nil
	}
}

// evaluate runs expression in the page, awaiting a promise, and returns its
// value as JSON text.
func (c *cdp) evaluate(expression string) string {
	c.t.Helper()
	var result struct {
		Result struct {
			Value any `json:"value"`
		} `json:"result"`
		ExceptionDetails any `json:"exceptionDetails"`
	}
	raw := c.call("Runtime.evaluate", map[string]any{"expression": expression, "awaitPromise": true, "returnByValue": true})
	if err := json.Unmarshal(raw, &result); err != nil || result.ExceptionDetails != nil {
		c.t.Fatalf("evaluate %s: %v %v", expression, err, result.ExceptionDetails)
	}
	text, _ := json.Marshal(result.Result.Value)
	return string(text)
}

// waitFor waits up to limit for condition, an expression, to be true,
// through the load of another document, polling by elapsed time.
func (c *cdp) waitFor(condition string, limit ...time.Duration) {
	c.t.Helper()
	wait := 10 * time.Second
	if len(limit) > 0 {
		wait = limit[0]
	}
	check := `(() => { try { return Boolean(` + condition + `); } catch { return false; } })()`
	for start := time.Now(); ; {
		result, err := c.try("Runtime.evaluate", map[string]any{"expression": check, "returnByValue": true})
		if err == nil && strings.Contains(string(result), `"value":true`) {
			return
		}
		if time.Since(start) > wait {
			c.t.Fatalf("waited %s for %s (%v)", wait, condition, err)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// waitReady waits for the runtime as the drivers' e2eReady of package
// browser does (browser/e2e/navigate_e2e_test.go), which this package cannot
// reach: up to 20 seconds by elapsed time, for <html
// data-templstack="ready">, which the runtime sets after its dynamic
// imports load; on timeout it reports the scripts the page loaded, each
// with its status when that is not 200: 0 for a network error (a module
// whose body broke off has no entry at all).
func (c *cdp) waitReady() {
	c.t.Helper()
	for start := time.Now(); c.evaluate(`document.documentElement?.dataset.templstack === "ready"`) != "true"; {
		if time.Since(start) > 20*time.Second {
			scripts := c.evaluate(`performance.getEntriesByType("resource").filter((e) => new URL(e.name).pathname.endsWith(".js")).map((e) => new URL(e.name).pathname + (e.responseStatus === 200 ? "" : "(" + e.responseStatus + ")")).join(" ")`)
			c.t.Fatalf("the runtime was not ready after 20 seconds; scripts loaded: %s", scripts)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// sleep waits d in the page's time, so nothing else of the test runs.
func (c *cdp) sleep(d time.Duration) {
	c.t.Helper()
	c.evaluate(`(() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ` + strconv.Itoa(int(d.Milliseconds())) + `); return promise; })()`)
}

// typeInto replaces the text of the field of selector with text, typed.
func (c *cdp) typeInto(selector, text string) {
	c.t.Helper()
	c.evaluate(`(() => { const el = document.querySelector(` + quote(selector) + `); el.focus(); el.value = ""; })()`)
	c.call("Input.insertText", map[string]any{"text": text})
}

// click clicks the center of the element of selector, as a mouse does.
func (c *cdp) click(selector string) {
	c.t.Helper()
	var box struct{ X, Y float64 }
	if err := json.Unmarshal([]byte(c.evaluate(`(() => { const r = document.querySelector(`+quote(selector)+`).getBoundingClientRect(); return { X: r.x + r.width / 2, Y: r.y + r.height / 2 }; })()`)), &box); err != nil {
		c.t.Fatal(err)
	}
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		c.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": box.X, "y": box.Y, "button": "left", "clickCount": 1})
	}
}

func quote(s string) string {
	data, _ := json.Marshal(s)
	return string(data)
}

// openPageWith loads url in headless Chrome, muted, attached over the
// DevTools Protocol, with before run first in every document, and waits for
// the runtime's start. Chrome stops at the test's end.
func openPageWith(t *testing.T, url, before string) *cdp {
	t.Helper()
	browser := ""
	for _, name := range []string{os.Getenv("CHROME"), "google-chrome-stable", "google-chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); name != "" && err == nil {
			browser = path
			break
		}
	}
	if browser == "" {
		t.Fatal("this test needs Google Chrome or Chromium; set CHROME to its path")
	}
	if err := os.MkdirAll(".templstack", 0o755); err != nil {
		t.Fatal(err)
	}
	profile, err := os.MkdirTemp(".templstack", "chrome")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(profile) })
	toChrome, in, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	out, fromChrome, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	t.Cleanup(cancel)
	command := exec.CommandContext(ctx, browser,
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--window-size=1000,1400", "--user-data-dir="+profile,
		"--remote-debugging-pipe", "about:blank")
	command.ExtraFiles = []*os.File{toChrome, fromChrome} // descriptors 3 and 4
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	toChrome.Close()
	fromChrome.Close()
	t.Cleanup(sync.OnceFunc(func() {
		in.Close() // Chrome exits when its pipe closes
		command.Wait()
	}))
	c := &cdp{t: t, in: in, out: bufio.NewReader(out)}
	var targets struct {
		TargetInfos []struct {
			TargetID string `json:"targetId"`
			Type     string `json:"type"`
		} `json:"targetInfos"`
	}
	if err := json.Unmarshal(c.call("Target.getTargets", map[string]any{}), &targets); err != nil {
		t.Fatal(err)
	}
	for _, target := range targets.TargetInfos {
		if target.Type == "page" {
			var attached struct {
				SessionID string `json:"sessionId"`
			}
			json.Unmarshal(c.call("Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}), &attached)
			c.session = attached.SessionID
			break
		}
	}
	if c.session == "" {
		t.Fatal("no page to attach to")
	}
	c.call("Page.enable", map[string]any{})
	// The page's errors, in every document the page loads.
	c.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `globalThis.e2eErrors = []; addEventListener("error", (e) => e2eErrors.push(String(e.message)));`})
	if before != "" {
		c.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": before})
	}
	c.call("Page.navigate", map[string]any{"url": url})
	c.waitReady()
	return c
}

// openPage is openPageWith with no script before the page.
func openPage(t *testing.T, url string) *cdp { return openPageWith(t, url, "") }

// Finding "lists whose parents change places": two lists of rows whose
// elements the block swaps keep each its own rows, and follow their state.
func TestPairInTheBrowser(t *testing.T) {
	srv, _ := newServer(t)
	c := openPage(t, srv.URL+"/")
	lists := `[...document.querySelectorAll("#pair ul")].map((ul) => ul.id + ":" + [...ul.children].map((li) => li.textContent).join(",")).join("|")`
	// The section is the page's last: in view, for click's coordinates.
	c.evaluate(`(document.querySelector(".pair").scrollIntoView({ block: "center" }), 0)`)
	for _, step := range []struct{ button, want string }{
		{"swap", "ys:y1|xs:x1,x2"},
		{"morex", "ys:y1|xs:x1,x2,x3"},
		{"swap", "xs:x1,x2,x3|ys:y1"},
	} {
		c.click(`#` + step.button)
		c.waitFor(lists + ` === "` + step.want + `"`)
	}
	c.noErrors()
}
