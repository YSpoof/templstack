package ui

import (
	"context"
	"io"
	"slices"
	"strconv"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// placedTwice is a layout that declares live state of value live and
// places one component over it twice, as a seek bar in a player bar and
// again in a fullscreen player: both placements write the same markers.
func placedTwice(live string, place func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error) templ.Component {
	return part(func(ctx context.Context, w io.Writer) error {
		pos := rx.LiveState(ctx, live)
		if err := place(ctx, w, pos); err != nil {
			return err
		}
		io.WriteString(w, "<hr>")
		return place(ctx, w, pos)
	})
}

// twiceForms are the placements of placedTwice in each form the frame
// cuts, other a value captured beside the live state.
var twiceForms = map[string]func(other string) func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error{
	"text": func(other string) func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
		return func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
			return ref.TextRef("0000000a.5", pos.Get()+other, pos, other).Render(ctx, w)
		}
	},
	"attribute": func(other string) func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
		return func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
			return element(ctx, w, "input", ref.Group(ref.AttrRef(ctx, "max", "0000000a.6", pos.Get(), pos), ref.StaticAttr("title", other)))
		}
	},
	"bool attribute": func(other string) func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
		return func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
			return element(ctx, w, "button", ref.AttrRef(ctx, "disabled", "0000000a.6", pos.Get() > "5", pos, other))
		}
	},
	"class toggle": func(other string) func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
		return func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
			return element(ctx, w, "p", ref.ClassRef(ctx, "bar", ref.Toggle("late", "0000000a.7", pos.Get() > "5", pos, other)))
		}
	},
	"style value": func(other string) func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
		return func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
			return element(ctx, w, "p", ref.StyleRef(ctx, "", ref.Prop("width", "0000000a.8", pos.Get()+"px", pos), ref.Prop("color", "", other)))
		}
	},
	"Bind value": func(other string) func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
		return func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
			return element(ctx, w, "input", ref.Group(ref.BindRef(ctx, pos), ref.StaticAttr("name", other)))
		}
	},
	"BindGroup": func(other string) func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
		return func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
			return element(ctx, w, "input", ref.Group(ref.BindGroupRef(ctx, pos, "7"), ref.StaticAttr("name", other)))
		}
	},
	"block": func(other string) func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
		return func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
			if err := ref.BlockOpen(ctx, w, "0000000a.9", pos, other); err != nil {
				return err
			}
			n, _ := strconv.Atoi(pos.Get())
			for i := range n {
				if err := ref.TextRef("0000000a.5", pos.Get()+strconv.Itoa(i), pos, i).Render(ctx, w); err != nil {
					return err
				}
			}
			return ref.BlockClose(ctx, w)
		}
	},
}

// Scenario "Placed twice": one component placed twice over one live state
// writes the same marker text twice; the frame leaves out the value of
// both placements, and another capture beside it still counts.
func TestFrameDigestLiveStatePlacedTwice(t *testing.T) {
	for name, form := range twiceForms {
		digest := func(live, other string) string {
			return frameOf(liveStatePage(t, "v1", placedTwice(live, form(other)), regionPage(0, "")))
		}
		base := digest("3", "x")
		if base == "" {
			t.Fatalf("%s: no frame", name)
		}
		if moved := digest("7", "x"); moved != base {
			t.Errorf("%s: the live value makes the frame differ", name)
		}
		if other := digest("3", "y"); other == base {
			t.Errorf("%s: another capture leaves the frame as it is", name)
		}
	}
}

// Scenario "Counts differ": a copy of a marker that no note stands for is
// never cut, and the frame differs: one attribute value spread on two
// elements (one note, two copies), a reactive text placed beside a block
// over the same live state and again in its body, where the block's cut
// notes none. The development parts agree with the digest: they differ
// there, and are equal for a component placed twice.
func TestFrameDigestLiveStateCountsDiffer(t *testing.T) {
	setDev(t, true)
	differs := map[string]func(live string) templ.Component{
		"one attribute spread twice": func(live string) templ.Component {
			return placedTwice(live, func(ctx context.Context, w io.Writer, pos rx.Signal[string]) error {
				value := ref.AttrRef(ctx, "max", "0000000a.6", pos.Get(), pos)
				if err := element(ctx, w, "input", value); err != nil {
					return err
				}
				return element(ctx, w, "meter", value)
			})
		},
		"a copy in a block": func(live string) templ.Component {
			return part(func(ctx context.Context, w io.Writer) error {
				pos := rx.LiveState(ctx, live)
				text := ref.TextRef("0000000a.5", pos.Get(), pos)
				if err := text.Render(ctx, w); err != nil {
					return err
				}
				if err := ref.BlockOpen(ctx, w, "0000000a.9", pos); err != nil {
					return err
				}
				if err := text.Render(ctx, w); err != nil {
					return err
				}
				return ref.BlockClose(ctx, w)
			})
		},
	}
	for name, layout := range differs {
		a, b := liveStatePage(t, "v1", layout("3"), regionPage(0, "")), liveStatePage(t, "v1", layout("7"), regionPage(0, ""))
		if frameOf(a) == "" || frameOf(a) == frameOf(b) || slices.Equal(partsOf(t, a), partsOf(t, b)) {
			t.Errorf("%s: frames %q %q", name, frameOf(a), frameOf(b))
		}
	}
	twice := func(live string) string {
		return liveStatePage(t, "v1", placedTwice(live, twiceForms["attribute"]("x")), regionPage(0, ""))
	}
	if a, b := twice("3"), twice("7"); len(partsOf(t, a)) < 3 || !slices.Equal(partsOf(t, a), partsOf(t, b)) || frameOf(a) != frameOf(b) {
		t.Errorf("placed twice: parts %v %v", partsOf(t, a), partsOf(t, b))
	}
}

// A live bool bound twice, to checkboxes or details elements: the frame
// leaves checked and open out; a bool binding notes one cut of either, as
// it cannot tell which its element writes.
func TestFrameDigestLiveBoolPlacedTwice(t *testing.T) {
	frame := func(on bool, elements ...string) string {
		return frameOf(liveStatePage(t, "v1", part(func(ctx context.Context, w io.Writer) error {
			s := rx.LiveState(ctx, on)
			for _, name := range elements {
				attrs := ref.BindRef(ctx, s)
				if name == "details" {
					attrs = ref.OpenRef(attrs)
				}
				if err := element(ctx, w, name, attrs); err != nil {
					return err
				}
			}
			return nil
		}), regionPage(0, "")))
	}
	for _, elements := range [][]string{{"input", "input"}, {"details", "details"}, {"input", "details"}} {
		if a, b := frame(false, elements...), frame(true, elements...); a == "" || a != b {
			t.Errorf("%v: frames %q %q", elements, a, b)
		}
	}
}
