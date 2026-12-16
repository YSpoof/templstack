## MODIFIED Requirements

### Requirement: Element references
`Ref(ctx)` SHALL return an `ElementRef` of the render. `{ r.Attr()... }`
spread on an element SHALL name that element, and a handler or an effect
function SHALL act on it through the methods `Focus`, `Blur`, `Select`,
`ScrollIntoView`, `Click`, `ShowModal`, `Show`, `Close`, `ShowPopover`,
`HidePopover`, `Reset`, `RequestSubmit` and `RequestFullscreen`.

#### Scenario: Focus a field
- **WHEN** a template writes `{{ field := Ref(ctx) }}`, `<input { field.Attr()... }/>` and `<button { on.Click(func() { field.Focus() })... }>` and the button is clicked
- **THEN** the input has the focus

#### Scenario: Modal dialog
- **WHEN** a handler calls `dialog.ShowModal()` for `<dialog { dialog.Attr()... }>`
- **THEN** the dialog is open as a modal

## ADDED Requirements

### Requirement: Dispatching from an Effect
`Dispatch` in the function of an `Effect` SHALL dispatch its event, as in a
handler, from the element the effect's marker stands in, and in an
`on.SizeChange` handler from that trigger's element, with the limits of a
handler's `Dispatch`.

#### Scenario: Event from an Effect
- **WHEN** `<main>` holds `@Effect(status.Get(), func(s string) { Dispatch("app:status", s) })` and binds `on.Event("app:status", fn)`, and `status` changes to `done`
- **THEN** the handler of `<main>` reads `done` from `e.Detail()`, and a listener of the window gets the event too

### Requirement: Pointer position of the event
`e.ClientX()` and `e.ClientY()` SHALL return the event's `clientX` and
`clientY`, and `e.PageX()` and `e.PageY()` its `pageX` and `pageY`, each
rounded to an `int`, read the first time the run asks for one of them, then
fixed for that run; 0 when the event has no number there. They SHALL work
in handlers of `on.Window` and `on.Document` too.

#### Scenario: Context menu
- **WHEN** a `contextmenu` event at client position 120.4, 80.6 runs `on.ContextMenu(func(e Event) { x.Set(e.ClientX()); y.Set(e.ClientY()) }, on.Prevent)`
- **THEN** `x` is 120 and `y` is 81

#### Scenario: Keyboard event
- **WHEN** a `keydown` handler reads `e.ClientX()`
- **THEN** it is 0

### Requirement: Scrolling an element into view with options
`ScrollIntoView` SHALL call the element's `scrollIntoView` with `block` the
alignment given (`nearest` without one), `inline` `nearest`, and
`behavior` `smooth` with `Smooth`; without `Smooth` it SHALL pass no
`behavior`, so the CSS `scroll-behavior` of the scrolled boxes decides.

#### Scenario: Centred and smooth
- **WHEN** a handler calls `item.ScrollIntoView(AlignCenter, Smooth)`
- **THEN** the element's `scrollIntoView` gets `{ block: "center", inline: "nearest", behavior: "smooth" }`

#### Scenario: No options
- **WHEN** a handler calls `item.ScrollIntoView()`
- **THEN** the element's `scrollIntoView` gets `{ block: "nearest", inline: "nearest" }`

### Requirement: Fullscreen
`RequestFullscreen` SHALL call the element's `requestFullscreen`, and
`ui.ExitFullscreen()` SHALL call the document's `exitFullscreen` while an
element is in fullscreen and do nothing otherwise. A refusal of the browser
(no user activation, fullscreen not allowed) SHALL leave no unhandled
rejection and SHALL not stop the handler; development mode SHALL log a
refused `RequestFullscreen` once per ref.

#### Scenario: Refused request
- **WHEN** a handler calls `stage.RequestFullscreen()` without a user activation
- **THEN** the page has no unhandled rejection and the handler's next statement runs

#### Scenario: Exit while not in fullscreen
- **WHEN** a handler calls `ui.ExitFullscreen()` with no element in fullscreen
- **THEN** nothing happens and nothing is thrown

### Requirement: Where the event started
`e.TargetMatches(selector)` SHALL be true when the node the event started
on (the first node of its composed path, else its target; a text node's
parent element) or one of its ancestors matches the selector, below the
element the handler is on, which does not count; for a window or document
handler every ancestor counts. It SHALL be read the first time the run asks
and an invalid selector SHALL make the handler fail.

#### Scenario: Button inside a list
- **WHEN** a list's click handler asks `e.TargetMatches("button")` for a click on a span inside a button of the list
- **THEN** it is true

#### Scenario: The list itself
- **WHEN** the list is a `<menu class="x">` and the handler asks `e.TargetMatches(".x")` for a click on empty space of the list
- **THEN** it is false

### Requirement: Going back or elsewhere
`ui.BackOr(to)` SHALL go back one entry when the browser has an earlier
entry of the page's session to go back to, and otherwise navigate to `to`
replacing the current entry, as `ui.Replace(to)`. With the Navigation API
the earlier entry SHALL be `navigation.canGoBack`; without it, an earlier
entry the runtime made in place (its entry index is above 0).

#### Scenario: Opened directly
- **WHEN** a page opened by its address calls `ui.BackOr("/list")`
- **THEN** the page `/list` replaces it

#### Scenario: Reached from the list
- **WHEN** the visitor came from `/list` by a link followed in place and the page calls `ui.BackOr("/list")`
- **THEN** the browser goes back one entry
