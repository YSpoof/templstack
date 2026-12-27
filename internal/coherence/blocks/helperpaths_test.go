package blocks_test

import (
	"encoding/json/v2"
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
			found := regionsAt(t, "HelperPaths", view.HelperPaths(rows), address, string(d))
			if len(found) == 0 {
				t.Fatalf("no block at %s with %d rows", address, rows)
			}
			plan = append(plan, found...)
		}
	}
	results := runNode(t, plan)
	for i, r := range plan {
		sameAsServer(t, r.Location, r, results[i], false)
	}
	t.Logf("%d blocks compared", len(plan))
}
