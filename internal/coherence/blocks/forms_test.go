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

// formAddresses are the addresses the Forms case renders at: a form's
// action is the page's.
var formAddresses = []string{"/", "/a/b?x=1&_form=old&y=%20", "/a%7Cb/%C3%A9?q", "//evil.example/x"}

// regionsAt returns the blocks of c, the case name, rendered for a request
// of address, each with table, the page's, and that address.
func regionsAt(t *testing.T, name string, c templ.Component, address, table string) []region {
	t.Helper()
	rc := &render.Context{Request: httptest.NewRequest("GET", "http://localhost"+address, nil)}
	var b bytes.Buffer
	if err := c.Render(render.With(context.Background(), rc), &b); err != nil {
		t.Fatal(err)
	}
	found := regions(t, name, b.String(), rc.Token())
	for i := range found {
		found[i].Table, found[i].Location = table, address
	}
	return found
}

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
			plan = append(plan, regionsAt(t, "Forms", view.Forms(key, i), address, string(d))...)
		}
	}
	results := runNode(t, plan)
	for i, r := range plan {
		sameAsServer(t, r.Location, r, results[i], false)
	}
	t.Logf("%d blocks compared", len(plan))
}
