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

// TestHelperPathsCoherence renders the HelperPaths case, whose generic
// field helpers take their paths from their callers, at each address of
// formAddresses on the server and its block in the browser, and compares
// the markup.
func TestHelperPathsCoherence(t *testing.T) {
	d, err := json.Marshal(map[string]any{"d": []any{render.DescribeForm("blocks.signup").Wire()}}, json.FormatNilSliceAsNull(true))
	if err != nil {
		t.Fatal(err)
	}
	var plan []region
	for _, address := range formAddresses {
		for _, rows := range []int{0, 2} {
			rc := &render.Context{Request: httptest.NewRequest("GET", "http://localhost"+address, nil)}
			ctx := render.With(context.Background(), rc)
			var b bytes.Buffer
			if err := view.HelperPaths(rows).Render(ctx, &b); err != nil {
				t.Fatal(err)
			}
			found := regions(t, "HelperPaths", b.String(), rc.Token())
			if len(found) == 0 {
				t.Fatalf("no block in %s", b.String())
			}
			for _, r := range found {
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
