package coherence

import (
	"slices"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/transpile"
)

// navCase is one handler of testdata/navs with its inputs and the outcome
// written by hand. There is no Go side: ui.Go, ui.Replace and ui.Back panic
// on the server, so these tests run the translations in node and compare
// the calls the driver's navigation records ("go DEST REPLACE EXTERNAL",
// "back").
type navCase struct {
	signals []bool // per handler parameter
	inputs  []value
	want    outcome
}

var navCases = map[string]navCase{
	"navGo": {[]bool{true}, intValues(7),
		outcome{Kind: "none", Signals: intValues(7), Navigations: []string{"go /posts/7 false false"}}},
	"navReplace": {nil, nil,
		outcome{Kind: "none", Signals: []value{}, Navigations: []string{"go /done?a=1#top true false"}}},
	"navBack": {nil, nil, outcome{Kind: "none", Signals: []value{}, Navigations: []string{"back"}}},
	"navThen": {[]bool{true}, stringValues("before"),
		outcome{Kind: "none", Signals: stringValues("after"), Navigations: []string{"go /a false false"}}},
	"navExternal": {nil, nil,
		outcome{Kind: "none", Signals: []value{}, Navigations: []string{"go https://pay.example/checkout false true"}}},
	"navDynamic": {[]bool{true}, stringValues("https://evil.example"),
		outcome{Kind: "none", Signals: stringValues("https://evil.example"), Navigations: []string{"go https://evil.example true false"}}},
	"navEffect": {[]bool{false}, []value{{"bool", "false"}},
		outcome{Kind: "none", Signals: []value{}, Navigations: []string{"go /step/0 false false", "go /step/1 false false"}}},
}

func TestNavigationCallsInJavaScript(t *testing.T) {
	pkg, err := gosrc.Load("testdata/navs")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := discover(pkg.Fset, pkg.Files)
	if err != nil {
		t.Fatal(err)
	}
	var plan []planCase
	for _, e := range entries {
		c, ok := navCases[e.Key]
		if !ok {
			t.Fatalf("no expected outcome for %s", e.Key)
		}
		js, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, e.Lit)
		if err != nil {
			t.Fatalf("%s: %v", e.Key, err)
		}
		if len(js.Captures) != 0 {
			t.Fatalf("%s: captures %v", e.Key, js.Captures)
		}
		form := planForm{Name: "A", Source: js.Source, Captures: []int{}}
		signals := c.signals
		if signals == nil {
			signals = []bool{}
		}
		inputs := c.inputs
		if inputs == nil {
			inputs = []value{}
		}
		plan = append(plan, planCase{Key: e.Key, Signals: signals, Result: "none", Inputs: [][]value{inputs}, Forms: []planForm{form}})
	}
	if len(plan) != len(navCases) {
		t.Fatalf("found %d of %d handlers", len(plan), len(navCases))
	}
	lines, err := runNode(t.Context(), plan)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range lines {
		want := navCases[line.Key].want
		switch {
		case line.Error != "":
			t.Errorf("%s: %s", line.Key, line.Error)
		case len(line.Outcomes) != 1:
			t.Errorf("%s: %d outcomes, want 1", line.Key, len(line.Outcomes))
		case !sameOutcome(line.Outcomes[0], want) || !slices.Equal(line.Outcomes[0].Navigations, want.Navigations):
			t.Errorf("%s:\n got %v\nwant %v", line.Key, line.Outcomes[0], want)
		}
	}
}
