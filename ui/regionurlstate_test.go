package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// urlHandler serves, at any address, page in a layout that holds part
// before the page region, for the visitor named visitor ("" for none).
func urlHandler(visitor string, part, page templ.Component) http.Handler {
	return Page(func(r *http.Request) templ.Component {
		if visitor != "" {
			SnapshotVisitor(r.Context(), visitor)
		}
		return bareLayout(part, page)
	})
}

// urlFrame returns the frame digest of urlHandler's page at query.
func urlFrame(t *testing.T, visitor, query string, part, page templ.Component) string {
	t.Helper()
	return urlFrameOf(t, "", visitor, query, part, page)
}

// urlFrameOf is urlFrame for a request with the cookie user, the visitor
// as an application with a cookie of its own knows them.
func urlFrameOf(t *testing.T, user, visitor, query string, part, page templ.Component) string {
	t.Helper()
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/x"+query, nil)
	r.AddCookie(&http.Cookie{Name: "user", Value: user})
	urlHandler(visitor, part, page).ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: %d %s", query, rec.Code, rec.Body)
	}
	digest := frameOf(rec.Body.String())
	if digest == "" {
		t.Fatalf("%s: no frame", query)
	}
	return digest
}

// queryPart is a layout's part that declares ?q= and shows it by show.
func queryPart(show func(ctx context.Context, w io.Writer, q rx.Signal[string]) error) templ.Component {
	return part(func(ctx context.Context, w io.Writer) error { return show(ctx, w, rx.Query(ctx, "q", "")) })
}

// queryText is queryPart with a reactive text of q.
var queryText = queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
	return ref.TextRef("0000000a.5", q.Get(), q).Render(ctx, w)
})

// urlHandle is ?q= for a layout and its pages.
var urlHandle = rx.NewQueryState("q", "")

// opened writes <name ATTRS>, which the caller closes.
func opened(ctx context.Context, w io.Writer, name string, attrs templ.Attributer) error {
	var b strings.Builder
	if err := element(ctx, &b, name, attrs); err != nil {
		return err
	}
	_, err := io.WriteString(w, strings.TrimSuffix(b.String(), "</"+name+">"))
	return err
}

// urlForms show the URL state of ?q= (and the flag ?on) beside other, a
// value that is not URL state, in each form the frame cuts.
var urlForms = map[string]func(other string) templ.Component{
	"text": func(other string) templ.Component {
		return queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
			if err := ref.TextRef("0000000a.5", q.Get(), q).Render(ctx, w); err != nil {
				return err
			}
			_, err := io.WriteString(w, other)
			return err
		})
	},
	"text beside a capture": func(other string) templ.Component {
		return queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
			return ref.TextRef("0000000a.5", q.Get()+other, q, other).Render(ctx, w)
		})
	},
	"text of another expression": func(other string) templ.Component {
		index := map[string]string{"x": "0000000a.5", "y": "0000000a.6"}[other]
		return queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
			return ref.TextRef(index, q.Get(), q).Render(ctx, w)
		})
	},
	"attribute": func(other string) templ.Component {
		return queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
			return element(ctx, w, "meter", ref.Group(ref.AttrRef(ctx, "data-at", "0000000a.6", q.Get(), q), ref.StaticAttr("title", other)))
		})
	},
	"class toggle": func(other string) templ.Component {
		return queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
			return element(ctx, w, "p", ref.ClassRef(ctx, other, ref.Toggle("late", "0000000a.7", q.Get() == "b", q)))
		})
	},
	"style value": func(other string) templ.Component {
		return queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
			return element(ctx, w, "p", ref.StyleRef(ctx, "", ref.Prop("color", "0000000a.8", q.Get(), q), ref.Prop("width", "", other)))
		})
	},
	"input value": func(other string) templ.Component {
		return queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
			return element(ctx, w, "input", ref.Group(ref.BindRef(ctx, q), ref.StaticAttr("name", other)))
		})
	},
	"checkbox checked": func(other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			on := rx.QueryFlag(ctx, "on")
			return element(ctx, w, "input", ref.Group(ref.BindRef(ctx, on), ref.StaticAttr("name", other)))
		})
	},
	"derived": func(other string) templ.Component {
		return queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
			label := ref.DerivedRef(ctx, "0000000a.10", q.Get()+"!", q)
			return ref.TextRef("0000000a.5", label.Get()+other, label, other).Render(ctx, w)
		})
	},
	"a handle's": func(other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			q := urlHandle.Use(ctx)
			return ref.TextRef("0000000a.5", q.Get()+other, q, other).Render(ctx, w)
		})
	},
}

