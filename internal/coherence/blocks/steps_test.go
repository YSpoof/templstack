package blocks_test

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

//go:embed stepdriver.js
var stepDriver string

// action is what a visitor does before the browser renders a block again:
// kind "capture" sets the block's capture at (its parameter cAT in the
// generated function), kind "model" types into the binding at of the last
// render, in markup order; value is as the wire carries it. Kind "lead"
// waits until the tab is granted the locks it asked for.
type action struct {
	Kind  string         `json:"kind"`
	At    int            `json:"at"`
	Value jsontext.Value `json:"value"`
}

func capture(at int, value string) action { return action{"capture", at, jsontext.Value(value)} }
func model(at int, value string) action   { return action{"model", at, jsontext.Value(value)} }
func lead() action                        { return action{"lead", 0, jsontext.Value("null")} }

// step is one render of a block: the actions before it, none for the
// first, and the server's render of the same values, whose block the
// browser's must equal; same asks for the identities of the first render.
type step struct {
	do     []action
	server templ.Component
	same   bool
}

// stepCases are the cases of sibling scopes (cases_siblings.templ): the
// first of two stateful siblings (an if, a list, a component call or value)
// leaves and returns, and the second keeps
// its state, which the visitor typed into it first.
var stepCases = map[string][]step{
	"SiblingIfs": {
		{server: view.SiblingIfs(true, true, 1, 2)},
		{do: []action{model(1, `"7"`)}, server: view.SiblingIfs(true, true, 1, 7), same: true},
		{do: []action{capture(1, "false")}, server: view.SiblingIfs(false, true, 1, 7)},
		{do: []action{capture(1, "true")}, server: view.SiblingIfs(true, true, 1, 7)},
		{do: []action{capture(3, "false")}, server: view.SiblingIfs(true, false, 1, 7)},
	},
	"SiblingLists": {
		{server: view.SiblingLists([]string{"5", "6"}, nil, "")},
		{do: []action{model(0, "true")}, server: view.SiblingLists([]string{"5", "6"}, nil, "5"), same: true},
		{do: []action{capture(1, `["6"]`), capture(3, `["5"]`)}, server: view.SiblingLists([]string{"6"}, []string{"5"}, "5")},
		{do: []action{capture(1, `["5","6"]`), capture(3, `[]`)}, server: view.SiblingLists([]string{"5", "6"}, nil, "")},
		// The rows reordered: a row's state follows its key.
		{do: []action{model(1, "true")}, server: view.SiblingLists([]string{"5", "6"}, nil, "6")},
		{do: []action{capture(1, `["6","5"]`)}, server: view.SiblingLists([]string{"6", "5"}, nil, "6")},
	},
	"SiblingCalls": {
		{server: view.SiblingCalls(true, 20, 40)},
		{do: []action{model(1, `"55"`), model(3, `"77"`)}, server: view.SiblingCalls(true, 55, 77), same: true},
		{do: []action{capture(1, "false")}, server: view.SiblingCalls(false, 55, 77)},
		{do: []action{capture(1, "true")}, server: view.SiblingCalls(true, 55, 77)},
	},
	"SiblingValues": {
		{server: view.SiblingValues(true, 20)},
		{do: []action{model(1, `"55"`)}, server: view.SiblingValues(true, 55), same: true},
		{do: []action{capture(2, "false")}, server: view.SiblingValues(false, 55)},
		{do: []action{capture(2, "true")}, server: view.SiblingValues(true, 55)},
	},
	// Through components of another package that hold no state
	// (cases_frames.templ): the state of what they are given is the
	// block's, by the call's place.
	"SiblingFrames": {
		{server: view.SiblingFrames(true, true, 20)},
		{do: []action{model(1, `"55"`)}, server: view.SiblingFrames(true, true, 55), same: true},
		{do: []action{capture(1, "false")}, server: view.SiblingFrames(false, true, 55)},
		{do: []action{capture(1, "true")}, server: view.SiblingFrames(true, true, 55)},
		{do: []action{capture(2, "false")}, server: view.SiblingFrames(true, false, 55)},
	},
	// Elements that keep what a script set (cases_keep.templ): the rows change
	// text, reorder, lose and gain rows.
	"KeepRows": {
		{server: view.KeepRows([]string{"a", "b", "c"}, "x")},
		{do: []action{capture(2, `"y"`)}, server: view.KeepRows([]string{"a", "b", "c"}, "y")},
		{do: []action{capture(1, `["c","a","b"]`)}, server: view.KeepRows([]string{"c", "a", "b"}, "y")},
		{do: []action{capture(1, `["a","d"]`)}, server: view.KeepRows([]string{"a", "d"}, "y")},
		{do: []action{capture(1, `[]`)}, server: view.KeepRows(nil, "y")},
		{do: []action{capture(1, `["b"]`)}, server: view.KeepRows([]string{"b"}, "y")},
	},
	"SiblingWrapped": siblingPairSteps(view.SiblingWrapped),
	"SiblingParts":   siblingPairSteps(view.SiblingParts),
	"SiblingBoxes":   siblingPairSteps(view.SiblingBoxes),
	// State behind ui.NotFound (cases_frames.templ): neither branch takes the
	// other's, and a row's follows its key.
	"HiddenBranches": {
		{server: view.HiddenBranches(true, 10, 20)},
		{do: []action{model(0, `"55"`)}, server: view.HiddenBranches(true, 55, 20), same: true},
		{do: []action{capture(1, "false")}, server: view.HiddenBranches(false, 55, 20)},
		{do: []action{model(0, `"77"`)}, server: view.HiddenBranches(false, 55, 77)},
		{do: []action{capture(1, "true")}, server: view.HiddenBranches(true, 10, 77)},
	},
	"HiddenRows": {
		{server: view.HiddenRows([]string{"a", "b"}, "")},
		{do: []action{model(1, "true")}, server: view.HiddenRows([]string{"a", "b"}, "b"), same: true},
		{do: []action{capture(1, `["b"]`)}, server: view.HiddenRows([]string{"b"}, "b")},
		{do: []action{capture(1, `["a","b"]`)}, server: view.HiddenRows([]string{"a", "b"}, "b")},
		{do: []action{capture(1, `["b","a"]`)}, server: view.HiddenRows([]string{"b", "a"}, "b")},
	},
	// A branch that leaves drops its state: it starts again when it returns.
	"SiblingElseIfs": {
		{server: view.SiblingElseIfs(1, 1)},
		{do: []action{model(0, `"7"`)}, server: view.SiblingElseIfs(1, 7), same: true},
		{do: []action{capture(1, `"2"`)}, server: view.SiblingElseIfs(2, 7)},
		{do: []action{capture(1, `"3"`)}, server: view.SiblingElseIfs(3, 7)},
		{do: []action{capture(1, `"1"`)}, server: view.SiblingElseIfs(1, 1)},
	},
	"SiblingNested": {
		{server: view.SiblingNested([]string{"a", "b"}, []string{"x", "y"}, "")},
		{do: []action{model(3, "true")}, server: view.SiblingNested([]string{"a", "b"}, []string{"x", "y"}, "by"), same: true},
		{do: []action{capture(1, `["b"]`)}, server: view.SiblingNested([]string{"b"}, []string{"x", "y"}, "by")},
		{do: []action{capture(2, `["y","x"]`)}, server: view.SiblingNested([]string{"b"}, []string{"y", "x"}, "by")},
		{do: []action{capture(1, `["a","b"]`)}, server: view.SiblingNested([]string{"a", "b"}, []string{"y", "x"}, "by")},
	},
	"SiblingRowSwitch": {
		{server: view.SiblingRowSwitch([]string{"a", "b", "c"}, 1)},
		{do: []action{capture(1, `["b","c"]`)}, server: view.SiblingRowSwitch([]string{"b", "c"}, 1)},
		{do: []action{capture(1, `["c","b"]`)}, server: view.SiblingRowSwitch([]string{"c", "b"}, 1)},
		{do: []action{capture(2, `"2"`)}, server: view.SiblingRowSwitch([]string{"c", "b"}, 2)},
	},
	// Switches over state (cases_switches.templ): the matching case moves
	// with the state, the first true one in Go's order; a case that leaves
	// drops its state, a case list keeps it.
	"SwitchState": {
		{server: view.SwitchState("listening", 1, 2)},
		{do: []action{model(0, `"7"`)}, server: view.SwitchState("listening", 7, 2), same: true},
		{do: []action{capture(0, `"matched"`)}, server: view.SwitchState("matched", 7, 2)},
		{do: []action{model(0, `"9"`)}, server: view.SwitchState("matched", 7, 9)},
		{do: []action{capture(0, `"done"`)}, server: view.SwitchState("done", 7, 9)},
		{do: []action{capture(0, `"idle"`)}, server: view.SwitchState("idle", 7, 9)},
		{do: []action{capture(0, `"listening"`)}, server: view.SwitchState("listening", 1, 2)},
	},
	// Values declared inside a block from its state (cases_blocklocals.templ):
	// each render of the block computes them again.
	"BlockLocals": {
		{server: view.BlockLocals(1)},
		{do: []action{capture(0, `"3"`)}, server: view.BlockLocals(3)},
		{do: []action{capture(0, `"0"`)}, server: view.BlockLocals(0)},
		{do: []action{capture(0, `"2"`)}, server: view.BlockLocals(2)},
	},
	// A component called in the block declares the value in its own body.
	"BlockLocalsCalled": {
		{server: view.BlockLocalsCalled(1)},
		{do: []action{capture(0, `"3"`)}, server: view.BlockLocalsCalled(3)},
		{do: []action{capture(0, `"0"`)}, server: view.BlockLocalsCalled(0)},
		{do: []action{capture(0, `"5"`)}, server: view.BlockLocalsCalled(5)},
	},
	"SwitchDerived": {
		{server: view.SwitchDerived(0)},
		{do: []action{capture(1, `"3"`)}, server: view.SwitchDerived(3)},
		{do: []action{capture(1, `"-1"`)}, server: view.SwitchDerived(-1)},
		{do: []action{capture(1, `"-9"`)}, server: view.SwitchDerived(-9)},
		{do: []action{capture(1, `"0"`)}, server: view.SwitchDerived(0)},
	},
	"SwitchKind": {
		{server: view.SwitchKind("b", "a")},
		{do: []action{capture(1, `"b"`)}, server: view.SwitchKind("b", "b")},
		{do: []action{capture(1, `"c"`)}, server: view.SwitchKind("b", "c")},
	},
	"SwitchWhole": {
		{server: view.SwitchWhole(view.Listen{Phase: "a", Count: 1}, view.Listen{Phase: "a", Count: 1})},
		{do: []action{capture(0, `{"Phase":"matched","Count":"2"}`)}, server: view.SwitchWhole(view.Listen{Phase: "matched", Count: 2}, view.Listen{Phase: "a", Count: 1})},
		{do: []action{capture(0, `{"Phase":"x","Count":"5"}`)}, server: view.SwitchWhole(view.Listen{Phase: "x", Count: 5}, view.Listen{Phase: "a", Count: 1})},
		{do: []action{capture(0, `{"Phase":"a","Count":"1"}`)}, server: view.SwitchWhole(view.Listen{Phase: "a", Count: 1}, view.Listen{Phase: "a", Count: 1})},
	},
	// Two custom properties whose names differ by case only
	// (cases_urlnames.templ): each keeps its own value when the block
	// renders again.
	"CustomProps": {
		{server: view.CustomProps("a1", "b1")},
		{do: []action{capture(0, `"a2"`)}, server: view.CustomProps("a2", "b1")},
	},
	// Rows of a component keyed by locals it declares from its parameter
	// (cases_rowkeys.templ): a row's state follows its key.
	"LocalKeyRows": {
		{server: view.LocalKeyRows(itemsAB, "")},
		{do: []action{model(1, "true")}, server: view.LocalKeyRows(itemsAB, "b"), same: true},
		{do: []action{capture(0, mustJSON(reversed(itemsAB)))}, server: view.LocalKeyRows(reversed(itemsAB), "b")},
		{do: []action{capture(0, mustJSON(itemsAB[1:]))}, server: view.LocalKeyRows(itemsAB[1:], "b")},
	},
	// Keys that hold the path's separators, a slot's form and the names of
	// scopes: no row takes another's state when a row leaves.
	"SiblingKeys": {
		{server: view.SiblingKeys(separatorKeys, true)},
		{do: []action{capture(1, mustJSON(separatorKeys[1:]))}, server: view.SiblingKeys(separatorKeys[1:], true)},
		{do: []action{capture(1, mustJSON(reordered))}, server: view.SiblingKeys(reordered, true)},
		{do: []action{capture(2, "false")}, server: view.SiblingKeys(reordered, false)},
		{do: []action{capture(1, mustJSON(separatorKeys)), capture(2, "true")}, server: view.SiblingKeys(separatorKeys, true)},
	},
	// A Memory signal set in the browser (cases_memory.templ): the block
	// renders as the server renders it with that value as initial.
	"MemoryRows": {
		{server: view.MemoryRows("t7")},
		{do: []action{capture(0, `"t6"`)}, server: view.MemoryRows("t6")},
		{do: []action{capture(0, `"<t&8>"`)}, server: view.MemoryRows("<t&8>")},
		{do: []action{capture(0, `""`)}, server: view.MemoryRows("")},
		{do: []action{capture(0, `"t7"`)}, server: view.MemoryRows("t7")},
	},
	// A Broadcast signal set in the browser (cases_tabs.templ), as Memory.
	"BroadcastRows": {
		{server: view.BroadcastRows("t7")},
		{do: []action{capture(0, `"t6"`)}, server: view.BroadcastRows("t6")},
		{do: []action{capture(0, `"<t&8>"`)}, server: view.BroadcastRows("<t&8>")},
		{do: []action{capture(0, `""`)}, server: view.BroadcastRows("")},
		{do: []action{capture(0, `"t7"`)}, server: view.BroadcastRows("t7")},
	},
	// A Leader signal (cases_tabs.templ): false in the browser's first
	// render too, then true once the tab is granted the lock. The server
	// never renders that, so its render of the same block over a State does.
	"LeaderPart": {
		{server: view.LeaderPart()},
		{do: []action{lead()}, server: view.LeadStatePart(true)},
	},
	// The Memory signal through kit's handle (cases_stored.templ), whose
	// initial is "t7": after a set, its block renders as the server renders
	// the direct call with that value as initial.
	"StoredRows": {
		{server: view.StoredRows()},
		{do: []action{capture(0, `"t6"`)}, server: view.MemoryRows("t6")},
		{do: []action{capture(0, `""`)}, server: view.MemoryRows("")},
		{do: []action{capture(0, `"<t&8>"`)}, server: view.MemoryRows("<t&8>")},
	},
}

