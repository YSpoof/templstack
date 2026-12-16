## MODIFIED Requirements

### Requirement: Translating Dispatch and Detail
`Dispatch` SHALL be translated in an event handler, a root function
literal with no parameter or one `rx.Event` parameter, to a call of the
helper `dispatch` with the handler's event and the arguments; a handler
without an event parameter SHALL get one. `Dispatch` outside a handler, an
`Effect` function or a trigger SHALL be rejected. `e.Detail()` SHALL be
translated like `e.Key()`.

#### Scenario: Handler without an event parameter
- **WHEN** the handler `func() { Dispatch("todo:saved") }` is translated
- **THEN** the result is `() => (e$) => { $.dispatch(e$, "todo:saved"); }`

#### Scenario: Effect function
- **WHEN** an `Effect` function calls `Dispatch("todo:saved")`
- **THEN** generation succeeds (see "Translating Dispatch in an Effect function")

#### Scenario: Reactive value
- **WHEN** a reactive text calls `Dispatch("todo:saved")`
- **THEN** generation fails with "dispatching outside a handler"

## ADDED Requirements

### Requirement: Translating Dispatch in an Effect function
In a root function literal without a result that is not an event handler,
the function of an `Effect` or of `on.SizeChange`, `Dispatch` SHALL be
translated to a call of `dispatch` with the run the runtime passes, which
the literal then takes as its last parameter.

#### Scenario: Effect function
- **WHEN** the `Effect` function `func(v string) { Dispatch("app:status", v) }` is translated
- **THEN** the result is `() => (v, run$) => { $.dispatch(run$, "app:status", v); }`

### Requirement: Translating the pointer position methods
`e.ClientX()`, `e.ClientY()`, `e.PageX()` and `e.PageY()` on the root
literal's `Event` SHALL translate to calls of the event view's `clientX`,
`clientY`, `pageX` and `pageY`, like `e.Key()`, also in a handler of
`on.Window` or `on.Document`.

#### Scenario: Menu at the pointer
- **WHEN** `func(e Event) { x.Set(e.ClientX()); y.Set(e.ClientY()) }` is translated
- **THEN** the output is `(x, y) => (e) => { x.set(e.clientX()); y.set(e.clientY()); }`

### Requirement: Translating the ScrollIntoView options
`ScrollIntoView` on a ref or on `ElementByID(id)` SHALL take the options
`AlignNearest`, `AlignCenter`, `AlignStart`, `AlignEnd` and `Smooth` of
package `rx`, written in the call, at most one alignment and one `Smooth`,
as string arguments: the alignment's word first (`nearest` when only
`Smooth` is given), then `smooth`. Without options the output SHALL stay
`scrollIntoView()`. Anything else SHALL be refused, listing the options.

#### Scenario: Centred and smooth
- **WHEN** `func() { item.ScrollIntoView(AlignCenter, Smooth) }` is translated
- **THEN** the output calls `item.scrollIntoView("center", "smooth")`

#### Scenario: Smooth only, by id
- **WHEN** `func() { ElementByID("list").ScrollIntoView(Smooth) }` is translated
- **THEN** the output calls `$.byID("list").scrollIntoView("nearest", "smooth")`

#### Scenario: Option held in a variable
- **WHEN** `func() { o := AlignCenter; item.ScrollIntoView(o) }` is translated
- **THEN** it is refused with a message that lists the options

#### Scenario: Two alignments
- **WHEN** `func() { item.ScrollIntoView(AlignStart, AlignEnd) }` is translated
- **THEN** it is refused with a message that ScrollIntoView takes one alignment

### Requirement: Translating ui.ExitFullscreen
`ui.ExitFullscreen()` SHALL translate to `$.exitFullscreen()` in a handler,
a trigger or an `Effect` function, under the placement rules of the other
browser calls of package `ui`, and be refused elsewhere.

#### Scenario: Exit button
- **WHEN** `func() { ui.ExitFullscreen() }` is translated
- **THEN** the output is `() => () => { $.exitFullscreen(); }`

#### Scenario: Reactive value
- **WHEN** a reactive text calls `ui.ExitFullscreen()`
- **THEN** generation fails with "calling ui.ExitFullscreen outside a handler"

### Requirement: Translating TargetMatches
`e.TargetMatches(selector)` on the root literal's `Event` SHALL translate to
the event view's `targetMatches` with the selector, a `bool`, also in a
handler of `on.Window` or `on.Document`. The selector SHALL be a constant
string that is not empty; anything else SHALL be refused.

#### Scenario: A button inside a list
- **WHEN** `func(e Event) { if e.TargetMatches("button, a") { hits.Set(hits.Get() + 1) } }` is translated
- **THEN** the condition is `e.targetMatches("button, a")`

#### Scenario: Selector held in a variable
- **WHEN** a handler calls `e.TargetMatches(sel)` with `sel` a variable
- **THEN** generation fails, saying the selector of TargetMatches is a constant string

### Requirement: Translating ui.BackOr
`ui.BackOr(to)` SHALL translate to `$.backOr(to)`, with the argument `true`
added for a constant absolute URL, under the rules of `ui.Go` and
`ui.Replace`: only in a handler or an `Effect` function, a constant
destination checked against the destination rule.

#### Scenario: Back to the list
- **WHEN** `func() { ui.BackOr("/list") }` is translated
- **THEN** the output is `() => () => { $.backOr("/list"); }`

#### Scenario: Refused destination
- **WHEN** a handler calls `ui.BackOr("//evil.example")`
- **THEN** generation fails, naming the destination rule
