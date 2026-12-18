package blocks_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"net/http/httptest"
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
		rc := &render.Context{Request: httptest.NewRequest("GET", "http://localhost/", nil)}
		ctx := render.With(context.Background(), rc)
		var b bytes.Buffer
		if err := view.HandleForms(s).Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		for _, r := range regions(t, "HandleForms", b.String(), rc.Token()) {
			r.Table, r.Location = string(d), "/"
			plan = append(plan, r)
		}
	}
	if len(plan) == 0 {
		t.Fatal("no block")
	}
	results := runNode(t, plan)
	for i, r := range plan {
		switch got := results[i]; {
		case got.Error != "":
			t.Errorf("block %s failed in the browser: %s", r.Ref, got.Error)
		case normalized(got.HTML) != normalized(r.Body):
			t.Errorf("block %s:\nserver  %q\nbrowser %q", r.Ref, normalized(r.Body), normalized(got.HTML))
		case !signalsMatch(r.Body, got.Signals):
			t.Errorf("block %s: the signals of its markers: browser %s, server %s", r.Ref, got.Signals, serverSignalsText(r.Body))
		}
	}
	t.Logf("%d blocks compared", len(plan))
}
