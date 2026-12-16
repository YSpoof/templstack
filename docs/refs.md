# Element references

Some acts have no state to set: moving the focus, opening a `<dialog>` as a
modal, showing a popover. A reference names an element, and a handler or an
effect function calls one of its methods. The examples come from
`examples/refs` and `internal/templgen/testdata/golden/refs`; the basics of
handlers are in `docs/templates.md`, the rest of reactivity in
`docs/reactivity.md`.

```templ
{{ field := Ref(ctx) }}
{{ dialog := Ref(ctx) }}
{{ open := State(ctx, false) }}
<input { field.Attr()... }/>
<button { on.Click(func() { field.Focus(); field.Select() })... }>Edit</button>
<button { on.Click(func() { open.Set(true) })... }>Open</button>
<dialog { dialog.Attr()... } { on.Close(func() { open.Set(false) })... }>
	<button { on.Click(func() { dialog.Close() })... }>Close</button>
</dialog>
@Effect(open.Get(), func(v bool) {
	if v {
		dialog.ShowModal()
	}
})
```

The effect does not run when the page starts: a page rendered with `open`
already true also needs `on.Mount(func() { if open.Get() { dialog.ShowModal() } })`
on the dialog (`docs/reactivity.md`, "Effects").

`Ref(ctx)` returns an `ElementRef` of the render, and `{ r.Attr()... }` names
the element it is spread on. Each method but `ScrollToChild` is one DOM
method:

| Method | DOM |
| --- | --- |
| `Focus`, `Blur`, `Select`, `Click` | `focus()`, `blur()`, `select()`, `click()` |
| `ScrollIntoView(options...)` | `scrollIntoView({ block: "nearest", inline: "nearest" })`: as little scrolling as needed; options below |
| `ShowModal`, `Show`, `Close` | the `<dialog>` methods |
| `ShowPopover`, `HidePopover` | the popover methods |
| `Reset`, `RequestSubmit` | the `<form>` methods |
| `RequestFullscreen` | `requestFullscreen()`; see "Fullscreen" |
| `ScrollToChild(i)` | scrolls the element to its child element `i`; see below |

Nothing else of the element is reachable. A method does nothing when the
element is not in the page, has no such method, or refuses its state
(`ShowPopover` without the `popover` attribute, `ShowModal` on an open
dialog, `RequestFullscreen` refused); the rest of the handler runs. Development mode logs the last two
once per ref and method: `templstack: ref 2: <p> has no method showModal`,
`templstack: ref 2: showModal failed: InvalidStateError`. In a shard rendered
again the ref names the element of the new content. A handler that goes on
after its shard rendered again (`docs/shards.md`, Updated in place) acts on
the element its own render bound while the update keeps it, and does
nothing once it is gone, never on another row's element that now has the
ref's identity. A ref names one element:
a second `Attr()` in one render fails the render (`rx.Ref: ref 0 is already
on an element; a ref names one element, so create one per element`), and the
generator refuses (`internal/templgen/testdata/errors/refs`):

```
ref field is already on an element; a ref names one element, so create one per element
ref row is declared outside this loop, so every item would spread it on another element; declare the ref inside the loop, {{ row := Ref(ctx) }}, one per item
the Attr of an element reference can only be spread directly into an element, as <input { field.Attr()... }/>, or passed to a component as an argument
using the element reference field except to call its methods is not supported in a reactive expression
acting on an element outside a handler is not supported in a reactive expression
```

## A dialog that confirms

A seat is held while the dialog asks, booked on confirm, and let go when the
dialog closes any other way: Cancel, or Escape, which closes a modal dialog:

```templ
{{ dlg := Ref(ctx) }}
{{ booked := State(ctx, false) }}
<button { on.Click(func() { booked.Set(false); hold.Call(seat); dlg.ShowModal() })... }>Book</button>
<dialog { dlg.Attr()... } { on.Close(func() { if !booked.Get() { release.Call(seat) } })... }>
	<p>Book this seat?</p>
	<button { on.Click(func() { book.Call(seat); booked.Set(true); dlg.Close() })... } disabled?={ book.Pending() }>Confirm</button>
	<button { on.Click(func() { dlg.Close() })... }>Cancel</button>
</dialog>
```

`book.Call(seat)` then `dlg.Close()` in one handler is no race: `Call`
waits for the answer (`docs/server.md`, "Calling"), so the dialog closes
after the seat is booked, and `booked` is true by then. Every close, the
confirm's included, fires `close` and runs `on.Close`: after a confirm it
reads `booked` true and releases nothing; after Cancel or Escape it reads
false and calls `release`. A failed `book` stops the handler at the call:
the dialog stays open, and `book.Failed()` can say why.

## Scrolling an element into view

`ScrollIntoView` takes options of package `rx`, written in the call: one
alignment, where the element ends up on the vertical axis, and `Smooth`:

```templ
<button { on.Click(func() { current.ScrollIntoView(AlignCenter, Smooth) })... }>Show</button>
```

| Option | `scrollIntoView` gets |
| --- | --- |
| none, `AlignNearest` | `block: "nearest"`: as little scrolling as needed |
| `AlignCenter`, `AlignStart`, `AlignEnd` | `block: "center"`, `"start"`, `"end"` |
| `Smooth` | `behavior: "smooth"`; without it the CSS `scroll-behavior` of the scrolled boxes decides |

`inline` stays `"nearest"`. The call becomes
`current.scrollIntoView("center", "smooth")`; without options it stays
`scrollIntoView()`. The generator refuses an option held in a variable or a
slice, two alignments and `Smooth` twice: `the options of ScrollIntoView are
written in the call: one of AlignNearest, AlignCenter, AlignStart and
AlignEnd, and Smooth, as r.ScrollIntoView(AlignCenter, Smooth)`,
`ScrollIntoView takes one alignment, not AlignStart and AlignEnd`,
`ScrollIntoView takes Smooth once`. `ScrollToChild` takes no options: it
aligns start edges and follows the element's CSS `scroll-behavior`.

