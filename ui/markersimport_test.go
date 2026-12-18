package ui

import (
	"strings"
	"testing"
)

// A module of generated code imports blockMarkers.js only when its code
// writes BindField, BindAt or ConfirmLeave in the browser, after
// formRender.js when it needs both: an application without them never
// loads it.
func TestMarkersImportOnlyWhereUsed(t *testing.T) {
	const line = "import \"./blockMarkers.js\";\n"
	for _, source := range []string{`(b) => b.bindField("field", c0, "Name", "")`, `(b) => b.bindAt("content", c0, 1n, "Note", "lazy")`, `(b) => b.guard("c.0", [c0], "Leave?")`} {
		if builderImports(source) != line {
			t.Errorf("%s: no import of blockMarkers.js", source)
		}
	}
	for _, source := range []string{`(b) => b.bind("value", c0, null, "")`, `(b) => b.on("t", "leave", "c.1", [c0])`, `(c0) => c0.guard(1)`} {
		if builderImports(source) != "" {
			t.Errorf("%s: an import without a call of blockMarkers.js", source)
		}
	}
	both := `(b, c0) => b.formAttrs(c0) + b.guard("c.0", [c0], "x")`
	if got := builderImports(both); got != "import \"./formRender.js\";\n"+line {
		t.Errorf("forms and a guard: %q", got)
	}
	plain := map[string]string{"a": `(b) => b.text("r1", [])`, "g": `(b, c0) => "<form" + b.guard("c.0", [c0], "x") + "></form>"`}
	if got := string(exprsBody([]string{"a"}, plain)); strings.Contains(got, "blockMarkers.js") {
		t.Errorf("a table without these markers imports blockMarkers.js:\n%s", got)
	}
	if got := string(exprsBody([]string{"a", "g"}, plain)); strings.Count(got, line) != 1 {
		t.Errorf("a table with a guard does not import blockMarkers.js once:\n%s", got)
	}
}
