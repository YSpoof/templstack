package templgen

import (
	"fmt"
	"strings"
	"testing"
)

// The option of a binding is written in the browser only for rx.Lazy and
// rx.Debounce of a constant, which the generator reads: a function that
// returns an option or a variable of another package named Lazy stops the
// block, where the browser wrote a debounce of the function's argument or
// "lazy".
func TestBlockBindOptions(t *testing.T) {
	const page = `package p

import (
	"time"

	"github.com/yspoof/templstack/rx"
)

type row struct{ Name string }

func pick(n int) rx.BindOption { return rx.Lazy }

var Lazy = rx.Debounce(300 * time.Millisecond)

templ Page() {
	{{ n := rx.State(ctx, 0) }}
	{{ s := rx.State(ctx, "") }}
	{{ f := rx.State(ctx, row{}) }}
	if n.Get() > 0 || s.Get() == "" || f.Get().Name == "" {
		<input { %s... }/>
	}
}
`
	const stop = "its body uses a binding option the browser cannot write (at options.templ:20:"
	for call, want := range map[string]string{
		"rx.Bind(s, pick(5))":                               "",
		"rx.Bind(s, Lazy)":                                  "",
		`rx.BindField(f, "Name", pick(5))`:                  "",
		"rx.Bind(s)":                                        `, null, \"\")`,
		"rx.Bind(s, rx.Lazy)":                               `, null, \"lazy\")`,
		"rx.Bind(s, rx.Debounce(300*time.Millisecond))":     `, null, \"debounce:300\")`,
		`rx.BindField(f, "Name", rx.Debounce(time.Second))`: `, \"debounce:1000\")`,
	} {
		t.Run(call, func(t *testing.T) {
			_, files, warnings := generateSource(t, "options.templ", fmt.Sprintf(page, call))
			out := string(files["options_templ.go"])
			built := strings.Contains(out, "BlockOpen(")
			switch {
			case want != "" && (len(warnings) > 0 || !strings.Contains(out, want)):
				t.Errorf("warnings %v, want none and %s in:\n%s", warnings, want, out[strings.Index(out, "RegisterScript"):])
			case want == "" && (built || len(warnings) != 1 || !strings.Contains(warnings[0].Error(), stop)):
				t.Errorf("built %v, warnings %v, want one that says %q", built, warnings, stop)
			}
		})
	}
}

// The forms of rx.Lazy and of rx.Debounce of a constant that the generator
// reads build as before, with the same text: through a renamed or a dot
// import of rx, in parentheses, with a constant of the package or of
// another, with a typed constant expression. An option another package
// holds or makes stops the block, though its value is rx.Lazy or an
// rx.Debounce: the generator reads the expression, not the value, and the
// stop is of the class marker.
func TestBlockBindOptionForms(t *testing.T) {
	const kit = `package kit

import (
	"time"

	"github.com/yspoof/templstack/rx"
)

const Delay = 300 * time.Millisecond

var Lazy = rx.Lazy

func Wait(d time.Duration) rx.BindOption { return rx.Debounce(d) }

templ Plain() {
	<b>x</b>
}
`
	const page = `package page

import (
	"time"

	IMPORT
	kit "KIT"
)

var _ = kit.Lazy

const delay = 300 * time.Millisecond

templ Page() {
	{{ n := RX.State(ctx, 0) }}
	{{ s := RX.State(ctx, "") }}
	if n.Get() > 0 || s.Get() == "" {
		<input { CALL... }/>
	}
}
`
	const rxImport = `"github.com/yspoof/templstack/rx"`
	const lazy, debounce = `, null, \"lazy\")`, `, null, \"debounce:300\")`
	const stopText = "uses a binding option the browser cannot write"
	if class := classOf(stopText); class != "marker" {
		t.Errorf("the class of %q is %s, want marker", stopText, class)
	}
	for name, c := range map[string]struct{ imported, qualifier, call, want string }{
		"a renamed import":              {"r " + rxImport, "r.", "r.Bind(s, r.Lazy)", lazy},
		"a dot import":                  {". " + rxImport, "", "Bind(s, Lazy)", lazy},
		"a dot import, Debounce":        {". " + rxImport, "", "Bind(s, Debounce(delay))", debounce},
		"in parentheses":                {rxImport, "rx.", "rx.Bind(s, (rx.Lazy))", lazy},
		"a constant of the package":     {rxImport, "rx.", "rx.Bind(s, rx.Debounce(delay))", debounce},
		"a constant of another package": {rxImport, "rx.", "rx.Bind(s, rx.Debounce(kit.Delay))", debounce},
		"a typed constant expression":   {rxImport, "rx.", "rx.Bind(s, rx.Debounce(time.Duration(300)*time.Millisecond))", debounce},
		"a variable of another package": {rxImport, "rx.", "rx.Bind(s, kit.Lazy)", ""},
		"a function of another package": {rxImport, "rx.", "rx.Bind(s, kit.Wait(300*time.Millisecond))", ""},
	} {
		t.Run(name, func(t *testing.T) {
			src := strings.NewReplacer("IMPORT", c.imported, "RX.", c.qualifier, "CALL", c.call).Replace(page)
			_, pageGo, warnings := generateWarned(t, kit, src)
			built := strings.Contains(pageGo, "BlockOpen(")
			stop := "its body " + stopText + " (at page.templ:18:"
			switch {
			case c.want != "" && (len(warnings) > 0 || !strings.Contains(pageGo, c.want)):
				t.Errorf("warnings %v, want none and %s in:\n%s", warnings, c.want, pageGo[max(0, strings.Index(pageGo, "RegisterScript")):])
			case c.want == "" && (built || len(warnings) != 1 || !strings.Contains(warnings[0], stop)):
				t.Errorf("built %v, warnings %v, want one that says %q", built, warnings, stop)
			}
		})
	}
}
