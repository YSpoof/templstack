package pages_test

import (
	_ "embed"
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/nodetest"
	"github.com/yspoof/templstack/internal/coherence/pages/view"
	"github.com/yspoof/templstack/internal/render"
)

//go:embed opendriver.js
var openDriver string

// TestDerivedOpensOnFirstLoad binds the block of DerivedHidden
// (derivedhidden.templ) as a first load does, then opens it: the derived
// value nothing read before reads Count from the results the server's
// table carries, since the server read it where the Derived is declared,
// and the block's markup is the server's for the page opened.
func TestDerivedOpensOnFirstLoad(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	first := blockOf(t, "/derivedhidden", "")
	plan := []struct {
		Region pageBlock      `json:"region"`
		Steps  [][]pageAction `json:"steps"`
	}{{first, [][]pageAction{{setCapture(0, "true")}}}}
	lines := runSteps(t, plan, moduleValue(t, get(t, view.Handler(), "/_templstack/exprs.js")))
	if len(lines) != 2 {
		t.Fatalf("%d renders for 2: %q", len(lines), lines)
	}
	for i, path := range []string{"/derivedhidden", "/derivedhidden?shown=true"} {
		checkOpened(t, lines[i], blockOf(t, path, first.Token).Body)
	}
}

// TestDerivedOpensOnNavigation renders the view of DerivedHidden as a
// navigation the browser renders does, from the results of the reads its
// module lists, then opens its block: the derived value reads Count from
// those results, and the block's markup is the server's for the page
// opened.
func TestDerivedOpensOnNavigation(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	pages, views, _, exprs := load(t, view.Handler())
	i := slices.IndexFunc(pages, func(p page) bool { return p.Path == "/derivedhidden" })
	if i < 0 {
		t.Fatal("no case page /derivedhidden")
	}
	p := pages[i]
	pageJSON, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	lines, _ := nodetest.Run(t, "const exprs = "+exprs+";\nconst view = "+views[p.File]+";\nconst page = "+string(pageJSON)+";\n"+openDriver)
	checkOpened(t, strings.Join(lines, ""), blockOf(t, "/derivedhidden?shown=true", p.Token).Body)
}

// checkOpened compares line, a driver's { html } or { error }, with want,
// the server's markup of the block.
func checkOpened(t *testing.T, line, want string) {
	t.Helper()
	var got struct {
		HTML  string `json:"html"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal([]byte(line), &got); err != nil || got.Error != "" {
		t.Fatalf("the browser's render failed: %v %s", err, got.Error)
	}
	if normalized(got.HTML) != normalized(want) {
		t.Errorf("\nserver  %q\nbrowser %q", normalized(want), normalized(got.HTML))
	}
}
