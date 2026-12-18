package templgen

import (
	"strings"
	"testing"
)

// A read in the children of a component of the package makes the page's
// view navigate through the server (navChildren): the component renders
// them where and as often as it chooses. The same read in ui.Head's
// children is the page's own, rendered once where the call stands
// (headChildren): the view navigates in the browser and its reads list
// it.
func TestReadsInChildren(t *testing.T) {
	g := New()
	if _, _, err := g.Package("testdata/gapsreads"); err != nil {
		t.Fatal(err)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/gapsreads."
	boxed := g.verdicts[pkg+"Boxed"]
	if want := "reads listRows in children, which the component renders where and as often as it chooses (at reads.templ:17:14)"; boxed.Stop != "" || boxed.Navigation != want {
		t.Errorf("Boxed: stop %q, navigation %q, want %q", boxed.Stop, boxed.Navigation, want)
	}
	if reads := g.views[pkg+"Boxed"].reads; reads != "null" {
		t.Errorf("Boxed: reads %q, want null", reads)
	}
	headed := g.verdicts[pkg+"Headed"]
	if headed.Stop != "" || headed.Navigation != "" {
		t.Errorf("Headed: stop %q, navigation %q, want a view that navigates in the browser", headed.Stop, headed.Navigation)
	}
	if reads, want := g.views[pkg+"Headed"].reads, "($q) => {\nreturn [[0, [(\"b\")]]];\n}"; reads != want {
		t.Errorf("Headed: reads %q, want %q", reads, want)
	}
}

// A component value the view cannot make stops it: one returned by a
// function written in Go is a call of it (stopGoComponent, class
// goComponent), rx.If's too; one made otherwise than by a call of a
// template, a conversion, a function literal's call, an element of a
// slice, is "written in Go" (stopComponentGo, class componentValue), also
// when a template made it. A template's call passed on whole builds.
func TestComponentValuesWrittenInGo(t *testing.T) {
	stops, classes := gapStops(t, "testdata/gapsreads")
	const inGo = ", a component written in Go: make it a template, or place it through a shard (at values.templ:"
	want := map[string]struct{ stop, classes string }{
		"GoValue":       {"calls goWidget, a component written in Go (at values.templ:23:9)", "goComponent"},
		"GoRendered":    {"calls goWidget, a component written in Go (at values.templ:30:10)", "goComponent"},
		"Chosen":        {"calls rx.If, a component written in Go (at values.templ:53:9)", "goComponent"},
		"Converted":     {"renders templ.Component(line())" + inGo + "60:9)", "componentValue"},
		"Literal":       {"renders (func() templ.Component literal)()" + inGo + "67:9)", "componentValue"},
		"Indexed":       {"has an expression the browser cannot run: composite literal of type []templ.Component is not supported in a reactive expression (at values.templ:38:14)", "expr,componentValue"},
		"TemplateValue": {"", ""},
	}
	for name, w := range want {
		if stops[name] != w.stop || strings.Join(classes[name], ",") != w.classes {
			t.Errorf("%s: stop %q %v\nwant %q [%s]", name, stops[name], classes[name], w.stop, w.classes)
		}
	}
}
