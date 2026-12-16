package rx

import (
	"context"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// ElementRef names one element of the page, so that a handler or an effect
// function can act on it: focus it, open it as a modal, show it as a
// popover. Create it with Ref, name the element with Attr, and call its
// methods in a handler:
//
//	{{ field := Ref(ctx) }}
//	<input { field.Attr()... }/>
//	<button { on.Click(func() { field.Focus() })... }>Edit</button>
//
// The methods run in the browser only, and do nothing on the server. In the
// browser a method does nothing when the element is not in the page, and
// nothing when the element has no such method (development mode logs that
// once). Only the methods below reach the element: a handler never holds it.
//
// ElementByID returns one that finds its element by its id instead.
type ElementRef struct {
	state *refState
}

type refState struct {
	id     render.ID
	rc     *render.Context
	placed bool
}

// Ref returns a new element reference of the render that ctx belongs to:
// {{ dialog := Ref(ctx) }}. Like a signal it belongs to that render, and
// inside a shard to the shard's content.
func Ref(ctx context.Context) ElementRef {
	rc, id := render.NextID(ctx, "rx.Ref")
	return ElementRef{state: &refState{id: id, rc: rc}}
}

// ElementByID returns an element reference that finds its element by its
// DOM id when a method is called, so that a handler can act on an element of
// another shard or render:
//
//	<button id="loadButton">Load</button>
//	<dialog { on.Close(func() { ElementByID("loadButton").Focus() })... }>
//
// id is a constant string of at least one character and no space, and the
// result is used only to call a method at once, in a handler or an effect
// function: the generator refuses anything else. In the browser a method does
// nothing when no element has the id (development mode logs that once per id
// and method); with two, it acts on the first in document order. It does not
// check that the framework rendered that element: strip or prefix the ids of
// user content shown on the page, so it cannot take one over (docs/refs.md).
func ElementByID(id string) ElementRef { return ElementRef{} }

// Attr names the element it is spread on, <dialog { r.Attr()... }>, with the
// attribute data-ts-ref. A ref names one element: a second Attr in the same
// render fails the render.
func (r ElementRef) Attr() templ.Attributer {
	if r.state == nil {
		panic(`rx.ElementByID: an element found by its id has no Attr; write id="..." on it`)
	}
	if r.state.placed {
		panic("rx.Ref: ref " + r.state.id.Text() + " is already on an element; a ref names one element, so create one per element")
	}
	r.state.placed = true
	return templ.OrderedAttributes{{Key: "data-ts-ref", Value: r.state.rc.Marker(r.state.id.Text())}}
}

func (r ElementRef) owner() *render.Context {
	if r.state == nil {
		return nil
	}
	return r.state.rc
}

// Focus moves the keyboard focus to the element.
func (r ElementRef) Focus() {}

// Blur takes the focus away from the element.
func (r ElementRef) Blur() {}

// Select selects the text of a text field.
func (r ElementRef) Select() {}

// ScrollIntoView scrolls the page as little as needed to show the element.
func (r ElementRef) ScrollIntoView() {}

// ScrollToChild scrolls the element, and only it, so that its child element
// number i, counted from 0 among its element children, starts where the
// element's visible area starts, on both axes; in a right-to-left element
// their right edges meet. The page itself does not scroll. Smooth scrolling
// follows the element's CSS scroll-behavior, so a reduced-motion media
// query can turn it off. An index out of range does nothing:
//
//	<button { on.Click(func() { track.ScrollToChild(at.Get() + 1) })... }>Next</button>
func (r ElementRef) ScrollToChild(i int) {}

// Click clicks the element, as a visitor would.
func (r ElementRef) Click() {}

// ShowModal opens a <dialog> as a modal: the rest of the page is inert and
// the focus stays inside.
func (r ElementRef) ShowModal() {}

// Show opens a <dialog> without making it modal.
func (r ElementRef) Show() {}

// Close closes a <dialog>.
func (r ElementRef) Close() {}

// ShowPopover shows an element with the popover attribute.
func (r ElementRef) ShowPopover() {}

// HidePopover hides an element with the popover attribute.
func (r ElementRef) HidePopover() {}

// Reset resets a <form> to its initial values.
func (r ElementRef) Reset() {}

// RequestSubmit submits a <form> as its submit button would: it is
// validated and its submit handlers run.
func (r ElementRef) RequestSubmit() {}
