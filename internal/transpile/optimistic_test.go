package transpile_test

import (
	"encoding/json/v2"
	"os"
	"strings"
	"testing"
)

// optimisticTable is browser/testdata/optimistic.json, every key: an
// unknown one fails the decoding. The browser runs the cases
// (browser/test/reactive.optimistic.test.mjs); here they are checked for form.
type optimisticTable struct {
	Method       string `json:"method"`
	RunParameter string `json:"runParameter"`
	Cases        []struct {
		Name  string `json:"name"`
		Start any    `json:"start"`
		Steps []struct {
			Do    string `json:"do"`
			Run   int    `json:"run"`
			To    any    `json:"to"`
			Shown any    `json:"shown"`
			Value any    `json:"value"`
		} `json:"steps"`
	} `json:"cases"`
}

func readOptimistic(t *testing.T) optimisticTable {
	t.Helper()
	data, err := os.ReadFile("../../browser/testdata/optimistic.json")
	if err != nil {
		t.Fatalf("the shared table is missing: %v", err)
	}
	var table optimisticTable
	if err := json.Unmarshal(data, &table, json.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("optimistic.json: %v", err)
	}
	return table
}

// The table's cases are well formed: each step names what it does and
// carries what that needs and nothing else, and the expected shown value
// and value.
func TestSharedOptimisticCases(t *testing.T) {
	table := readOptimistic(t)
	if len(table.Cases) < 8 {
		t.Errorf("%d cases", len(table.Cases))
	}
	names := map[string]bool{}
	for _, c := range table.Cases {
		if c.Name == "" || names[c.Name] || c.Start == nil || len(c.Steps) == 0 {
			t.Errorf("case %q: a unique name, a start value and steps", c.Name)
		}
		names[c.Name] = true
		for i, step := range c.Steps {
			var ok bool
			switch step.Do {
			case "layer":
				ok = step.Run > 0 && step.To != nil
			case "set":
				ok = step.Run == 0 && step.To != nil
			case "end":
				ok = step.Run > 0 && step.To == nil
			case "clear":
				ok = step.Run == 0 && step.To == nil
			}
			if !ok || step.Shown == nil || step.Value == nil {
				t.Errorf("case %q step %d: malformed %+v", c.Name, i+1, step)
			}
		}
	}
}

// Requirements "Optimistic value translation" and "Optimistic values in
// handlers": the method and the run's parameter are the table's; the run
// follows the literal's parameters, and the event slot of a handler
// without any.
func TestOptimisticSources(t *testing.T) {
	table := readOptimistic(t)
	m, r := "."+table.Method+"(", table.RunParameter
	for key, want := range map[string]string{
		"optimistic":         `(flag) => (e$, ` + r + `) => { flag` + m + `true, ` + r + `); }`,
		"optimisticCall":     `(flag, count, double) => async (e$, ` + r + `) => { flag` + m + `(!flag.get()), ` + r + `); count.set((await double.call(count.get()))); }`,
		"optimisticEvent":    `(label) => (e, ` + r + `) => { label` + m + `e.value(), ` + r + `); }`,
		"optimisticDispatch": `(flag) => (e$, ` + r + `) => { $.dispatch(e$, "app:x"); flag` + m + `true, ` + r + `); }`,
		"optimisticEffect":   `(label) => (q, ` + r + `) => { label` + m + `q, ` + r + `); }`,
		"optimisticSize":     `(count) => (w, h, ` + r + `) => { count` + m + `$.mul(w, h), ` + r + `); }`,
		"optimisticRefresh":  `(label, results) => (e$, ` + r + `) => { label` + m + `"go", ` + r + `); results.refresh(); }`,
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
	}
	// A handler without SetOptimistic takes no run.
	js, err := apiCase(t, "streamEach")
	if err != nil || strings.Contains(js.Source, r) {
		t.Errorf("streamEach: %s %v", js.Source, err)
	}
}
