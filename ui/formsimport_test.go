package ui

import (
	"strings"
	"testing"
)

// A module of generated code imports formRender.js only when its code
// writes a form or raw HTML, or calls f.Values or f.At: an application
// without them never loads it.
func TestFormsImportOnlyWhereUsed(t *testing.T) {
	const line = "import \"./formRender.js\";\n"
	plain := map[string]string{"a": `(b) => { let o = ""; o += b.text("r1", []); return o; }`}
	forms := map[string]string{"f": `(b, c0) => { let o = "<form"; o += b.formAttrs(c0); return o + ">"; }`}
	for _, source := range []string{`(b) => b.raw(c0)`, `(c0) => $.formValues(c0, null, "x")`, `(c0) => $.formAt(c0, "k")`, `(b) => b.formField(f, "a", "value", "")`, `(b) => b.errorFor(f, "a", false)`} {
		if builderImports(source) != line {
			t.Errorf("%s: no import of formRender.js", source)
		}
	}
	if got := string(exprsBody([]string{"a"}, plain)); strings.Contains(got, "formRender.js") {
		t.Errorf("a table without forms imports formRender.js:\n%s", got)
	}
	both := map[string]string{"a": plain["a"], "f": forms["f"]}
	if got := string(exprsBody([]string{"a", "f"}, both)); strings.Count(got, line) != 1 || !strings.HasPrefix(got, "import * as $ from \"./expr.js\";\n"+line+"export default {") {
		t.Errorf("a table with a form's attributes does not import formRender.js once:\n%s", got)
	}
	if got := string(exprsBody([]string{"a"}, both)); strings.Contains(got, "formRender.js") {
		t.Errorf("only the tables of keys count:\n%s", got)
	}
}