// siblingPairSteps are the steps of a case of cases_frames.templ that takes
// a0, the first sibling's if, and y0, the second's start: the visitor types
// into the second, and the first leaves and returns.
func siblingPairSteps(c func(a0 bool, y0 int) templ.Component) []step {
	return []step{
		{server: c(true, 20)},
		{do: []action{model(1, `"55"`)}, server: c(true, 55), same: true},
		{do: []action{capture(1, "false")}, server: c(false, 55)},
		{do: []action{capture(1, "true")}, server: c(true, 55)},
	}
}

var (
	separatorKeys = []string{"a", "a\x00i0b0", "a\x00", `a","i0b0`, "a]#0", `a"]#0`, "ri0b0", "i0b0", "l0", "c0", "r", "", "\x00", "0"}
	reordered     = slices.Concat(separatorKeys[:1], reversed(separatorKeys[1:]))
)

var itemsAB = []view.Item{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}}

func mustJSON(v any) string {
	text, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(text)
}

func reversed[T any](s []T) []T {
	s = slices.Clone(s)
	slices.Reverse(s)
	return s
}

// stepPlan is a case as the step driver takes it.
type stepPlan struct {
	Region region     `json:"region"`
	Steps  [][]action `json:"steps"`
}

// stepResult is one render the step driver printed.
type stepResult struct {
	HTML    string             `json:"html"`
	Signals [][]jsontext.Value `json:"signals"`
	Markers jsontext.Value     `json:"markers"`
	Error   string             `json:"error"`
}