## Fullscreen

`RequestFullscreen()` shows the element in fullscreen; `ui.ExitFullscreen()`
leaves it (`docs/browsercalls.md`). Browsers want a click or a key for it and
refuse it otherwise, or in an iframe without `allow="fullscreen"`: then
nothing happens, the handler goes on, and development mode logs
`templstack: ref 2: requestFullscreen failed: NotAllowedError` once. No
expression reads whether the page is in fullscreen: keep a signal and flip
it in `on.FullscreenChange`, which fires on the element both ways and
bubbles to the document (`examples/carousel`):

```templ
{{ stage := Ref(ctx) }}
{{ full := State(ctx, false) }}
<section { stage.Attr()... } { on.Document(on.FullscreenChange(func() { full.Set(!full.Get()) }))... }>
	<button hidden?={ full.Get() } { on.Click(func() { stage.RequestFullscreen() })... }>Fullscreen</button>
	<button hidden?={ !full.Get() } { on.Click(func() { ui.ExitFullscreen() })... }>Exit</button>
</section>
```

The flip holds while one element enters and leaves fullscreen, with the
buttons or Escape. A second `RequestFullscreen` of another element while
one is in fullscreen fires the event again with the page still in
fullscreen; a navigation in place keeps the document, and its fullscreen,
while the new page's signal starts false. Avoid both, or leave fullscreen
first.

## Scrolling a container to a child

`ScrollToChild(i)` scrolls the element, and only it, so that its child
element number `i`, counted from 0 among its element children, starts where
the element's visible area starts: left edges meet (right edges in a
right-to-left element, by its computed `direction`) and top edges meet, so a horizontal track, a vertical
list and a right-to-left track all work. The page itself does not scroll,
even when the element is below the fold. The browser measures both boxes
when the method runs and calls `scrollTo` on the element without a
`behavior`: the element's CSS `scroll-behavior: smooth` makes it smooth, and
a `prefers-reduced-motion` media query can turn that off. An index out of
range does nothing, and so does a child that is not rendered (`display:
none`, `hidden`), which has no box to scroll to. A carousel (`examples/carousel`):

```templ
{{ track := Ref(ctx) }}
{{ at := State(ctx, 0) }}
<div class="track" { track.Attr()... } { on.ScrollEnd(func(e Event) { at.Set(slideAt(e.ScrollLeft(), e.ClientWidth())) })... }>
	for i := range slides {
		<figure>{ slides[i] }</figure>
	}
</div>
<button { on.Click(func() { track.ScrollToChild(at.Get() + 1) })... }>Next</button>
```

The event's scroll methods (`e.ScrollLeft()`, `e.ClientWidth()` and the
others, `docs/expressions.md`, "Events") let the current dot follow a scroll
by hand. `ElementByID("track").ScrollToChild(2)` works the same way.

A refresh of the page (`ui.RefreshPage()`) opens an open dialog or popover
with a unique `id` again: `docs/refresh.md`.

A focus trap for menus that are not a `<dialog>` is not there yet: use
`ShowModal`, which keeps the focus inside, or `inert` on the rest of the
page.

## An element of another shard

A ref belongs to its render: a handler in one shard cannot hold a ref of
another shard's element. `ElementByID(id)` finds the element by its DOM id
when a method is called, with the same methods:

```templ
<button id="loadButton" { on.Click(func() { ui.Go("/?dialog=true") })... }>Load</button>

<dialog { dialog.Attr()... } { on.Close(func() { show.Set(false); ElementByID("loadButton").Focus() })... }>
```

(`examples/refs`.) The dialog is in one shard and its open state is URL state
(`Query`, `docs/reactivity.md`); the button that opens it is in another.
When the dialog closes, the browser gives the focus back to the element that
had it when the dialog opened. Opened by a click, that is the button. Opened
by Forward, or by a page restored with `?dialog=true` in its address, the
button never had the focus, so it goes to `body`; and when the button's shard
was rendered again meanwhile, the button that had the focus is gone. The
browser fires `close` after its own focus restore, so the focus set in
`on.Close` wins.

The id is a constant string of at least one character and no space: it is
template text, compiled into the page's JavaScript, never a visitor's value.
The result is used only to call a method at once, in a handler, a trigger,
an effect function or a shared handler function; on the server the methods
do nothing, and `Attr()` panics (`write id="..." on it`). In the browser the
element is looked up with `getElementById` at each call, so with two elements
of one id it acts on the first in document order. With no element of that id
nothing happens; development mode logs it once per id and method:
`templstack: id "loadButton": no element in the page has this id; focus did
nothing`. The generator refuses every other use:

```
the id of rx.ElementByID must be a constant string, as rx.ElementByID("loadButton")
rx.ElementByID(""): an id has at least one character and no spaces
using rx.ElementByID except to call a method of its result, as rx.ElementByID("loadButton").Focus()
an element found by its id has no Attr; write id="loadButton" on the element
acting on an element outside a handler: call ElementByID in a handler or an effect function
```

A package function cannot use it: it is pure, as for `ui.Go`
(`docs/functions.md`).

`ElementByID` does not check that the framework rendered the element it
finds. Content from user data that keeps `id` attributes (sanitized HTML,
markdown heading ids) can place an element of the same id earlier in the
document, and `ElementByID("loadButton").Click()` then clicks the visitor's
link. Strip or prefix `id` attributes in the user content you show, and give
the ids used with `ElementByID` to elements above such content in the
document, or names no content can produce.
