package ui

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// urlUser returns the cookie user of r (urlFrameOf).
func urlUser(r *http.Request) string {
	c, err := r.Cookie("user")
	if err != nil {
		return ""
	}
	return c.Value
}

// urlViewer is a resource that reads who the visitor is.
var urlViewer = NewResource0("uiRegionTest.urlViewer", func(cx *Cx) (string, error) { return urlUser(cx.Request()), nil })

// urlMenus are components a layout's block calls: each shows the visitor
// by a read that is none of the block's captures.
var urlMenus = map[string]templ.Component{
	"a plain resource read": part(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "<b>"+urlViewer.Get(ctx)+"</b>")
		return err
	}),
	"a plain read of the request": part(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "<b>"+urlUser(Request(ctx))+"</b>")
		return err
	}),
	"a State of the request": part(func(ctx context.Context, w io.Writer) error {
		name := rx.State(ctx, urlUser(Request(ctx)))
		return ref.TextRef("0000000a.5", "same", name).Render(ctx, w)
	}),
}

// urlBlock is a layout's block on ?q=, which shows menu while q is "on".
func urlBlock(menu templ.Component) templ.Component {
	return queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
		if err := ref.BlockOpen(ctx, w, "0000000a.9", q); err != nil {
			return err
		}
		if q.Get() == "on" {
			if err := menu.Render(ctx, w); err != nil {
				return err
			}
		}
		return ref.BlockClose(ctx, w)
	})
}

// A block's body is no function of its captures: a component in it reads
// what it likes. URL state among them leaves it in the frame, with the
// States declared in it, for a named visitor's page too: the visitor's tag
// tells two visitors apart, not one visitor's old data from the new (a
// renamed account, a lost role), for which the cookie user stands here.
func TestFrameDigestOfABlockOnURLState(t *testing.T) {
	for name, menu := range urlMenus {
		for _, visitor := range []string{"", "v1"} {
			frame := func(user, query string) string {
				return urlFrameOf(t, user, visitor, query, urlBlock(menu), regionPage(0, ""))
			}
			if frame("ann", "?q=on") == frame("bob", "?q=on") {
				t.Errorf("%s, visitor %q: the data the body shows changed, and the frame did not", name, visitor)
			}
			if frame("ann", "") != frame("bob", "?z=1") {
				t.Errorf("%s, visitor %q: a closed block makes the frame differ", name, visitor)
			}
			if frame("ann", "") == frame("ann", "?q=on") {
				t.Errorf("%s, visitor %q: the body does not count", name, visitor)
			}
		}
	}
}

// Live state among a block's captures cuts its body for a named visitor,
// URL state beside it or not, and the body counts for no named one.
func TestFrameDigestOfABlockOnLiveAndURLState(t *testing.T) {
	block := queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
		pos := rx.LiveState(ctx, "3")
		if err := ref.BlockOpen(ctx, w, "0000000a.9", q, pos); err != nil {
			return err
		}
		if q.Get() == "on" {
			if err := urlMenus["a State of the request"].Render(ctx, w); err != nil {
				return err
			}
		}
		return ref.BlockClose(ctx, w)
	})
	for _, visitor := range []string{"", "v1"} {
		frame := func(query string) string { return urlFrameOf(t, "ann", visitor, query, block, regionPage(0, "")) }
		if equal := frame("") == frame("?q=on"); equal != (visitor != "") {
			t.Errorf("visitor %q: the frames are equal: %v", visitor, equal)
		}
	}
}

