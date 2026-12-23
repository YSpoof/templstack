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
the element it is spread on. Each method but `FocusFirst`, `FocusLast` and
`ScrollToChild` is one DOM method:

| Method | DOM |
| --- | --- |
| `Focus`, `Blur`, `Select`, `Click` | `focus()`, `blur()`, `select()`, `click()` |
| `FocusFirst(selector)`, `FocusLast(selector)` | `focus()` on the first, or the last, element inside the ref's element that matches `selector` and can take the focus now; see "A menu that takes the focus" |
| `ScrollIntoView(options...)` | `scrollIntoView({ block: "nearest", inline: "nearest" })`: as little scrolling as needed; options below |
| `ShowModal`, `Show`, `Close` | the `<dialog>` methods |
| `ShowPopover`, `HidePopover` | the popover methods |
| `ShowPopoverAt(anchor)` | `showPopover({ source })` with the element of the ref `anchor`; see "A popover beside its opener" |
| `Reset`, `RequestSubmit` | the `<form>` methods |
| `RequestFullscreen` | `requestFullscreen()`; see "Fullscreen" |
| `ScrollToChild(i, options...)` | scrolls the element, and nothing around it, to its child element `i`; see below |

Nothing else of the element is reachable. A method does nothing when the
element is not in the page, has no such method, or refuses its state
(`ShowPopover` without the `popover` attribute, `ShowModal` on an open
dialog, `RequestFullscreen` refused); the rest of the handler runs. Development mode logs the last two
once per ref and method: `templstack: ref 2: <p> has no method showModal`,
`templstack: ref 2: showModal failed: InvalidStateError`. In a shard rendered
again the ref names the element of the new content. A handler that goes on
after its shard rendered again (`docs/shardstate.md`, Updated in place) acts on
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

In a block or a page view rendered in the browser, a ref's identity is listed
in the block's end comment with the State identities, in call order; a row the
browser adds gives its ref `bN`, one counter per page, and `data-ts-ref`
accepts `bN` besides the server's identities. A ref follows State's rules
there: a row that declares one needs a key, and a shard's block may not
declare one. `r.Attr()` may be spread, or passed to a component's parameter
of type `templ.Attributer` that spreads it; placing one ref twice in a render
fails the render in the browser as on the server.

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

## A popover beside its opener

`ShowPopoverAt(anchor)` shows a popover with the element of another ref,
or of `ElementByID(id)`, as its source: a row's menu opens at the row's ⋮
button.

```templ
{{ opener := Ref(ctx) }}
{{ menu := Ref(ctx) }}
<button { opener.Attr()... } { on.Click(func() { menu.ShowPopoverAt(opener) })... }>⋮</button>
<menu popover class="beside" { menu.Attr()... }>...</menu>
```

```css
.beside { position-anchor: auto; position-area: bottom span-right; margin: 0; }
```

The call becomes `menu.showPopoverAt(opener)`. The source gives two things:
the popover's implicit anchor, which CSS anchor positioning uses
(`position-anchor: auto`, `position-area`, `anchor()`), and a place in the
focus order right after the opener. Where the popover stands is the
stylesheet's: without such CSS it opens where a popover opens, in the middle
of the window. Chrome 137, Firefox 144 and Safari 26 take the source
(Chrome 133, Firefox 141 and Safari 18.4 without the focus order). An older
browser ignores it and the popover opens unanchored; so does every browser
when the anchor names no element in the page, and the runtime gives the
plain call when the browser refuses the source with a `TypeError`.

A handler that needs to know whether a popover is open, such as the opener's
click right after a click outside light-dismissed it, reads a signal the
popover keeps. Track the state from `on.BeforeToggle`, not `on.Toggle`:
`beforetoggle` fires inside the `showPopover()` call or the dismissal, before
the state changes, while `toggle` is queued as a task after it and can arrive
late (measured over 100 ms in headless Chrome; the guarantee is only that it is queued after the state changed), so a handler that reads a signal set on
`toggle` sees the old state. `e.Open()` in an `on.BeforeToggle` handler is the
state the popover goes to:

```templ
{{ opener := Ref(ctx) }}
{{ menu := Ref(ctx) }}
{{ shown := State(ctx, false) }}
<menu popover { menu.Attr()... } { on.BeforeToggle(func(e Event) { shown.Set(e.Open()) })... }>...</menu>
<button { opener.Attr()... } { on.Click(func() {
	if shown.Get() {
		menu.HidePopover()
	} else {
		menu.ShowPopoverAt(opener)
	}
})... }>⋮</button>
```

A ref has no synchronous read: its methods return nothing and a handler
cannot ask the element anything, so the signal is the way to know the state.
The one read of a ref's element is `ui.CopyTextOf(ref)` (`docs/browsercalls.md`),
a browser call: it reads the text at the click and goes straight to the
clipboard, so no reactive expression ever depends on the element.

## A menu that takes the focus

A ref names one fixed element, and which item of a menu comes first can
depend on a reactive `hidden`. `FocusFirst(selector)` looks when it runs: it
focuses the first element inside the ref's element, in document order, that
matches `selector` and can take the focus now: not `hidden` (the attribute,
`display: none` or `visibility: hidden` on it or around it, a closed
`<details>`), not `disabled`, not inside an `inert` element, and one the
browser really gives the focus to: a match that ignores `focus()`, an `<li>`
without `tabindex`, is skipped for the next one. When none does,
nothing happens; a match outside the ref's element is never focused.
`FocusLast(selector)` is the same for the last one. The selector is a
constant, not empty string, as for `e.TargetMatches` (`docs/expressionhandlers.md`):
a selector held in a variable is refused at generation, and one the browser
cannot parse fails the call (development mode logs it once). Like `Focus`, it
passes no options, so the browser scrolls the element into view.

