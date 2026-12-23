package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// liveStatePage serves a page whose layout holds part before the page
// region and page in it, for the visitor named visitor ("" for none), and
// returns the page.
func liveStatePage(t testing.TB, visitor string, part, page templ.Component) string {
	t.Helper()
	rec := httptest.NewRecorder()
	Page(func(r *http.Request) templ.Component {
		if visitor != "" {
			SnapshotVisitor(r.Context(), visitor)
		}
		return bareLayout(part, page)
	}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost/x", nil)) // a host development mode serves
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	return rec.Body.String()
}

// bareLayout is a document that holds part, then the page region with page.
func bareLayout(part, page templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		io.WriteString(w, `<!DOCTYPE html><html><head>`)
		if err := Scripts().Render(ctx, w); err != nil {
			return err
		}
		io.WriteString(w, `</head><body>`)
		if err := part.Render(ctx, w); err != nil {
			return err
		}
		if err := PageRegion(page).Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, `</body></html>`)
		return err
	})
}

// element writes <name ATTRS></name>, its attributes as a template's spread
// writes them.
func element(ctx context.Context, w io.Writer, name string, attrs templ.Attributer) error {
	io.WriteString(w, "<"+name)
	if err := templruntime.RenderAttributes(ctx, w, io.Discard, name, attrs); err != nil {
		return err
	}
	_, err := io.WriteString(w, "></"+name+">")
	return err
}

// part makes a component of a function of the render's context.
func part(f func(ctx context.Context, w io.Writer) error) templ.Component {
	return templ.ComponentFunc(f)
}

// liveForms are layouts that show a live state of value live, and other,
// a value the expression or block captures beside it (a plain value, a
// role flag), in each form the frame cuts.
var liveForms = map[string]func(live, other string) templ.Component{
	"text": func(live, other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			pos := rx.LiveState(ctx, live)
			return ref.TextRef("0000000a.5", pos.Get()+other, pos, other).Render(ctx, w)
		})
	},
	"text beside a State": func(live, other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			pos, role := rx.LiveState(ctx, live), rx.State(ctx, other)
			return ref.TextRef("0000000a.5", pos.Get()+role.Get(), pos, role).Render(ctx, w)
		})
	},
	"attribute": func(live, other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			pos := rx.LiveState(ctx, live)
			return element(ctx, w, "meter", ref.Group(ref.AttrRef(ctx, "data-at", "0000000a.6", pos.Get(), pos), ref.StaticAttr("title", other)))
		})
	},
	"bool attribute": func(live, other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			pos := rx.LiveState(ctx, live)
			return element(ctx, w, "button", ref.AttrRef(ctx, "disabled", "0000000a.6", pos.Get() > "5", pos, other))
		})
	},
	"class toggle": func(live, other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			pos := rx.LiveState(ctx, live)
			return element(ctx, w, "p", ref.ClassRef(ctx, "bar", ref.Toggle("late", "0000000a.7", pos.Get() > "5", pos), ref.Toggle(other, "0000000a.7", true, pos)))
		})
	},
	"class toggle alone": func(live, other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			pos := rx.LiveState(ctx, live)
			return element(ctx, w, "p", ref.ClassRef(ctx, "", ref.Toggle("late", "0000000a.7", pos.Get() > "5", pos, other)))
		})
	},
	"style value": func(live, other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			pos := rx.LiveState(ctx, live)
			return element(ctx, w, "p", ref.StyleRef(ctx, "display:block", ref.Prop("width", "0000000a.8", pos.Get()+"px", pos), ref.Prop("color", "", other)))
		})
	},
	"Bind value": func(live, other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			pos := rx.LiveState(ctx, live)
			return element(ctx, w, "input", ref.Group(ref.BindRef(ctx, pos), ref.StaticAttr("name", other)))
		})
	},
	"Bind checked": func(live, other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			on := rx.LiveState(ctx, live > "5")
			return element(ctx, w, "input", ref.Group(ref.BindRef(ctx, on), ref.StaticAttr("name", other)))
		})
	},
	"details open": func(live, other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			on := rx.LiveState(ctx, live > "5")
			return element(ctx, w, "details", ref.Group(ref.OpenRef(ref.BindRef(ctx, on)), ref.StaticAttr("name", other)))
		})
	},
	"BindGroup": func(live, other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			pick := rx.LiveState(ctx, live)
			return element(ctx, w, "input", ref.BindGroupRef(ctx, pick, other))
		})
	},
	"block with rows": func(live, other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			pos := rx.LiveState(ctx, live)
			if err := ref.BlockOpen(ctx, w, "0000000a.9", pos, other); err != nil {
				return err
			}
			n, _ := strconv.Atoi(pos.Get())
			for i := range n {
				row := rx.State(ctx, i) // a row's state: the browser makes it anew
				if err := ref.TextRef("0000000a.5", strconv.Itoa(row.Get())+other, row, other).Render(ctx, w); err != nil {
					return err
				}
				// A cut inside the block's cut (region.go cutSpans).
				if err := ref.TextRef("0000000a.5", pos.Get()+strconv.Itoa(i), pos, i).Render(ctx, w); err != nil {
					return err
				}
			}
			return ref.BlockClose(ctx, w)
		})
	},
	"derived of a derived": func(live, other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			pos := rx.LiveState(ctx, live)
			twice := ref.DerivedRef(ctx, "0000000a.10", pos.Get()+pos.Get(), pos)
			label := ref.DerivedRef(ctx, "0000000a.11", twice.Get()+"!", twice)
			return ref.TextRef("0000000a.5", label.Get()+other, label, other).Render(ctx, w)
		})
	},
}

