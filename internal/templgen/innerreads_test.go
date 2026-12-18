package templgen

import "testing"

// A page that renders a component whose read only rendering finds
// navigates through the server, and -explain says why: the component's
// reason (navRow, navChildren, navFunction, navOperand), or the variadic
// parameter the read uses (navVariadic).
func TestComponentReadsOnlyRenderingFinds(t *testing.T) {
	g := New()
	if _, _, err := g.Package("testdata/innerreads"); err != nil {
		t.Fatal(err)
	}
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/innerreads."
	for page, want := range map[string]string{
		"Row":      "renders rowCard, which reads listRows in a row (at reads.templ:15:8)",
		"Children": "renders childrenCard, which reads listRows in children, which the component renders where and as often as it chooses (at reads.templ:22:8)",
		"Function": "renders funcCard, which reads listRows in a function literal, which rendering may call (at reads.templ:28:44)",
		"Operand":  "renders operandCard, which reads listRows in the second operand of && or ||, which may not run (at reads.templ:34:28)",
		"Variadic": "reads listRows with the variadic parameter of tags, whose arguments the browser cannot list (at reads.templ:64:3)",
	} {
		v := g.verdicts[pkg+page]
		if v.Stop != "" || v.Navigation != want {
			t.Errorf("%s: stop %q, navigation %q\nwant %q", page, v.Stop, v.Navigation, want)
		}
		if reads := g.views[pkg+page].reads; reads != "null" {
			t.Errorf("%s: reads %q, want null", page, reads)
		}
	}
}