It needs `checkVisibility` (Chrome 105, Firefox 106, Safari 17.4); without it the
call does nothing, and development mode logs it once. Its `visibilityProperty`
option needs Chrome 121, Firefox 122 and Safari 17.4: older browsers count a
match with `visibility: hidden` as visible.

```templ
{{ opener := Ref(ctx) }}
{{ menu := Ref(ctx) }}
<button { opener.Attr()... } { on.Click(func() { menu.ShowPopoverAt(opener); menu.FocusFirst("[role=menuitem]") })... }>⋮</button>
<menu popover role="menu" class="beside" { menu.Attr()... } { on.KeyDown(func(e Event) {
	switch e.Key() {
	case "Home":
		e.PreventDefault()
		menu.FocusFirst("[role=menuitem]")
	case "End":
		e.PreventDefault()
		menu.FocusLast("[role=menuitem]")
	}
})... }>
	<button role="menuitem" hidden?={ !canEdit.Get() }>Edit</button>
	<button role="menuitem">Delete</button>
</menu>
```

`ShowPopoverAt` shows the popover before the next call runs, so the items are
rendered when `FocusFirst` looks. Escape and a click outside close a popover,
and the browser gives the focus back to what had it. Home and End are the
`switch` above. What `FocusFirst` and `FocusLast` do not give is a
move from the focused item to the next one: a handler cannot read which
element has the focus, and there is no `FocusNext`. ArrowDown and ArrowUp
need a ref per item, each item's handler focusing its neighbour
(`on.KeyDown(func() { next.Focus() }, on.Keys("arrowdown"), on.Prevent)`), which
skips nothing: a menu whose items come and go while it is open, or
that wraps from the last item to the first past hidden ones, still needs
a few lines of the application's own script.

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
| `Smooth` | `behavior: "smooth"`, unless the visitor prefers reduced motion; without it the CSS `scroll-behavior` of the scrolled boxes decides |

`inline` stays `"nearest"`. The call becomes
`current.scrollIntoView("center", "smooth")`; without options it stays
`scrollIntoView()`. The generator refuses an option held in a variable or a
slice, two alignments and `Smooth` twice: `the options of ScrollIntoView are
written in the call: one of AlignNearest, AlignCenter, AlignStart and
AlignEnd, and Smooth, as r.ScrollIntoView(AlignCenter, Smooth)`,
`ScrollIntoView takes one alignment, not AlignStart and AlignEnd`,
`ScrollIntoView takes Smooth once`.

`Smooth` respects the visitor: when `prefers-reduced-motion: reduce` matches
(a setting of the system or the browser), the runtime passes no `behavior`,
as without `Smooth`, so the scroll is instant unless the page's own CSS
`scroll-behavior: smooth` says otherwise. It reads the media query of the
window when the call runs, so a change of the setting counts at the next
call. This changes what visitors with that setting see, and only them:
earlier, `Smooth` scrolled smoothly for them too. The same holds for
`ScrollToChild`.

`ScrollIntoView` scrolls every scrolled
box around the element, the page included; to scroll one container only, use
`ScrollToChild` with the same options (below).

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

A `<dialog>` cannot be the fullscreen element in practice: `RequestFullscreen`
on a dialog's ref fails (development mode logs it). Request fullscreen on an
element inside the dialog, a stage that holds its content. `ui.ExitFullscreen()` does nothing
while a request is still pending (nothing is in fullscreen yet), so a dialog
closed during the request would leave the page fullscreen once the request is
granted: leave again in `on.FullscreenChange` when the dialog is closed.

```templ
<dialog { dlg.Attr()... } { on.Close(func() { open.Set(false); ui.ExitFullscreen() })... } { on.FullscreenChange(func() { if !open.Get() { ui.ExitFullscreen() } })... }>
	<div class="stage" { stage.Attr()... }>...</div>
	<button { on.Click(func() { stage.RequestFullscreen() })... }>Fullscreen</button>
</dialog>
```

`on.FullscreenChange` fires on the stage and bubbles to the dialog.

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
others, `docs/expressionhandlers.md`, "Events") let the current dot follow a scroll
by hand. `ElementByID("track").ScrollToChild(2)` works the same way.

`ScrollToChild` takes the options of `ScrollIntoView` after the index, on
both axes: `AlignCenter` centres the child in the element's visible area,
`AlignEnd` meets the end edges, `AlignNearest` scrolls as little as needed to
show it, and `AlignStart`, the default, meets the start edges. `Smooth`
scrolls smoothly; without it the CSS `scroll-behavior` decides, as before. A
lyrics panel centres its line inside a fullscreen stage without moving the
stage or the page (`examples/carousel`):

```templ
<ol class="lyrics" { lyrics.Attr()... }>...</ol>
<button { on.Click(func() { lyrics.ScrollToChild(line.Get(), AlignCenter, Smooth) })... }>Now</button>
```

It becomes `lyrics.scrollToChild(line.get(), "center", "smooth")`; with
`Smooth` alone the alignment is `"start"`. The position is computed from both
boxes and set with the element's own `scrollTo`, so no box around it
scrolls. The generator says `the options of ScrollToChild are written in
the call: ..., as r.ScrollToChild(i, AlignCenter, Smooth)`, and refuses two
alignments and `Smooth` twice, as for `ScrollIntoView`.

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