// A marker that follows URL state inside a block whose body counts is cut
// as one outside is: two addresses under which the block's own bytes are
// the same share the frame.
func TestFrameDigestOfAMarkerInACountedBlock(t *testing.T) {
	block := queryPart(func(ctx context.Context, w io.Writer, q rx.Signal[string]) error {
		if err := ref.BlockOpen(ctx, w, "0000000a.9", q); err != nil {
			return err
		}
		if q.Get() != "" {
			io.WriteString(w, "<p>")
			if err := ref.TextRef("0000000a.5", q.Get(), q).Render(ctx, w); err != nil {
				return err
			}
			io.WriteString(w, "</p>")
		}
		return ref.BlockClose(ctx, w)
	})
	for _, visitor := range []string{"", "v1"} {
		frame := func(query string) string { return urlFrame(t, visitor, query, block, regionPage(0, "")) }
		if frame("?q=a") != frame("?q=b") || frame("?q=a") == frame("") {
			t.Errorf("visitor %q: the marker's value counts, or the body does not", visitor)
		}
	}
}

// blockShowing writes a block with captures whose body is text.
func blockShowing(ctx context.Context, w io.Writer, text string, captures ...any) error {
	if err := ref.BlockOpen(ctx, w, "0000000a.9", captures...); err != nil {
		return err
	}
	if _, err := io.WriteString(w, "<b>"+templ.EscapeString(text)+"</b>"); err != nil {
		return err
	}
	return ref.BlockClose(ctx, w)
}

// urlSignup is a form whose page shows the submitted name again.
var urlSignup = NewForm("uiRegionTest.signup", func(cx *Cx, in struct{ Name string }) error { return Again(in) })

// The values a form gives back stand in no capture and no table entry the
// frame counts, which hold its errors alone: a span that shows them beside
// a followed value counts while the page shows the form's outcome, and is
// cut on any other page.
func TestFrameDigestCountsAFormsValues(t *testing.T) {
	shows := map[string]func(ctx context.Context, w io.Writer, followed rx.Signal[string]) error{
		"a text": func(ctx context.Context, w io.Writer, followed rx.Signal[string]) error {
			name := ref.FormValues(ctx, urlSignup, struct{ Name string }{}).Name
			return ref.TextRef("0000000a.6", followed.Get()+name, followed, urlSignup).Render(ctx, w)
		},
		"a derived value": func(ctx context.Context, w io.Writer, followed rx.Signal[string]) error {
			name := ref.FormValues(ctx, urlSignup, struct{ Name string }{}).Name
			label := ref.DerivedRef(ctx, "0000000a.10", followed.Get()+name, followed, urlSignup)
			return ref.TextRef("0000000a.6", label.Get(), label).Render(ctx, w)
		},
		"a block": func(ctx context.Context, w io.Writer, followed rx.Signal[string]) error {
			name := ref.FormValues(ctx, urlSignup, struct{ Name string }{}).Name
			return blockShowing(ctx, w, name, followed, urlSignup)
		},
	}
	for form, show := range shows {
		layouts := map[string]templ.Component{
			"live state": part(func(ctx context.Context, w io.Writer) error { return show(ctx, w, rx.LiveState(ctx, "3")) }),
		}
		if form != "a block" { // URL state never leaves a block's body out
			layouts["URL state"] = queryPart(show)
		}
		for name, layout := range layouts {
			page := urlHandler("v1", layout, regionPage(0, ""))
			frame := func(submitted string) string {
				rw := submit(page, "/x?q=a&_form=uiRegionTest.signup", "Name="+submitted, false, nil)
				digest := frameOf(rw.Body.String())
				if rw.Code != http.StatusUnprocessableEntity || digest == "" {
					t.Fatalf("%s, %s: %d, frame %q", form, name, rw.Code, digest)
				}
				return digest
			}
			if frame("ann") == frame("bob") {
				t.Errorf("%s: beside %s the submitted name does not count", form, name)
			}
		}
		if form == "a block" {
			continue
		}
		if urlFrame(t, "", "?q=a", queryPart(show), regionPage(0, "")) != urlFrame(t, "", "?q=b", queryPart(show), regionPage(0, "")) {
			t.Errorf("%s: a form without an outcome keeps the span in the frame", form)
		}
	}
}

