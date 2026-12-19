package blocks_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// TestZeroHandleBlocksCoherence renders ZeroHandles, whose shared
// components read the state of handles left at their zero values beside set
// ones: the server writes each zero handle null, in the markers of the
// options component it renders alone and in the block's payload, and the
// browser renders the block with the captures decoded from it, byte for
// byte as the server, with no error (wire.zeroHandles.test.mjs binds such
// markers).
func TestZeroHandleBlocksCoherence(t *testing.T) {
	var plan []region
	for _, s := range texts {
		ctx := ui.NewContext(context.Background())
		var b bytes.Buffer
		if err := view.ZeroHandles(s).Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		page := b.String()
		// busyOptions's marker: the form, Rows unset, Rename, Quote unset.
		if !strings.Contains(page, `[[&#34;blocks.signup&#34;,{}],null,&#34;blocks.rename&#34;,null]`) && !strings.Contains(page, `[["blocks.signup",{}],null,"blocks.rename",null]`) {
			t.Errorf("the options component's marker holds no null for its unset fields:\n%s", page)
		}
		found := regions(t, "ZeroHandles", page, render.From(ctx).Token())
		if len(found) != 1 {
			t.Fatalf("%d blocks in %s", len(found), page)
		}
		if p := string(found[0].Payload); !strings.Contains(p, "null") {
			t.Errorf("the block's payload %s holds no zero handle", p)
		}
		plan = append(plan, found...)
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
