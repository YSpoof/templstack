package pages_test

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/coherence/pages/view"
	"github.com/yspoof/templstack/internal/render"
)

// pageAction is what a visitor does before the browser renders the block
// again, as the step driver of the blocks suite takes it
// (internal/coherence/blocks/stepdriver.js): kind "capture" sets the
// block's capture at, kind "model" types into the binding at of the last
// render, in markup order.
type pageAction struct {
	Kind  string         `json:"kind"`
	At    int            `json:"at"`
	Value jsontext.Value `json:"value"`
}

// pageStep is a render of the block of PageSiblings (siblings.templ) after
// the actions do: its markup must be the block's in the page at path; same
// asks for the identities of the first render.
type pageStep struct {
	do   []pageAction
	path string
	same bool
}

func setCapture(at int, value string) pageAction {
	return pageAction{"capture", at, jsontext.Value(value)}
}
func typeInto(at int, value string) pageAction { return pageAction{"model", at, jsontext.Value(value)} }

// pageStepCases are the cases of TestPageSiblingSteps, each the steps of
// the one block of a page.
var pageStepCases = [][]pageStep{
	// The captures of the block of PageSiblings (siblings.templ) are a (1),
	// b (2), todo (4) and done (6); its bindings x, y, the todo rows', the
	// done rows', then the toggles'.
	{
		{path: "/siblings"},
		{do: []pageAction{typeInto(1, `"7"`)}, path: "/siblings?y=7", same: true},
		{do: []pageAction{setCapture(1, "false")}, path: "/siblings?a=false&y=7"},
		{do: []pageAction{setCapture(1, "true")}, path: "/siblings?y=7"},
		{do: []pageAction{typeInto(2, "true")}, path: "/siblings?y=7&editing=5"},
		{do: []pageAction{setCapture(4, `["6"]`), setCapture(6, `["5"]`)}, path: "/siblings?y=7&editing=5&todo=6&done=5"},
		{do: []pageAction{setCapture(4, `["5","6"]`), setCapture(6, `[]`)}, path: "/siblings?y=7"},
		{do: []pageAction{typeInto(5, `"77"`)}, path: "/siblings?y=7&n=77"},
		{do: []pageAction{setCapture(1, "false")}, path: "/siblings?a=false&y=7&n=77"},
	},
	// The tagless switch of PageSwitches (switches.templ): its captures are
	// Count (0) and phase (1); each case's state starts again when the
	// case returns.
	{
		{path: "/switches"},
		{do: []pageAction{typeInto(0, `"7"`)}, path: "/switches?x=7", same: true},
		{do: []pageAction{setCapture(1, `"matched"`)}, path: "/switches?phase=matched&x=7"},
		{do: []pageAction{typeInto(0, `"9"`)}, path: "/switches?phase=matched&x=7&y=9"},
		{do: []pageAction{setCapture(1, `"idle"`)}, path: "/switches?phase=idle&x=7&y=9"},
		{do: []pageAction{setCapture(1, `"listening"`)}, path: "/switches"},
	},
	// The block of PageIslandHidden (islandhidden.templ) beside islands
	// behind hidden attributes of the same state: its capture is the tab.
	{
		{path: "/islandhidden"},
		{do: []pageAction{setCapture(0, `"files"`)}, path: "/islandhidden?tab=files"},
		{do: []pageAction{setCapture(0, `"other"`)}, path: "/islandhidden?tab=other"},
		{do: []pageAction{setCapture(0, `"docs"`)}, path: "/islandhidden"},
	},
}

// pageBlock is the one block of a page region: what the step driver takes,
// and its markup.
type pageBlock struct {
	Token   string         `json:"token"`
	Ref     string         `json:"ref"`
	Payload jsontext.Value `json:"payload"`
	States  jsontext.Value `json:"states"`
	Table   string         `json:"table"`
	Body    string         `json:"-"`
}

// blockOf returns the one block of the page at path, its token replaced by
// token unless token is "".
func blockOf(t *testing.T, path, token string) pageBlock {
	t.Helper()
	doc := get(t, view.Handler(), path)
	region, table := regionRe.FindStringSubmatch(doc), tableRe.FindStringSubmatch(doc)
	if region == nil || table == nil {
		t.Fatalf("%s: no page region or table", path)
	}
	own, html := region[1], region[2]
	open, close := "<!--ts% "+own+" ", "<!--/ts% "+own
	head, rest, ok := strings.Cut(html[max(strings.Index(html, open), 0)+len(open):], "-->")
	j := strings.Index(rest, close)
	if !strings.Contains(html, open) || !ok || j < 0 || strings.Contains(rest[j+len(close):], open) {
		t.Fatalf("%s: not one block in %s", path, html)
	}
	ref, payload, _ := strings.Cut(head, " ")
	ids, _, _ := strings.Cut(rest[j+len(close):], "-->")
	ids = strings.TrimSpace(ids)
	if ids == "" {
		ids = "[]"
	}
	b := pageBlock{Token: own, Ref: ref, Payload: jsontext.Value(payload), States: jsontext.Value(ids), Table: table[2], Body: rest[:j]}
	if token != "" {
		b.Token, b.Body = token, strings.ReplaceAll(b.Body, own, token)
	}
	return b
}