// serverBlock renders c on the server and returns its one block, its token
// replaced by token unless token is "".
func serverBlock(t *testing.T, name string, c templ.Component, token string) region {
	t.Helper()
	ctx := ui.NewContext(context.Background())
	var b bytes.Buffer
	if err := c.Render(ctx, &b); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	own := render.From(ctx).Token()
	found := regions(t, name, b.String(), own)
	if len(found) != 1 {
		t.Fatalf("%s: %d blocks, want 1", name, len(found))
	}
	if token != "" {
		found[0].Body = strings.ReplaceAll(found[0].Body, own, token)
	}
	return found[0]
}

// TestSiblingSteps binds each case's block as the browser does, adopting
// the identities the server wrote, then renders it again after each step's
// actions. Each render's markup must be the server's for the step's
// values; the first render's signals those the server's markers name; a
// step marked same keeps them all; any other step shows a signal of the
// first render only where that render showed it, under the same ref: a
// State never takes the signal of a sibling.
func TestSiblingSteps(t *testing.T) {
	names := slices.Sorted(func(yield func(string) bool) {
		for name := range stepCases {
			if !yield(name) {
				return
			}
		}
	})
	var plan []stepPlan
	for _, name := range names {
		steps := stepCases[name]
		p := stepPlan{Region: serverBlock(t, name, steps[0].server, "")}
		for _, s := range steps[1:] {
			p.Steps = append(p.Steps, s.do)
		}
		plan = append(plan, p)
	}
	lines := runDriver(t, stepDriver, plan, tables(t))
	for i, name := range names {
		var first stepResult
		for j, s := range stepCases[name] {
			if len(lines) == 0 {
				t.Fatalf("%s: no render for step %d", name, j)
			}
			var got stepResult
			if err := json.Unmarshal([]byte(lines[0]), &got, jsontext.AllowInvalidUTF8(true)); err != nil {
				t.Fatalf("decoding %.200q: %v", lines[0], err)
			}
			lines = lines[1:]
			if got.Error != "" {
				t.Errorf("%s: step %d failed in the browser: %s", name, j, got.Error)
				break
			}
			want := serverBlock(t, name, s.server, plan[i].Region.Token)
			if normalized(got.HTML) != normalized(want.Body) {
				t.Errorf("%s: step %d:\nserver  %q\nbrowser %q", name, j, normalized(want.Body), normalized(got.HTML))
			}
			if why := stepSignals(j, s.same, first.Signals, got); why != "" {
				t.Errorf("%s: step %d: %s", name, j, why)
			}
			if j == 0 {
				first = got
				if !signalsMatch(want.Body, got.Markers) {
					t.Errorf("%s: the first render's signals: browser %s, server %s", name, got.Markers, serverSignalsText(want.Body))
				}
			}
		}
	}
	if len(lines) > 0 {
		t.Errorf("%d renders more than the steps", len(lines))
	}
}

// stepSignals returns why the signals of got, the render of step j, break
// the rule of TestSiblingSteps against first, the first render's, or "".
func stepSignals(j int, same bool, first [][]jsontext.Value, got stepResult) string {
	text := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	switch {
	case j == 0:
		return ""
	case same && text(got.Signals) != text(first):
		return "the signals " + text(got.Signals) + " are not the first render's " + text(first)
	}
	for _, pair := range got.Signals {
		if string(pair[1]) != "null" && !slices.ContainsFunc(first, func(f []jsontext.Value) bool { return text(f) == text(pair) }) {
			return "the signal " + text(pair) + " is no signal the first render showed there; first " + text(first)
		}
	}
	return ""
}
