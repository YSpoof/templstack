## MODIFIED Requirements

### Requirement: Toggles trust the server at start
Class toggles SHALL trust the attribute the server wrote at start and SHALL
NOT rewrite it on the first run. A style toggle SHALL write its property at
start only when the element's style object does not hold that value.

#### Scenario: First run
- **WHEN** the runtime starts on a page with a class toggle
- **THEN** the element's `class` attribute is unchanged until a signal changes

#### Scenario: Style attribute not applied
- **WHEN** the page's policy blocked the `style` attribute of an element with a style toggle of `left` `40px`
- **THEN** the element's `left` is `40px` once the page is bound

### Requirement: Scrolling an element into view with options
`ScrollIntoView` SHALL call the element's `scrollIntoView` with `block` the
alignment given (`nearest` without one), `inline` `nearest`, and
`behavior` `smooth` with `Smooth` unless the visitor prefers reduced
motion; otherwise it SHALL pass no `behavior`, so the CSS
`scroll-behavior` of the scrolled boxes decides.

#### Scenario: Centred and smooth
- **WHEN** a handler calls `item.ScrollIntoView(AlignCenter, Smooth)`
- **THEN** the element's `scrollIntoView` gets `{ block: "center", inline: "nearest", behavior: "smooth" }`

#### Scenario: No options
- **WHEN** a handler calls `item.ScrollIntoView()`
- **THEN** the element's `scrollIntoView` gets `{ block: "nearest", inline: "nearest" }`

#### Scenario: Reduced motion
- **WHEN** the visitor prefers reduced motion and a handler calls `item.ScrollIntoView(AlignCenter, Smooth)`
- **THEN** the element's `scrollIntoView` gets `{ block: "center", inline: "nearest" }`

## ADDED Requirements

### Requirement: Data of the matched element
`e.TargetData(selector, name)` SHALL be the `data-NAME` attribute of the
element `e.TargetMatches(selector)` would match, "" when there is none or
it has no such attribute.

#### Scenario: Row of a delegated click
- **WHEN** a list's click handler asks `e.TargetData("li", "key")` for a click on a button inside `<li data-key="7">`
- **THEN** it is `7`

### Requirement: Pointer facts of the event
`e.PointerType()` SHALL be the event's `pointerType`, "" for an event
without one; `e.Button()` and `e.Buttons()` the event's `button` and
`buttons`, 0 for an event without them.

#### Scenario: Pen press
- **WHEN** a `pointerdown` of a pen with the tip down reaches `on.PointerDown(func(e Event) { ... })`
- **THEN** `e.PointerType()` is `pen` and `e.Buttons()` is 1

### Requirement: Popover anchored to an element
`ShowPopoverAt(anchor)` SHALL show the popover with the anchor's element as
its source where the browser takes one, and SHALL show it unanchored where
it does not or the anchor has no element in the page.

#### Scenario: Anchored
- **WHEN** a handler calls `menu.ShowPopoverAt(opener)` in a browser with the `source` option
- **THEN** the menu is open and its CSS `position-anchor: auto` places it at the opener

#### Scenario: Anchor gone
- **WHEN** the anchor's element is not in the page
- **THEN** the popover opens without a source

### Requirement: Scrolling a container to a child with options
`ScrollToChild(i, options...)` SHALL place the child at the start, centre,
end or nearest edge of the element's client area on both axes, by its
alignment, scroll only the element, and scroll smoothly with `Smooth`
unless the visitor prefers reduced motion.

#### Scenario: Centred inside a panel
- **WHEN** a handler calls `panel.ScrollToChild(5, AlignCenter)` on a panel inside a scrolled page
- **THEN** the child is centred in the panel within one pixel and the page's scroll is unchanged

### Requirement: A keyed timer
`ui.AfterKeyed(key, d, fn)` SHALL run its function once, `d` after the last
call with the key from any handler of the page; an `Effect` or a trigger its
content runs again shares the key within its part of the page. Leaving the
page or releasing the part SHALL cancel it.

#### Scenario: Three handlers, one timer
- **WHEN** `on.Wheel` and `on.KeyDown` handlers call `ui.AfterKeyed("hold", 3*time.Second, fn)` 2 s apart
- **THEN** `fn` runs once, 3 s after the second call
