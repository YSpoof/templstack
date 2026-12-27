package templgen

import (
	"strings"
	"testing"
)

// A block that calls, with @, what is no declared function stops as one that
// passes a templ.Component, whatever package the callee is of: a function
// variable, a conversion to a component type, a function in a field. The
// generator sees into none of them, of the block's own package or of
// another; a component written in Go as a function keeps its own stop, and
// a template of the other package builds.
func TestBlockCallOfAValue(t *testing.T) {
	const kit = `package kit

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

var Made = func() templ.Component { return templ.NopComponent }

func GoComp() templ.Component { return templ.NopComponent }

type Wrap string

func (w Wrap) Render(ctx context.Context, wr io.Writer) error { return nil }

var Box = struct{ Make func() templ.Component }{Made}

templ Plain() {
	<b>x</b>
}
`
	const page = `package page

import (
	"context"
	"io"

	"github.com/a-h/templ"
	. "github.com/yspoof/templstack/rx"
	kit "KIT"
)

var made = func() templ.Component { return templ.NopComponent }

var _ = kit.GoComp

type wrap string

func (w wrap) Render(ctx context.Context, wr io.Writer) error { return nil }

templ Page() {
	{{ n := State(ctx, 0) }}
	if n.Get() > 0 {
		%s
	}
}
`
	const value, written = "its body passes a templ.Component (at page.templ:23:4)", "its body calls kit.GoComp, a component written in Go (at page.templ:23:4)"
	for name, c := range map[string]struct{ call, stop string }{
		"a function variable of the package":       {"@made()", value},
		"a function variable of another package":   {"@kit.Made()", value},
		"a conversion of the package":              {`@wrap("x")`, value},
		"a conversion of another package":          {`@kit.Wrap("x")`, value},
		"a conversion of templ":                    {"@templ.ComponentFunc(nil)", value},
		"a function in a field, another package":   {"@kit.Box.Make()", value},
		"a component written in Go, as a function": {"@kit.GoComp()", written},
		"a template of another package":            {"@kit.Plain()", ""},
	} {
		t.Run(name, func(t *testing.T) {
			_, pageGo, warnings := generateWarned(t, kit, strings.Replace(page, "%s", c.call, 1))
			built := strings.Contains(pageGo, "BlockOpen(")
			switch {
			case c.stop == "" && (len(warnings) > 0 || !built):
				t.Errorf("%s does not build: %v", c.call, warnings)
			case c.stop != "" && (built || len(warnings) != 1 || !strings.Contains(warnings[0], c.stop)):
				t.Errorf("%s: built %v, warnings %v, want one that says %q", c.call, built, warnings, c.stop)
			}
		})
	}
}
