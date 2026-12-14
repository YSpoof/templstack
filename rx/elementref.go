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
// browser a method does nothing when the element is not in the page or has
// no such method (development mode logs that once). Only the methods below
// reach the element: a handler never holds it.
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

// Attr names the element it is spread on, <dialog { r.Attr()... }>, with the
// attribute data-ts-ref. A ref names one element: a second Attr in the same
// render fails the render.
func (r ElementRef) Attr() templ.Attributer {
	if r.state.placed {
		panic("rx.Ref: ref " + r.state.id.Text() + " is already on an element; a ref names one element, so create one per element")
	}
	r.state.placed = true
	return templ.OrderedAttributes{{Key: "data-ts-ref", Value: r.state.rc.Marker(r.state.id.Text())}}
}

func (r ElementRef) owner() *render.Context { return r.state.rc }

// Focus moves the keyboard focus to the element.
func (r ElementRef) Focus() {}

// Blur takes the focus away from the element.
func (r ElementRef) Blur() {}

// Select selects the text of a text field.
func (r ElementRef) Select() {}

// ScrollIntoView scrolls the page as little as needed to show the element.
func (r ElementRef) ScrollIntoView() {}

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
