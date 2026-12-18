package templgen

import (
	"strings"
	"testing"
)

// A statement the browser cannot run is classed by its stop, stmt: a call
// for its effect and two values from one expression; an assignment whose
// expression reads ctx is ctxRead, by the ctx rule.
func TestStatementStopClasses(t *testing.T) {
	g := NewRun()
	g.CollectStops()
	if _, _, err := g.Package("testdata/stopclasses"); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range g.Stops("github.com/yspoof/templstack/internal/templgen/testdata/stopclasses.Home") {
		text, _, _ := strings.Cut(s.Text, ":")
		got = append(got, s.Class+" "+text+" "+strings.SplitN(s.Text, ": ", 3)[1])
	}
	want := []string{
		"stmt has a {{ }} statement the browser cannot run calls touch for its effect",
		"stmt has a {{ }} statement the browser cannot run a, b := two() takes two values from one expression, which a template cannot",
		"ctxRead one(ctx) reads the request through ctx a universal template reads data only through resources; call a resource and pass what it returns, or mark the component //templstack:server",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
