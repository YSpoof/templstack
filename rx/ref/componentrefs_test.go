package ref_test

import (
	"context"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// field is Field(): <input { f.Attr()... }/> of a ref of its own.
func field() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		f := rx.Ref(ctx)
		return seq(ctx, w, "<input", spread{"input", f.Attr()}, ">")
	})
}

// The ref cases of browser/testdata/components.json, as templ's generated
// code writes them.
var refBodies = map[string]templ.ComponentFunc{
	"Refs": func(ctx context.Context, w io.Writer) error {
		r := rx.Ref(ctx)
		n := rx.State(ctx, 1)
		return seq(ctx, w, "<dialog", spread{"dialog", r.Attr()}, ">", count(n), "</dialog><button",
			spread{"button", ref.OnRef(ctx, "click", "c.3", func() {}, r)}, ">Open</button>")
	},
	"RefInComponent": func(ctx context.Context, w io.Writer) error {
		if err := seq(ctx, w, field(), field()); err != nil {
			return err
		}
		n := rx.State(ctx, 1)
		return seq(ctx, w, count(n))
	},
	"RefInChildren": func(ctx context.Context, w io.Writer) error {
		return withChildren(card("t"), func(ctx context.Context, w io.Writer) error {
			r := rx.Ref(ctx)
			return seq(ctx, w, "<i", spread{"i", r.Attr()}, "></i>")
		})(ctx, w)
	},
	"RefInBlock": func(ctx context.Context, w io.Writer) error {
		return block("c.4", func(ctx context.Context, w io.Writer) error {
			r := rx.Ref(ctx)
			s := rx.State(ctx, 4)
			return seq(ctx, w, "<p", spread{"p", r.Attr()}, ">", count(s), "</p>")
		})(ctx, w)
	},
	"RefRows": func(ctx context.Context, w io.Writer) error {
		list := rx.State(ctx, []string{"a", "b"})
		return seq(ctx, w, "<ul>", block("c.5", rows(func(ctx context.Context, w io.Writer) error {
			for _, r := range list.Get() {
				x := rx.Ref(ctx)
				if err := seq(ctx, w, `<li data-templstack-key="`+templ.EscapeString(r)+`"><b`, spread{"b", x.Attr()}, ">"+templ.EscapeString(r)+"</b></li>"); err != nil {
					return err
				}
			}
			return nil
		}), list), "</ul>")
	},
}

// The derived cases of browser/testdata/components.json, as templ's
// generated code writes them once the generator rewrote Derived.
var derivedBodies = map[string]templ.ComponentFunc{
	"Derived": func(ctx context.Context, w io.Writer) error {
		n := rx.State(ctx, 3)
		d := ref.DerivedRef(ctx, "c.6", n.Get()*2, n)
		m := rx.State(ctx, 1)
		return seq(ctx, w, "<p>", ref.TextRef("c.0", d.Get(), d), " ", count(m), "</p>")
	},
	"DerivedInBlock": func(ctx context.Context, w io.Writer) error {
		n := rx.State(ctx, 3)
		return block("c.7", func(ctx context.Context, w io.Writer) error {
			d := ref.DerivedRef(ctx, "c.8", n.Get()+1, n)
			s := rx.State(ctx, 5)
			return seq(ctx, w, "<p>", ref.TextRef("c.0", d.Get(), d), count(s), "</p>")
		}, n)(ctx, w)
	},
}
