package blocks_test

import (
	"encoding/json/v2"
	"fmt"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
)

// handleCases adds the cases of components that read handles of their
// packages (cases_handles.templ) and of attributes passed on
// (cases_attrargs.templ) to c.
func handleCases(c map[string][]templ.Component) {
	for i, s := range texts {
		c["FormHandles"] = append(c["FormHandles"], view.FormHandles(s), view.HandleChildren(view.Profile{Name: s, Age: i}))
		c["AttrArgs"] = append(c["AttrArgs"], view.AttrArgs(s))
	}
}

// TestFormHandleBlocksCoherence renders HandleForms, whose components read
// the form Signups and the procedure Rename of their package as hidden
// handles, alone and as children, on the server and its blocks in the
// browser, with the form's descriptor the page's table carries, and
// compares the markup and the signals of its markers.
func TestFormHandleBlocksCoherence(t *testing.T) {
	d, err := json.Marshal(map[string]any{"d": []any{render.DescribeForm("blocks.signup").Wire()}}, json.FormatNilSliceAsNull(true))
	if err != nil {
		t.Fatal(err)
	}
	var plan []region
	for _, s := range texts {
		plan = append(plan, regionsAt(t, "HandleForms", view.HandleForms(s), "/", string(d))...)
	}
	if len(plan) == 0 {
		t.Fatal("no block")
	}
	results := runNode(t, plan)
	for i, r := range plan {
		sameAsServer(t, fmt.Sprintf("block %s", r.Ref), r, results[i], true)
	}
	t.Logf("%d blocks compared", len(plan))
}
