package templgen

import (
	"strings"
	"testing"
)

// The generator ends on components that render each other and on a struct
// that holds itself: the page that renders Ping, which renders Pong, which
// renders Ping, has no view and says why, as the block that renders it;
// the page that reads a resource of the struct stops at the type. (A
// generic type that holds another instantiation of itself without end is
// Go's to refuse: "instantiation cycle".)
func TestHostileShapesEnd(t *testing.T) {
	g := New()
	_, warnings := generateIn(t, g, "testdata/hostile")
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/hostile."
	verdicts := g.Verdicts()
	if got, want := verdicts[pkg+"Rec"].Stop, "calls Ping, which calls itself (at rec.templ:12:3)"; got != want {
		t.Errorf("Rec: stop %q, want %q", got, want)
	}
	if got, want := verdicts[pkg+"Nodes"].Stop, "has an expression the browser cannot run: reading a resource of result type hostile.Node"; !strings.HasPrefix(got, want) {
		t.Errorf("Nodes: stop %q, want one starting %q", got, want)
	}
	if want := "block.templ:7:5: reads state but is rendered once on the server; the browser cannot render it again because its body calls Ping, whose body calls Ping, which calls itself"; len(warnings) != 1 || !strings.HasPrefix(warnings[0], want) {
		t.Errorf("warnings\n%s\nwant one starting\n%s", strings.Join(warnings, "\n"), want)
	}
}