// setForms show followed, a value the browser keeps current, together with
// s, a State whose value differs between who's at the span's render from
// the one the table holds, since the server Set it: who starts or ends it.
var setForms = map[string]func(ctx context.Context, w io.Writer, followed rx.Signal[string], who string) error{
	"a text after the Set": func(ctx context.Context, w io.Writer, followed rx.Signal[string], who string) error {
		s, err := shownThenSet(ctx, w, who)
		if err != nil {
			return err
		}
		return ref.TextRef("0000000a.6", followed.Get()+s.Get(), followed, s).Render(ctx, w)
	},
	"an attribute after the Set": func(ctx context.Context, w io.Writer, followed rx.Signal[string], who string) error {
		s, err := shownThenSet(ctx, w, who)
		if err != nil {
			return err
		}
		return element(ctx, w, "p", ref.AttrRef(ctx, "title", "0000000a.6", followed.Get()+s.Get(), followed, s))
	},
	"a style after the Set": func(ctx context.Context, w io.Writer, followed rx.Signal[string], who string) error {
		s, err := shownThenSet(ctx, w, who)
		if err != nil {
			return err
		}
		return element(ctx, w, "p", ref.StyleRef(ctx, "", ref.Prop("color", "0000000a.6", followed.Get()+s.Get(), followed, s)))
	},
	"a class after the Set": func(ctx context.Context, w io.Writer, followed rx.Signal[string], who string) error {
		s, err := shownThenSet(ctx, w, who)
		if err != nil {
			return err
		}
		return element(ctx, w, "p", ref.ClassRef(ctx, "", ref.Toggle("on", "0000000a.6", s.Get() == "ann", followed, s)))
	},
	"a block after the Set": func(ctx context.Context, w io.Writer, followed rx.Signal[string], who string) error {
		s, err := shownThenSet(ctx, w, who)
		if err != nil {
			return err
		}
		return blockShowing(ctx, w, s.Get(), followed, s)
	},
	"a derived value made before the Set": func(ctx context.Context, w io.Writer, followed rx.Signal[string], who string) error {
		s := rx.State(ctx, who)
		label := ref.DerivedRef(ctx, "0000000a.10", followed.Get()+s.Get(), followed, s)
		s.Set("same")
		return ref.TextRef("0000000a.6", label.Get(), label).Render(ctx, w)
	},
	"a text made before the Set": func(ctx context.Context, w io.Writer, followed rx.Signal[string], who string) error {
		s := rx.State(ctx, who)
		text := ref.TextRef("0000000a.6", followed.Get()+s.Get(), followed, s)
		s.Set("same")
		return text.Render(ctx, w)
	},
}

// shownThenSet declares a State, shows it, so that the table holds its
// first value, and Sets it to who.
func shownThenSet(ctx context.Context, w io.Writer, who string) (rx.Signal[string], error) {
	s := rx.State(ctx, "same")
	err := ref.TextRef("0000000a.5", s.Get(), s).Render(ctx, w)
	s.Set(who)
	return s, err
}

// A span is cut only while the frame counts the values it was rendered
// with: a capture the server Set, whose value in the table may be another,
// keeps the span in the frame, beside URL state and beside live state.
func TestFrameDigestCountsASetCapture(t *testing.T) {
	kinds := map[string]func(ctx context.Context) rx.Signal[string]{
		"URL state":  func(ctx context.Context) rx.Signal[string] { return rx.Query(ctx, "q", "") },
		"live state": func(ctx context.Context) rx.Signal[string] { return rx.LiveState(ctx, "a") },
	}
	for kind, declare := range kinds {
		for name, form := range setForms {
			for _, visitor := range []string{"", "v1"} {
				frame := func(who string) string {
					return urlFrame(t, visitor, "?q=a", part(func(ctx context.Context, w io.Writer) error {
						return form(ctx, w, declare(ctx), who)
					}), regionPage(0, ""))
				}
				if frame("ann") == frame("bob") {
					t.Errorf("%s, %s, visitor %q: the frames are equal", kind, name, visitor)
				}
			}
		}
	}
}