// Scenario "Live state leaves the frame where the browser follows it": for
// each form, two renders that differ only in the live state's value share
// the frame digest; two that differ in another capture beside it do not.
func TestFrameDigestLeavesLiveStateOut(t *testing.T) {
	for name, form := range liveForms {
		digest := func(live, other string) string {
			return frameOf(liveStatePage(t, "v1", form(live, other), regionPage(0, "")))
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

// Scenario "What still makes the frame differ": live state read where the
// browser does not follow it, a State's value, the markup around, a shard
// taking it as its argument; live state of the page leaves the frame as it
// is.
func TestFrameDigestKeepsStaticLiveReads(t *testing.T) {
	differs := map[string]func(live string) templ.Component{
		"written as plain text": func(live string) templ.Component {
			return part(func(ctx context.Context, w io.Writer) error {
				pos := rx.LiveState(ctx, live)
				_, err := io.WriteString(w, "<p>"+pos.Get()+"</p>")
				return err
			})
		},
		"a State": func(live string) templ.Component {
			return part(func(ctx context.Context, w io.Writer) error {
				pos := rx.State(ctx, live)
				return ref.TextRef("0000000a.5", pos.Get(), pos).Render(ctx, w)
			})
		},
		"a shard's argument": func(live string) templ.Component {
			return part(func(ctx context.Context, w io.Writer) error {
				return frameSignal.Component(rx.LiveState(ctx, live)).Render(ctx, w)
			})
		},
		"a derived value not rewritten": func(live string) templ.Component {
			return part(func(ctx context.Context, w io.Writer) error {
				pos := rx.LiveState(ctx, live)
				d := rx.Derived(ctx, pos.Get()+"!")
				return ref.TextRef("0000000a.5", d.Get(), d).Render(ctx, w)
			})
		},
		"the markup around": func(live string) templ.Component {
			return part(func(ctx context.Context, w io.Writer) error {
				if live == "7" {
					io.WriteString(w, "<hr>")
				}
				pos := rx.LiveState(ctx, "3")
				return ref.TextRef("0000000a.5", pos.Get(), pos).Render(ctx, w)
			})
		},
	}
	for name, form := range differs {
		if a, b := frameOf(liveStatePage(t, "v1", form("3"), regionPage(0, ""))), frameOf(liveStatePage(t, "v1", form("7"), regionPage(0, ""))); a == "" || a == b {
			t.Errorf("%s: frames %q %q", name, a, b)
		}
	}

	inPage := func(live string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			pos := rx.LiveState(ctx, live)
			return ref.TextRef("0000000a.5", pos.Get(), pos).Render(ctx, w)
		})
	}
	a, b := liveStatePage(t, "v1", text(""), inPage("3")), liveStatePage(t, "v1", text(""), inPage("7"))
	if frameOf(a) == "" || frameOf(a) != frameOf(b) {
		t.Errorf("live state of the page: frames %q %q", frameOf(a), frameOf(b))
	}

	// Two visitors: the digest is the same, the visitor's tag tells them
	// apart (the runtime replaces the body).
	one, two := liveStatePage(t, "v1", liveForms["text"]("3", "x"), regionPage(0, "")), liveStatePage(t, "v2", liveForms["text"]("7", "x"), regionPage(0, ""))
	if frameOf(one) != frameOf(two) || visitorAttr.FindString(one) == visitorAttr.FindString(two) {
		t.Errorf("two visitors: frames %q %q, tags %q %q", frameOf(one), frameOf(two), visitorAttr.FindString(one), visitorAttr.FindString(two))
	}
}

// liveInShard is the value frameLiveInShard's live state starts from.
var liveInShard = "3"

// frameLiveInShard is a layout's shard, not live, whose content declares
// live state of the value liveInShard gives and shows it in a reactive
// text.
var frameLiveInShard = NewShard0("uiFrameTest.liveInShard", func() templ.Component {
	return part(func(ctx context.Context, w io.Writer) error {
		pos := rx.LiveState(ctx, liveInShard)
		return ref.TextRef("0000000a.3", pos.Get(), pos).Render(ctx, w)
	})
})

// Finding G5 of the live-frames audit: live state declared inside a shard
// is State: in a layout's shard that is not live, its value counts in the
// frame, as the shard's content is the server's.
func TestLiveStateInAShardIsState(t *testing.T) {
	t.Cleanup(func() { liveInShard = "3" })
	frame := func(live string) string {
		liveInShard = live
		return frameOf(liveStatePage(t, "v1", frameLiveInShard.Component(), regionPage(0, "")))
	}
	if a, b := frame("3"), frame("7"); a == "" || a == b {
		t.Errorf("frames %q %q", a, b)
	}
}
