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
// inside a shard to the shard's content. Its identity is recorded in the
// open block, as a State's, so that the browser's render of the block's
// body keeps it.
func Ref(ctx context.Context) ElementRef {
	rc, id := render.NextID(ctx, "rx.Ref")
	rc.RecordState(id) // for the block around it, if any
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

// FocusFirst moves the keyboard focus to the first element inside the
// element, in document order, that matches selector and can take the focus
// now: not hidden (the hidden attribute, display: none or visibility: hidden
// on it or around it, a closed <details>), not disabled, not inert. Nothing
// happens when none does. It finds what a reactive hidden shows when the
// call runs, which one fixed ref cannot name:
//
//	<menu popover { menu.Attr()... }>...</menu>
//	<button { on.Click(func() { menu.ShowPopover(); menu.FocusFirst("[role=menuitem]") })... }>Open</button>
//
// selector is a constant string that is not empty, the form
// e.TargetMatches takes: `templstack generate` refuses any other. A selector
// the browser cannot parse fails the call (development mode logs it once).
func (r ElementRef) FocusFirst(selector string) {}

// FocusLast is FocusFirst for the last element that matches and can take the
// focus, for the End key and the wrap of ArrowUp.
func (r ElementRef) FocusLast(selector string) {}

// Blur takes the focus away from the element.
func (r ElementRef) Blur() {}

// Select selects the text of a text field.
func (r ElementRef) Select() {}

// ScrollIntoView scrolls the page, and every scrolled box around the
// element, to show it. Without options it scrolls as little as needed;
// options choose where the element ends up on the vertical axis, with one of
// AlignNearest, AlignCenter, AlignStart and AlignEnd, and Smooth scrolls
// smoothly:
//
//	<button { on.Click(func() { current.ScrollIntoView(AlignCenter, Smooth) })... }>Show</button>
//
// The options are written in the call; `templstack generate` refuses an
// option held in a variable, two alignments and Smooth twice. Without Smooth,
// or for a visitor who prefers reduced motion, the CSS scroll-behavior of the
// scrolled boxes decides.
func (r ElementRef) ScrollIntoView(options ...ScrollOption) {}

// ScrollOption is an option of ScrollIntoView. `templstack generate` reads
// an option by the name of its variable, so the values hold nothing.
type ScrollOption struct{}

var (
	// AlignNearest scrolls as little as needed to show the element: the
	// alignment without an option.
	AlignNearest = ScrollOption{}
	// AlignCenter puts the element in the middle of the visible area.
	AlignCenter = ScrollOption{}
	// AlignStart puts the element's top at the top of the visible area.
	AlignStart = ScrollOption{}
	// AlignEnd puts the element's bottom at the bottom of the visible area.
	AlignEnd = ScrollOption{}
	// Smooth scrolls smoothly, whatever CSS scroll-behavior says, unless
	// the visitor prefers reduced motion (the media feature
	// prefers-reduced-motion: reduce, read when the call runs): then the
	// scroll is as without Smooth, so CSS scroll-behavior decides.
	Smooth = ScrollOption{}
)

// ScrollToChild scrolls the element, and only it, so that its child element
// number i, counted from 0 among its element children, stands where the
// options say in the element's visible area, on both axes: without an
// alignment, or with AlignStart, its start edges meet the area's (in a
// right-to-left element, the right edges); AlignCenter centres it, AlignEnd
// meets the end edges, AlignNearest scrolls as little as needed to show it.
// Nothing outside the element scrolls, not the page, not a scrolled box
// around it: a lyrics panel centres its line without moving the page.
// Smooth scrolls smoothly, unless the visitor prefers reduced motion;
// without it the element's CSS scroll-behavior decides. An index out of
// range does nothing:
//
//	<button { on.Click(func() { track.ScrollToChild(at.Get() + 1) })... }>Next</button>
//	<audio { on.TimeUpdate(func() { lyrics.ScrollToChild(line.Get(), AlignCenter, Smooth) })... }>
//
// The options are written in the call, as for ScrollIntoView.
func (r ElementRef) ScrollToChild(i int, options ...ScrollOption) {}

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

// ShowPopoverAt shows an element with the popover attribute beside anchor,
// another reference (often the button that opens it): the browser takes the
// anchor's element as the popover's source, so CSS anchor positioning finds
// it as the popover's implicit anchor (position-anchor: auto, anchor()), and
// the popover comes after it in the focus order. Where the popover stands is
// the stylesheet's:
//
//	<button { opener.Attr()... } { on.Click(func() { menu.ShowPopoverAt(opener) })... }>⋮</button>
//	<menu popover class="beside" { menu.Attr()... }>...</menu>
//
// A browser without the option (before Chrome 133, Firefox 141, Safari
// 18.4) shows the popover unanchored, and so does every browser when anchor
// names no element in the page.
func (r ElementRef) ShowPopoverAt(anchor ElementRef) {}

// HidePopover hides an element with the popover attribute.
func (r ElementRef) HidePopover() {}

// Reset resets a <form> to its initial values.
func (r ElementRef) Reset() {}

// RequestFullscreen shows the element in fullscreen. Browsers want a user
// activation for it, a click or a key, and refuse it otherwise or where the
// page may not go fullscreen (an iframe without allow="fullscreen"); then
// nothing happens, and development mode logs it once. The visitor leaves
// fullscreen with Escape, or the page with ui.ExitFullscreen.
// on.FullscreenChange fires on the element both ways and bubbles to the
// document.
func (r ElementRef) RequestFullscreen() {}

// RequestSubmit submits a <form> as its submit button would: it is
// validated and its submit handlers run.
func (r ElementRef) RequestSubmit() {}
