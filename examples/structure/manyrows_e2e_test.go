//go:build e2e

package main

import (
	"cmp"
	"encoding/json/v2"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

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
