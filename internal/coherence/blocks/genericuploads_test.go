package blocks_test

import (
	"encoding/json/v2"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
)

// TestGenericUploadsCoherence renders the GenericUploads case, whose upload
// widgets are generic over their form's input, of the case's package and
// of kit, for two forms of different input types, at each address of
// formAddresses on the server and its block in the browser, and compares
// the markup.
func TestGenericUploadsCoherence(t *testing.T) {
	d, err := json.Marshal(map[string]any{"d": []any{render.DescribeForm("blocks.photo").Wire(), render.DescribeForm("blocks.doc").Wire()}}, json.FormatNilSliceAsNull(true))
	if err != nil {
		t.Fatal(err)
	}
	var plan []region
	for _, address := range formAddresses {
		found := regionsAt(t, "GenericUploads", view.GenericUploads(true), address, string(d))
		if len(found) == 0 {
			t.Fatalf("no block at %s", address)
		}
		plan = append(plan, found...)
	}
	results := runNode(t, plan)
	for i, r := range plan {
		sameAsServer(t, r.Location, r, results[i], false)
	}
	t.Logf("%d blocks compared", len(plan))
}
