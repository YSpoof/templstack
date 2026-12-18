package pages_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/pages/view"
	"github.com/yspoof/templstack/internal/render"
)

// The view module of a page whose generated code writes field bindings or
// the leave guard imports blockMarkers.js once; one without them does not.
func TestMarkersModuleLoadsWithItsView(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	h := view.Handler()
	const line = "import \"./blockMarkers.js\";\n"
	for path, want := range map[string]int{"/markers": 1, "/refs": 0, "/blocks": 0} {
		doc := get(t, h, path)
		var file string
		for _, m := range tableRe.FindAllStringSubmatch(doc, -1) {
			var members struct {
				V []jsontext.Value `json:"v"`
			}
			if json.Unmarshal([]byte(m[2]), &members) == nil && len(members.V) == 3 {
				if err := json.Unmarshal(members.V[0], &file); err != nil {
					t.Fatal(err)
				}
			}
		}
		if file == "" {
			t.Fatalf("%s: no view", path)
		}
		module := get(t, h, runtime.FindString(doc)+file)
		if got := strings.Count(module, line); got != want {
			t.Errorf("%s: %d imports of blockMarkers.js, want %d:\n%.300s", path, got, want, module)
		}
		if want == 1 && !strings.Contains(module, "b.bindField(") {
			t.Errorf("%s: the view writes no field binding:\n%.300s", path, module)
		}
	}
	// The markers page's blocks are in the tree's expression table.
	if exprs := get(t, h, "/_templstack/exprs.js"); strings.Count(exprs, line) != 1 {
		t.Errorf("the tree's expression table does not import blockMarkers.js once:\n%.300s", exprs)
	}
}