// URL state leaves the frame where the browser follows it, for a page that
// names its visitor and for one that does not: two addresses that differ
// in the key alone share the frame digest, and anything else beside it
// still counts.
func TestFrameDigestLeavesURLStateOut(t *testing.T) {
	for name, form := range urlForms {
		for _, visitor := range []string{"", "v1"} {
			digest := func(query, other string) string { return urlFrame(t, visitor, query, form(other), regionPage(0, "")) }
			base := digest("?q=a", "x")
			for _, query := range []string{"?q=b&on", "", "?q=a&q=b"} {
				if digest(query, "x") != base {
					t.Errorf("%s, visitor %q: %q makes the frame differ", name, visitor, query)
				}
			}
			if digest("?q=a", "y") == base {
				t.Errorf("%s, visitor %q: another value leaves the frame as it is", name, visitor)
			}
		}
	}
}

// urlRead is a resource, not live, read with the layout's URL state.
var urlRead = NewResource1("uiRegionTest.urlRead", func(cx *Cx, q string) (string, error) { return "same", nil })

// What still counts of URL state in a layout: a plain Go read, a shard's
// argument, a resource's argument, a bound select's option and a bound
// textarea's text, on which no marker stands. A State or live state the
// server Set counts too (TestFrameDigestCountsASetCapture,
// TestFrameDigestCountsLiveStateSet).
func TestFrameDigestKeepsURLStateReads(t *testing.T) {
	forms := map[string]func(ctx context.Context, w io.Writer, q rx.Signal[string]) error{
		"a plain read's bytes": func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
			_, err := io.WriteString(w, "<p>"+q.Get()+"</p>")
			return err
		},
		"a plain read's capture": func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
			n := q.Get()
			return ref.TextRef("0000000a.5", "same", q, n).Render(ctx, w)
		},
		"a live shard's argument": func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
			return frameSignal.Component(q).Render(ctx, w)
		},
		"a resource's argument": func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
			return ref.TextRef("0000000a.5", urlRead.Get(ref.Consumed(ctx), q.Get()), urlRead, q).Render(ctx, w)
		},
		"a select": func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
			if err := opened(ctx, w, "select", ref.BindContentRef(ctx, q)); err != nil {
				return err
			}
			ref.OpenSelectRef(ctx)
			defer ref.CloseSelectRef(ctx)
			for _, v := range []string{"a", "b"} {
				if err := element(ctx, w, "option", ref.OptionValueRef(ctx, v)); err != nil {
					return err
				}
			}
			_, err := io.WriteString(w, "</select>")
			return err
		},
		"a textarea": func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
			if err := opened(ctx, w, "textarea", ref.BindContentRef(ctx, q)); err != nil {
				return err
			}
			_, err := io.WriteString(w, templ.EscapeString(ref.BoundTextRef(ctx))+"</textarea>")
			return err
		},
	}
	for name, form := range forms {
		for _, visitor := range []string{"", "v1"} {
			if urlFrame(t, visitor, "?q=a", queryPart(form), regionPage(0, "")) == urlFrame(t, visitor, "?q=b", queryPart(form), regionPage(0, "")) {
				t.Errorf("%s, visitor %q: the frames are equal", name, visitor)
			}
		}
	}
}

