package ref_test

import (
	"context"
	"io"
	"maps"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// count is { s } of an int signal: the reactive text of c.0.
func count(s rx.Signal[int]) templ.Component { return ref.TextRef("c.0", s.Get(), s) }

// card is Card(title string) of the table: its state, then its children.
func card(title string) templ.Component {
	return callee(func(ctx context.Context, w io.Writer, children templ.Component) error {
		n := rx.State(ctx, 2)
		return seq(ctx, w, "<section><h2>"+templ.EscapeString(title)+"</h2>", count(n), children, "</section>")
	})
}

// stateChildren is a children block declaring state v: <i>{ m }</i>.
func stateChildren(v int) templ.ComponentFunc {
	return func(ctx context.Context, w io.Writer) error {
		m := rx.State(ctx, v)
		return seq(ctx, w, "<i>", count(m), "</i>")
	}
}

// icon is Icon(name string), a component made as a value.
func icon(name string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		s := rx.State(ctx, 3)
		return seq(ctx, w, "<i>"+templ.EscapeString(name), count(s), "</i>")
	})
}

// The children cases of browser/testdata/components.json, as templ's
// generated code writes them.
var childrenBodies = map[string]templ.ComponentFunc{
	"Children": func(ctx context.Context, w io.Writer) error {
		a := rx.State(ctx, 1)
		return seq(ctx, w, "<p>", count(a), "</p>", withChildren(card("t"), stateChildren(3)))
	},
	"ChildrenTwice": func(ctx context.Context, w io.Writer) error {
		twice := callee(func(ctx context.Context, w io.Writer, children templ.Component) error {
			for range 2 {
				if err := seq(ctx, w, "<b>", children, "</b>"); err != nil {
					return err
				}
			}
			return nil
		})
		if err := withChildren(twice, stateChildren(4))(ctx, w); err != nil {
			return err
		}
		z := rx.State(ctx, 5)
		return seq(ctx, w, count(z))
	},
	"ChildrenNone": func(ctx context.Context, w io.Writer) error {
		hidden := func(show bool) templ.Component {
			return callee(func(ctx context.Context, w io.Writer, children templ.Component) error {
				if show {
					return seq(ctx, w, children)
				}
				return nil
			})
		}
		if err := withChildren(hidden(false), stateChildren(6))(ctx, w); err != nil {
			return err
		}
		z := rx.State(ctx, 7)
		return seq(ctx, w, count(z))
	},
	"ChildrenNested": func(ctx context.Context, w io.Writer) error {
		outer := callee(func(ctx context.Context, w io.Writer, children templ.Component) error {
			o := rx.State(ctx, 1)
			return seq(ctx, w, "<div>", count(o), children, "</div>")
		})
		inner := callee(func(ctx context.Context, w io.Writer, children templ.Component) error {
			if err := seq(ctx, w, "<b>", children, "</b>"); err != nil {
				return err
			}
			k := rx.State(ctx, 9)
			return seq(ctx, w, count(k))
		})
		return withChildren(outer, func(ctx context.Context, w io.Writer) error {
			return withChildren(inner, stateChildren(8))(ctx, w)
		})(ctx, w)
	},
	"ChildrenForwarded": func(ctx context.Context, w io.Writer) error {
		frame := callee(func(ctx context.Context, w io.Writer, children templ.Component) error {
			return seq(ctx, w, "<div>", children, "</div>")
		})
		panel := callee(func(ctx context.Context, w io.Writer, children templ.Component) error {
			p := rx.State(ctx, 1)
			return seq(ctx, w, count(p), withChildren(frame, func(ctx context.Context, w io.Writer) error {
				return seq(ctx, w, "<em>", children, "</em>")
			}))
		})
		return withChildren(panel, stateChildren(2))(ctx, w)
	},
	"ComponentValue": func(ctx context.Context, w io.Writer) error {
		box := func(ic templ.Component) templ.Component {
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				b := rx.State(ctx, 1)
				return seq(ctx, w, count(b), "<span>", ic, "</span>")
			})
		}
		ic := icon("x")
		z := rx.State(ctx, 2)
		return seq(ctx, w, box(ic), count(z))
	},
	"ChildrenInBlock": func(ctx context.Context, w io.Writer) error {
		a := rx.State(ctx, 1)
		return seq(ctx, w, count(a), block("c.1", withChildren(card("b"), stateChildren(3))))
	},
	"ChildrenInRows": func(ctx context.Context, w io.Writer) error {
		list := rx.State(ctx, []string{"a", "b"})
		return seq(ctx, w, "<ul>", block("c.2", rows(func(ctx context.Context, w io.Writer) error {
			for _, r := range list.Get() {
				err := seq(ctx, w, `<li data-templstack-key="`+templ.EscapeString(r)+`">`, withChildren(card(r), stateChildren(3)), "</li>")
				if err != nil {
					return err
				}
			}
			return nil
		}), list), "</ul>")
	},
}

// Children, component values, refs and derived values render as the server
// writes them, with the same identities (browser/testdata/components.json).
func TestComponentsTwins(t *testing.T) {
	bodies := map[string]templ.ComponentFunc{}
	for _, m := range []map[string]templ.ComponentFunc{childrenBodies, refBodies, derivedBodies} {
		maps.Copy(bodies, m)
	}
	checkTwins(t, "components.json", bodies)
}
