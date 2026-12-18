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

// pageSteps: the captures of the block are a (1), b (2), todo (4) and done
// (6); its bindings x, y, the todo rows', the done rows', then the
// toggles'.
var pageSteps = []pageStep{
	{path: "/siblings"},
	{do: []pageAction{typeInto(1, `"7"`)}, path: "/siblings?y=7", same: true},
	{do: []pageAction{setCapture(1, "false")}, path: "/siblings?a=false&y=7"},
	{do: []pageAction{setCapture(1, "true")}, path: "/siblings?y=7"},
	{do: []pageAction{typeInto(2, "true")}, path: "/siblings?y=7&editing=5"},
	{do: []pageAction{setCapture(4, `["6"]`), setCapture(6, `["5"]`)}, path: "/siblings?y=7&editing=5&todo=6&done=5"},
	{do: []pageAction{setCapture(4, `["5","6"]`), setCapture(6, `[]`)}, path: "/siblings?y=7"},
	{do: []pageAction{typeInto(5, `"77"`)}, path: "/siblings?y=7&n=77"},
	{do: []pageAction{setCapture(1, "false")}, path: "/siblings?a=false&y=7&n=77"},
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

// TestPageSiblingSteps binds the block of a page as the browser does,
// adopting the region identities its end comment lists, then renders it
// again after each step's actions: the markup must be the block's in the
// page the server answers for the step's values; a step marked same keeps
// every signal of the first render; any other shows a signal of the first
// render only where that render showed it, under the same ref.
func TestPageSiblingSteps(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	first := blockOf(t, pageSteps[0].path, "")
	var steps [][]pageAction
	for _, s := range pageSteps[1:] {
		steps = append(steps, s.do)
	}
	plan := []struct {
		Region pageBlock      `json:"region"`
		Steps  [][]pageAction `json:"steps"`
	}{{first, steps}}
	lines := runSteps(t, plan, moduleValue(t, get(t, view.Handler(), "/_templstack/exprs.js")))
	if len(lines) != len(pageSteps) {
		t.Fatalf("%d renders for %d steps: %q", len(lines), len(pageSteps), lines)
	}
	var signals0 string
	var firstSignals [][]jsontext.Value
	for i, s := range pageSteps {
		var got struct {
			HTML    string             `json:"html"`
			Signals [][]jsontext.Value `json:"signals"`
			Error   string             `json:"error"`
		}
		if err := json.Unmarshal([]byte(lines[i]), &got, jsontext.AllowInvalidUTF8(true)); err != nil {
			t.Fatalf("decoding %.200q: %v", lines[i], err)
		}
		if got.Error != "" {
			t.Fatalf("step %d failed in the browser: %s", i, got.Error)
		}
		want := blockOf(t, s.path, first.Token)
		if normalized(got.HTML) != normalized(want.Body) {
			t.Errorf("step %d (%s):\nserver  %q\nbrowser %q", i, s.path, normalized(want.Body), normalized(got.HTML))
		}
		text, _ := json.Marshal(got.Signals)
		switch {
		case i == 0:
			signals0, firstSignals = string(text), got.Signals
			continue
		case s.same && string(text) != signals0:
			t.Errorf("step %d: the signals %s are not the first render's %s", i, text, signals0)
		}
		for _, pair := range got.Signals {
			pairText, _ := json.Marshal(pair)
			if string(pair[1]) != "null" && !slices.ContainsFunc(firstSignals, func(f []jsontext.Value) bool { b, _ := json.Marshal(f); return string(b) == string(pairText) }) {
				t.Errorf("step %d: the signal %s is no signal the first render showed there: %s", i, pairText, signals0)
			}
		}
	}
}

// runSteps runs the step driver of the blocks suite with plan and the
// expression tables exprs, and returns the lines it printed.
func runSteps(t *testing.T, plan any, exprs string) []string {
	t.Helper()
	driver, err := os.ReadFile("../blocks/stepdriver.js")
	if err != nil {
		t.Fatal(err)
	}
	urls := map[string]string{}
	for name, file := range map[string]string{"expr": "expr.js", "render": "blockRender.js", "wire": "wire.js", "reactive": "reactive.js",
		"forms": "formRender.js", "table": "signalTable.js", "dom": "test/fakeDom.mjs"} {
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
