package templgen

import (
	"strconv"
	"strings"
	"testing"
)

// TestSwitchForms generates testdata/switchforms: a tagged switch whose tag
// the translator cannot compare (a state itself, declared by the component
// or inside a block, not a capture of the block) stops the block with
// "operator == on T is not supported", where a slice's nil case stops on
// the nil; a switch with an initializer, tagged by the variable it declares
// or by the explicit true that templ accepts for a tagless one, is built:
// the initializer opens a JavaScript block around the switch.
func TestSwitchForms(t *testing.T) {
	g := NewRun()
	files, warnings := generateIn(t, g, "testdata/switchforms")
	const reads = ": reads state but is rendered once on the server; the browser cannot render it again because its body has an expression the browser cannot run: "
	want := []struct{ at, stop string }{
		{"switch.templ:9:9", "nil is not supported in a reactive expression (at switch.templ:10:8)"},
		{"switch.templ:22:9", "operator == on rx.Signal[int] is not supported in a reactive expression (at switch.templ:23:8)"},
		{"switch.templ:33:5", "operator == on rx.Signal[int] is not supported in a reactive expression (at switch.templ:36:9)"},
		{"switch.templ:35:10", "operator == on rx.Signal[int] is not supported in a reactive expression (at switch.templ:36:9)"},
	}
	if len(warnings) != len(want) {
		t.Errorf("%d warnings, want %d:\n%s", len(warnings), len(want), strings.Join(warnings, "\n"))
	}
	for i, w := range want {
		if i < len(warnings) && !strings.Contains(warnings[i], w.at+reads+w.stop+";") {
			t.Errorf("warning %d is\n%s\nwant %s%s%s", i, warnings[i], w.at, reads, w.stop)
		}
	}
	var script string
	for _, m := range registerCall.FindAllStringSubmatch(string(files["switch_templ.go"]), -1) {
		if m[1] != "Script" {
			continue
		}
		text, err := strconv.Unquote(m[3])
		if err != nil {
			t.Fatal(err)
		}
		script += text
	}
	// The initializer's variable is declared before the switch, in a block of
	// its own, and the tag is read from it; the explicit true is the tag.
	const initializer = "let v_h;\n  [v_h] = ((n$1) => { const half = (n) => { return $.div(n, 2n); }; let h = half(n$1.get()); return [h]; })(c0);\n"
	mustContain(t, "script", script, initializer+"  const t1 = ((h) => h)(v_h);\n  if ((t1 === (0n))) {", initializer+"  const t1 = (true);\n  if ((t1 === ((h) => (h < 0n))(v_h)) || (t1 === ((h) => (h > 10n))(v_h))) {")
}
