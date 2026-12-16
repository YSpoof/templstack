# Design

## Pointer position

`e.ClientX()`, `e.ClientY()`, `e.PageX()` and `e.PageY()` follow the scroll
and size methods: `int`, rounded, read together the first time a run asks
for one, 0 for an event without a number there (a keyboard event). They
read the event, not the element, so window and document handlers may call
them. `PageX` and `PageY` cost one more table entry each, so they come too:
a menu placed with `position: absolute` needs them.

## Fullscreen

`RequestFullscreen` is one more ref method, the DOM method of the element.
Its promise rejects without a user activation or where fullscreen is not
allowed; the ref's method runner now handles a promise any method returns
as it handles a throw: development mode logs it once per ref and method,
nothing else happens. `ui.ExitFullscreen()` is a browser call of package
`ui`: it calls `document.exitFullscreen()` only while an element is in
fullscreen (the call rejects otherwise) and swallows a rejection. No
expression reads document state today, so there is no fullscreen read: the
application flips a signal in `on.Document(on.FullscreenChange(...))`,
which exists already (the event bubbles from the element to the document
and the window).

## ScrollIntoView options

Options in the style of `Bind`'s (`Lazy`, `Debounce`): a type of package
`rx`, `ScrollOption`, and package variables written in the call. Package
`ui` cannot hold them: `rx` would have to import `ui`. Short names such as
`Center` or `End` would collide with an application's own names through the
dot import of `rx`, so they carry a prefix: `AlignNearest`, `AlignCenter`,
`AlignStart`, `AlignEnd`, and `Smooth`. The translator accepts only those
variables, at most one alignment and one `Smooth`, and writes their words as
string arguments: `r.scrollIntoView("center", "smooth")`; no options keep
`r.scrollIntoView()`. The runtime passes `{ block, inline: "nearest",
behavior }`, `behavior` left out without `Smooth`, so CSS `scroll-behavior`
still decides as before. `ScrollToChild` keeps its shape: it aligns the
start edges by design and already follows CSS `scroll-behavior`.

## Dispatch outside an event handler

`Dispatch` was refused in an `Effect` function because the translator found
the target on the handler's event view, which only an event handler
receives. An effect has a place in the page, its marker, a comment inside an
element: that element is the target. A trigger with values (`on.SizeChange`)
has its element. Both get the target on their run (`run.target`), and
`Dispatch` there translates to `$.dispatch(run$, ...)`; event handlers keep
`$.dispatch(EV, ...)`. Limits are the handler's.

An effect whose dispatched event leads a handler to change the value it
watches calls itself again. Synchronously, within one update, the run
limit stops it after 100 evaluations with a console message. The own-change
slowdown does not see it, since the handler's writes are not the effect's
own: an effect that waits (a procedure call) before it dispatches loops at
the pace of its wait. The docs say so.

## NotEditable

A filter like `self` and `keys`, marker word `notEditable`, last in the
option order so that no existing marker changes. The target is the first
node of `composedPath()`, else `target`; it is editing when it is an
`<input>` of a type other than checkbox, radio, button, submit, reset,
range, color, file and image, a `<textarea>`, a `<select>`, or an element
whose `isContentEditable` is true, all read through the prototypes.
