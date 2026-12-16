## MODIFIED Requirements

### Requirement: Event in window and document handlers
Inside a window or document handler, `e.Key()` SHALL return the key of a
keyboard event, as for elements. The methods that read the element a
handler is on, `e.Value()`, `e.Checked()`, `e.Open()` and the scroll and
size methods, have no element there: they SHALL be an error at generation
inside a wrapper, with a message that says so. The runtime SHALL give them
`""`, `false` and `0` for such a handler.

#### Scenario: Key of a window keydown
- **WHEN** `{ on.Window(on.KeyDown(func(e Event) { last.Set(e.Key()) }))... }` receives the key `k`
- **THEN** `last` holds `k`

#### Scenario: Value in a window handler
- **WHEN** a template writes `{ on.Window(on.KeyUp(func(e Event) { text.Set(e.Value()) }))... }`
- **THEN** generation fails at `e.Value()`, saying a window or document handler has no element to read

#### Scenario: Scroll position in a window handler
- **WHEN** a template writes `{ on.Window(on.Scroll(func(e Event) { y.Set(e.ScrollTop()) }))... }`
- **THEN** generation fails at `e.ScrollTop()`, saying a window or document handler has no element to read

## ADDED Requirements

### Requirement: Whether a toggled element is open
`e.Open()` SHALL be true when the event's `newState` is `open`, false for
any other `newState` text, and, for an event without a text `newState`,
the `open` property of the element the handler is on (a `<details>` in a
browser without `ToggleEvent`); false without either. A handler that does
not call it SHALL read no `open` property.

#### Scenario: Popover closed
- **WHEN** a popover's `on.Toggle(func(e Event) { if !e.Open() { closed.Set(closed.Get() + 1) } })` sees the popover shown and then hidden
- **THEN** `closed` is 1

#### Scenario: Details without ToggleEvent
- **WHEN** a `<details open>` fires a toggle event without `newState`
- **THEN** `e.Open()` is true

### Requirement: Scroll position and size of the handler's element
`e.ScrollLeft()`, `e.ScrollTop()`, `e.ScrollWidth()`, `e.ScrollHeight()`,
`e.ClientWidth()` and `e.ClientHeight()` SHALL return the element's
property of the same name, rounded to an `int`, read from the element the
handler is on the first time the run asks for one of them, then fixed for
that run; 0 for a property the element lacks.

#### Scenario: Scrolled track
- **WHEN** a track 300 pixels wide scrolled to 600.4 runs `on.ScrollEnd(func(e Event) { at.Set(e.ScrollLeft() / e.ClientWidth()) })`
- **THEN** `at` is 2

#### Scenario: Throttled scroll
- **WHEN** an `on.Scroll` handler with `on.Throttle` runs at the end of its delay
- **THEN** it reads the position the element has at that run

### Requirement: Scrolling a container to a child
`ScrollToChild(i)` SHALL scroll only its element, so that the start edge
of its element child number `i`, counted from 0, meets the start edge of
the element's client area on both axes, the right edge when its computed
direction is right to left. It SHALL leave the page's scroll alone, follow
CSS `scroll-behavior`, and do nothing for an index out of range, a child
not rendered or an element not in the page.

#### Scenario: Next slide
- **WHEN** a handler calls `track.ScrollToChild(2)` on a track of 300-pixel slides below the fold
- **THEN** the track's `scrollLeft` becomes 600 and `window.scrollY` is unchanged

#### Scenario: Right to left
- **WHEN** the track is `dir="rtl"` and the handler calls `track.ScrollToChild(1)`
- **THEN** the track's `scrollLeft` becomes -300

#### Scenario: Index out of range
- **WHEN** a handler calls `track.ScrollToChild(9)` on a track of 5 slides
- **THEN** nothing scrolls and nothing is thrown

#### Scenario: Child not rendered
- **WHEN** slide 2 has `display: none` and a handler calls `track.ScrollToChild(2)`
- **THEN** nothing scrolls
