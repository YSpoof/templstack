package blocks_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"net/http/httptest"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
)

// formAddresses are the addresses the Forms case renders at: a form's
// action is the page's.
var formAddresses = []string{"/", "/a/b?x=1&_form=old&y=%20", "/a%7Cb/%C3%A9?q", "//evil.example/x"}

// TestFormBlocksCoherence renders the Forms case at each address on the
// server and its block in the browser at the same address, with the
// form's descriptor the page's table carries, and compares the markup.
func TestFormBlocksCoherence(t *testing.T) {
	d, err := json.Marshal(map[string]any{"d": []any{render.DescribeForm("blocks.signup").Wire()}}, json.FormatNilSliceAsNull(true))
	if err != nil {
		t.Fatal(err)
	}
	var plan []region
	for _, address := range formAddresses {
		for i, key := range []string{"k", `a "b" & é`, "x/y?z"} {
			rc := &render.Context{Request: httptest.NewRequest("GET", "http://localhost"+address, nil)}
			ctx := render.With(context.Background(), rc)
			var b bytes.Buffer
			if err := view.Forms(key, i).Render(ctx, &b); err != nil {
				t.Fatal(err)
			}
			for _, r := range regions(t, "Forms", b.String(), rc.Token()) {
				r.Table, r.Location = string(d), address
				plan = append(plan, r)
			}
		}
	}
	results := runNode(t, plan)
	for i, r := range plan {
		switch got := results[i]; {
		case got.Error != "":
			t.Errorf("%s: the block failed in the browser: %s", r.Location, got.Error)
		case normalized(got.HTML) != normalized(r.Body):
			t.Errorf("%s:\nserver  %q\nbrowser %q", r.Location, normalized(r.Body), normalized(got.HTML))
		}
	}
	t.Logf("%d blocks compared", len(plan))
}