// The binding of URL state counts whole in the frame: layouts that differ
// in the key, the initial value (one of the visitor's session too) or a
// word of the binding are different frames, also where the value on screen
// is the same.
func TestFrameDigestCountsTheBinding(t *testing.T) {
	shown := func(declare func(ctx context.Context) rx.Signal[string]) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			q := declare(ctx)
			return ref.TextRef("0000000a.5", "same", q).Render(ctx, w)
		})
	}
	flag := func(declare func(ctx context.Context) rx.Signal[bool]) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			on := declare(ctx)
			return ref.TextRef("0000000a.5", "same", on).Render(ctx, w)
		})
	}
	seen := map[string]string{}
	for name, layout := range map[string]templ.Component{
		"q":        shown(func(ctx context.Context) rx.Signal[string] { return rx.Query(ctx, "q", "") }),
		"key":      shown(func(ctx context.Context) rx.Signal[string] { return rx.Query(ctx, "p", "") }),
		"initial":  shown(func(ctx context.Context) rx.Signal[string] { return rx.Query(ctx, "q", "of the session") }),
		"shared":   shown(func(ctx context.Context) rx.Signal[string] { return urlHandle.Use(ctx) }),
		"render":   shown(func(ctx context.Context) rx.Signal[string] { return ref.RenderKey(rx.Query(ctx, "q", "")) }),
		"bool":     flag(func(ctx context.Context) rx.Signal[bool] { return rx.Query(ctx, "q", false) }),
		"flag":     flag(func(ctx context.Context) rx.Signal[bool] { return rx.QueryFlag(ctx, "q") }),
		"a State":  shown(func(ctx context.Context) rx.Signal[string] { return rx.State(ctx, "") }),
		"snapshot": shown(func(ctx context.Context) rx.Signal[string] { return rx.Snapshot(ctx, "q", "") }),
	} {
		digest := urlFrame(t, "", "?z=1", layout, regionPage(0, ""))
		if other, ok := seen[digest]; ok {
			t.Errorf("%s and %s share a frame", name, other)
		}
		seen[digest] = name
	}
}

// URL state is cut for a page of no named visitor; what may be one
// visitor's is not, beside it and in the same marker: live state, a live
// resource, a live shard's content.
func TestFrameDigestURLStateBesideLive(t *testing.T) {
	oldValue, oldContent := cutValue, frameContent
	t.Cleanup(func() { cutValue, frameContent = oldValue, oldContent })
	for name, form := range map[string]func(live string) templ.Component{
		"live state in one marker": func(live string) templ.Component {
			return queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
				pos := rx.LiveState(ctx, live)
				return ref.TextRef("0000000a.5", q.Get()+pos.Get(), q, pos).Render(ctx, w)
			})
		},
		"live state in one block": func(live string) templ.Component {
			return queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
				pos := rx.LiveState(ctx, live)
				if err := ref.BlockOpen(ctx, w, "0000000a.9", q, pos); err != nil {
					return err
				}
				if err := ref.TextRef("0000000a.5", pos.Get(), pos).Render(ctx, w); err != nil {
					return err
				}
				return ref.BlockClose(ctx, w)
			})
		},
		"live state beside it": func(live string) templ.Component { return templ.Join(queryText, livePosition(live)) },
		"a live resource in one marker": func(live string) templ.Component {
			return queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
				cutValue = live
				return ref.TextRef("0000000a.5", q.Get()+liveResCut.Get(ref.Consumed(ctx), "x"), q, liveResCut).Render(ctx, w)
			})
		},
		"a live resource beside it": func(live string) templ.Component {
			return part(func(ctx context.Context, w io.Writer) error {
				cutValue = live
				return templ.Join(queryText, cutForms["text"](liveResCut, "x")).Render(ctx, w)
			})
		},
		"a live shard": func(live string) templ.Component {
			return part(func(ctx context.Context, w io.Writer) error {
				frameContent.text = live
				return templ.Join(queryText, frameLive.Component("arg")).Render(ctx, w)
			})
		},
	} {
		for _, visitor := range []string{"", "v1"} {
			base := urlFrame(t, visitor, "?q=a", form("3"), regionPage(0, ""))
			if urlFrame(t, visitor, "?q=b", form("3"), regionPage(0, "")) != base {
				t.Errorf("%s, visitor %q: the address makes the frame differ", name, visitor)
			}
			if equal := urlFrame(t, visitor, "?q=a", form("7"), regionPage(0, "")) == base; equal != (visitor != "") {
				t.Errorf("%s, visitor %q: the live value leaves the frames equal: %v", name, visitor, equal)
			}
		}
	}
}

