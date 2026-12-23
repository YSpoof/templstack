package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
)

type frameFormInput struct{ Name string }

// The forms a layout of these tests holds: two that post to the page's
// address, and one with an action of its own.
var (
	frameSignOut = NewForm("uiFrameFormTest.signOut", func(*Cx, frameFormInput) error { return nil })
	frameLetter  = NewForm("uiFrameFormTest.letter", func(*Cx, frameFormInput) error { return nil })
	frameFixed   = NewForm("uiFrameFormTest.fixed", func(*Cx, frameFormInput) error { return nil }, Action("/"))
)

// formPart is a layout's part: a form element with attrs, as the generated
// code writes them, around content.
func formPart(attrs func(ctx context.Context) templ.Attributer, content string) templ.Component {
	return part(func(ctx context.Context, w io.Writer) error {
		if err := opened(ctx, w, "form", attrs(ctx)); err != nil {
			return err
		}
		_, err := io.WriteString(w, content+"</form>")
		return err
	})
}

// refOf returns the attributes of form (ref.FormRef).
func refOf(form any) func(ctx context.Context) templ.Attributer {
	return func(ctx context.Context) templ.Attributer { return ref.FormRef(ctx, form) }
}

// changed returns the attributes of form with change made to each: ok is
// false for one left out.
func changed(form any, change func(kv templ.KeyValue[string, any]) (_ templ.KeyValue[string, any], ok bool)) func(ctx context.Context) templ.Attributer {
	return func(ctx context.Context) templ.Attributer {
		var out templ.OrderedAttributes
		for _, kv := range ref.FormRef(ctx, form).Items() {
			if kv, ok := change(kv); ok {
				out = append(out, kv)
			}
		}
		return out
	}
}

// formFrame returns the frame digest of the page at target, for visitor
// ("" for none), with part in its layout, and the page.
func formFrame(t *testing.T, visitor, target string, part templ.Component) (digest, page string) {
	t.Helper()
	rec := httptest.NewRecorder()
	urlHandler(visitor, part, regionPage(0, "")).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	if digest = frameOf(rec.Body.String()); rec.Code != http.StatusOK || digest == "" {
		t.Fatalf("%s: %d, frame %q", target, rec.Code, digest)
	}
	return digest, rec.Body.String()
}

// A layout's form without an action of its own writes the page's address
// into its action, which the browser keeps current: two addresses share
// the frame, for a page that names its visitor and for one that does not.
func TestFrameDigestLeavesAFormsAddressOut(t *testing.T) {
	for name, form := range map[string]templ.Component{
		"a form":         formPart(refOf(frameSignOut), "<button>Out</button>"),
		"an instance":    formPart(refOf(frameSignOut.At("7")), "<button>Out</button>"),
		"one form twice": templ.Join(formPart(refOf(frameSignOut), "a"), formPart(refOf(frameSignOut), "b")),
		"two forms":      templ.Join(formPart(refOf(frameSignOut), "a"), formPart(refOf(frameLetter), "b")),
		"with ui.Action": formPart(refOf(frameFixed), "<button>Save</button>"),
		"a form in a block": part(func(ctx context.Context, w io.Writer) error {
			if err := ref.BlockOpen(ctx, w, "0000000a.9", 1); err != nil {
				return err
			}
			if err := formPart(refOf(frameSignOut), "a").Render(ctx, w); err != nil {
				return err
			}
			return ref.BlockClose(ctx, w)
		}),
	} {
		for _, visitor := range []string{"", "v1"} {
			base, page := formFrame(t, visitor, "/x", form)
			if name != "with ui.Action" && !strings.Contains(page, `action="/x?_form=uiFrameFormTest.signOut`) {
				t.Fatalf("%s: no action of the address in %s", name, page)
			}
			for _, target := range []string{"/y/z", "/x?q=a&b=%22", "/x?_form=old", "//x"} {
				if got, _ := formFrame(t, visitor, target, form); got != base {
					t.Errorf("%s, visitor %q: %s makes the frame differ", name, visitor, target)
				}
			}
		}
	}
}

// Everything else of the form counts: its other attributes, its content,
// its name, its key, and that it has an action.
func TestFrameDigestCountsTheRestOfAForm(t *testing.T) {
	const content = `<input type="hidden" name="Name" value="a">`
	forms := map[string]templ.Component{
		"the form":             formPart(refOf(frameSignOut), content),
		"another hidden value": formPart(refOf(frameSignOut), strings.Replace(content, `"a"`, `"b"`, 1)),
		"another field":        formPart(refOf(frameSignOut), strings.Replace(content, "Name", "Other", 1)),
		"another form":         formPart(refOf(frameLetter), content),
		"an instance":          formPart(refOf(frameSignOut.At("7")), content),
		"another instance":     formPart(refOf(frameSignOut.At("8")), content),
		"with ui.Action":       formPart(refOf(frameFixed), content),
		"another method": formPart(changed(frameSignOut, func(kv templ.KeyValue[string, any]) (templ.KeyValue[string, any], bool) {
			if kv.Key == "method" {
				kv.Value = "get"
			}
			return kv, true
		}), content),
		"no action": formPart(changed(frameSignOut, func(kv templ.KeyValue[string, any]) (templ.KeyValue[string, any], bool) {
			return kv, kv.Key != "action"
		}), content),
	}
	for _, visitor := range []string{"", "v1"} {
		seen := map[string]string{}
		for name, form := range forms {
			digest, _ := formFrame(t, visitor, "/x", form)
			if other, ok := seen[digest]; ok {
				t.Errorf("visitor %q: %s and %s share the frame", visitor, name, other)
			}
			seen[digest] = name
		}
	}
}

// The cut is of the form's own render alone: an action that content writes
// beside it, a copy of its bytes without the render's token included,
// counts.
func TestFrameDigestCountsAWrittenAction(t *testing.T) {
	written := func(action string) templ.Component {
		return templ.Join(formPart(refOf(frameSignOut), ""), text(`<form method="post" action="`+action+`"></form>`))
	}
	a, _ := formFrame(t, "v1", "/x", written("/x?_form=uiFrameFormTest.signOut"))
	b, _ := formFrame(t, "v1", "/x", written("/y?_form=uiFrameFormTest.signOut"))
	if a == b {
		t.Error("the action of a form the layout wrote by hand does not count")
	}
}