// TestPageSiblingSteps binds the block of each case's page as the browser does,
// adopting the region identities its end comment lists, then renders it
// again after each step's actions: the markup must be the block's in the
// page the server answers for the step's values; a step marked same keeps
// every signal of the first render; any other shows a signal of the first
// render only where that render showed it, under the same ref.
func TestPageSiblingSteps(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	type stepPlan struct {
		Region pageBlock      `json:"region"`
		Steps  [][]pageAction `json:"steps"`
	}
	var plan []stepPlan
	total := 0
	for _, c := range pageStepCases {
		p := stepPlan{Region: blockOf(t, c[0].path, "")}
		for _, s := range c[1:] {
			p.Steps = append(p.Steps, s.do)
		}
		plan = append(plan, p)
		total += len(c)
	}
	lines := runSteps(t, plan, moduleValue(t, get(t, view.Handler(), "/_templstack/exprs.js")))
	if len(lines) != total {
		t.Fatalf("%d renders for %d steps: %q", len(lines), total, lines)
	}
	for k, c := range pageStepCases {
		var signals0 string
		var firstSignals [][]jsontext.Value
		for i, s := range c {
			var got struct {
				HTML    string             `json:"html"`
				Signals [][]jsontext.Value `json:"signals"`
				Error   string             `json:"error"`
			}
			if err := json.Unmarshal([]byte(lines[0]), &got, jsontext.AllowInvalidUTF8(true)); err != nil {
				t.Fatalf("decoding %.200q: %v", lines[0], err)
			}
			lines = lines[1:]
			if got.Error != "" {
				t.Fatalf("%s: step %d failed in the browser: %s", c[0].path, i, got.Error)
			}
			want := blockOf(t, s.path, plan[k].Region.Token)
			if normalized(got.HTML) != normalized(want.Body) {
				t.Errorf("step %d (%s):\nserver  %q\nbrowser %q", i, s.path, normalized(want.Body), normalized(got.HTML))
			}
			text, _ := json.Marshal(got.Signals)
			switch {
			case i == 0:
				signals0, firstSignals = string(text), got.Signals
				continue
			case s.same && string(text) != signals0:
				t.Errorf("step %d (%s): the signals %s are not the first render's %s", i, s.path, text, signals0)
			}
			for _, pair := range got.Signals {
				pairText, _ := json.Marshal(pair)
				if string(pair[1]) != "null" && !slices.ContainsFunc(firstSignals, func(f []jsontext.Value) bool { b, _ := json.Marshal(f); return string(b) == string(pairText) }) {
					t.Errorf("step %d (%s): the signal %s is no signal the first render showed there: %s", i, s.path, pairText, signals0)
				}
			}
		}
	}
}

// runSteps runs the step driver of the blocks suite with plan and the
// expression tables exprs, and returns the lines it printed.
func runSteps(t *testing.T, plan any, exprs string) []string {
	t.Helper()
	return runDriver(t, "../blocks/stepdriver.js", plan, exprs)
}

// runValues is runSteps for the driver of TestFailedValues.
func runValues(t *testing.T, plan any, exprs string) []string {
	t.Helper()
	return runDriver(t, "valuesdriver.js", plan, exprs)
}

// runDriver runs the driver in file with plan and the expression tables
// exprs, and returns the lines it printed.
func runDriver(t *testing.T, file string, plan any, exprs string) []string {
	t.Helper()
	driver, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	urls := map[string]string{}
	for name, file := range map[string]string{"expr": "expr.js", "render": "blockRender.js", "wire": "wire.js", "wireValues": "wireValues.js", "reactive": "reactive.js",
		"form": "form.js", "forms": "formRender.js", "table": "signalTable.js", "dom": "test/fakeDom.mjs", "resource": "resource.js"} {
		abs, _ := filepath.Abs(filepath.Join("../../../browser", file))
		urls[name] = (&url.URL{Scheme: "file", Path: abs}).String()
	}
	planJSON, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	urlsJSON, _ := json.Marshal(urls)
	program := "const urls = " + string(urlsJSON) + ";\nconst $ = await import(urls.expr);\nconst table = " + exprs + ";\nconst plan = " + string(planJSON) + ";\n" + string(driver)
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatalf("node is not installed; the coherence suite needs it and never skips: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "--input-type=module", "-")
	cmd.Stdin = strings.NewReader(program)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("node failed: %v\n%s", err, stderr.String())
	}
	return slices.Collect(strings.Lines(stdout.String()))
}