// Live state the server Set, before its marker, after it, on one of two
// renders or to what it holds, is live state no more: its value counts whole.
func TestFrameDigestCountsLiveStateSet(t *testing.T) {
	for name, set := range map[string]struct {
		before, after func(s rx.Signal[string])
	}{
		"before its marker": {before: func(s rx.Signal[string]) { s.Set(s.Get() + "!") }},
		"after its marker":  {after: func(s rx.Signal[string]) { s.Set(s.Get() + "!") }},
		"in one of the two": {before: func(s rx.Signal[string]) {
			if s.Get() == "b" {
				s.Set("")
			}
		}},
		"to what it holds": {before: func(s rx.Signal[string]) { s.Set(s.Get()) }},
	} {
		frame := func(value string) string {
			return urlFrame(t, "v1", "", part(func(ctx context.Context, w io.Writer) error {
				s := rx.LiveState(ctx, value)
				if set.before != nil {
					set.before(s)
				}
				err := ref.TextRef("0000000a.5", s.Get(), s).Render(ctx, w)
				if set.after != nil {
					set.after(s)
				}
				return err
			}), regionPage(0, ""))
		}
		if frame("a") == frame("b") {
			t.Errorf("Set %s: the frames are equal", name)
		}
	}
}

// A handle a layout and its page both use: what the page does with its key
// is the region's.
func TestFrameDigestOfASharedHandle(t *testing.T) {
	layout := part(func(ctx context.Context, w io.Writer) error {
		q := urlHandle.Use(ctx)
		return element(ctx, w, "input", ref.BindRef(ctx, q))
	})
	page := part(func(ctx context.Context, w io.Writer) error {
		q := urlHandle.Use(ctx)
		_, err := io.WriteString(w, q.Get()+"!")
		return err
	})
	if a, b := urlFrame(t, "", "?q=a", layout, page), urlFrame(t, "", "?q=b", layout, page); a != b {
		t.Errorf("frames %q %q", a, b)
	}
}

// A snapshot in a layout renders its initial value at every address: its
// frame is stable without a cut, and the initial value counts.
func TestFrameDigestOfASnapshot(t *testing.T) {
	frame := func(query, initial string) string {
		return urlFrame(t, "", query, part(func(ctx context.Context, w io.Writer) error {
			draft := rx.Snapshot(ctx, "draft", initial)
			return ref.TextRef("0000000a.5", draft.Get(), draft).Render(ctx, w)
		}), regionPage(0, ""))
	}
	if base := frame("?draft=a", "x"); frame("?draft=b", "x") != base || frame("?draft=a", "y") == base {
		t.Error("the address makes the frame differ, or the initial value does not")
	}
}

// A navigation in place between two addresses that differ in a layout's
// key swaps the page region: a server navigation's page announces the
// frame on screen, and a view navigation gets the frame document, not the
// page whole. A key the layout reads in plain Go still replaces the body.
func TestNavigationKeepsALayoutOfURLState(t *testing.T) {
	withRouteView(t, viewIndex)
	withPageData(t)
	for name, test := range map[string]struct {
		layout templ.Component
		keeps  bool
	}{
		"followed": {urlForms["input value"]("x"), true},
		"read in plain Go": {queryPart(func(_ context.Context, w io.Writer, q rx.Signal[string]) error {
			_, err := io.WriteString(w, q.Get())
			return err
		}), false},
	} {
		page := urlHandler("", test.layout, regionPage(1, "<p>page</p>"))
		mux := http.NewServeMux()
		mux.Handle("GET /x", page)
		mux.Handle("POST /x", formPost(page))
		h := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			rw, r = install(rw, r)
			mux.ServeHTTP(rw, r)
		})
		_, shown := navigation(h, "/x?q=a", nil)
		if _, next := navigation(h, "/x?q=b", nil); shown == "" || (next == shown) != test.keeps {
			t.Errorf("%s: the server's navigation: frame %q, on screen %q", name, next, shown)
		}
		rw := postView(h, "/x?q=b", `[]`, shown, "", nil)
		if viewed := rw.Header().Get(viewHeader) == "1"; rw.Code != http.StatusOK || viewed != test.keeps {
			t.Errorf("%s: the view navigation: %d, a frame document: %v", name, rw.Code, viewed)
		}
	}
}
