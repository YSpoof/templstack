## MODIFIED Requirements

### Requirement: Translating PreventDefault
`e.PreventDefault()` SHALL be translated to `e.preventDefault()` on the
handler's event view, and the result SHALL report that the handler prevents.
It SHALL be accepted only as a statement of the root handler literal's own
body, also inside its `if` and `for` blocks, after no procedure `Call`,
stream `Each` or call of a shared function that waits, in source order, and
in no loop that holds one. Each other place SHALL be rejected with a message
that it would run after the event was handled.

#### Scenario: Before a procedure call
- **WHEN** the handler `func(e Event) { e.PreventDefault(); count.Set(double.Call(1)) }` is translated
- **THEN** the result is `(count, double) => async (e) => { e.preventDefault(); count.set((await double.call(1n))); }`

#### Scenario: After a procedure call
- **WHEN** a handler calls `double.Call(1)` and then `e.PreventDefault()`
- **THEN** translation fails, saying `e.PreventDefault()` would run after the event was handled

#### Scenario: In a nested function literal
- **WHEN** a handler calls `e.PreventDefault()` inside a function literal of its own
- **THEN** translation fails, saying a nested function literal may run at any time

#### Scenario: In a loop that waits
- **WHEN** a handler's `for` loop calls `e.PreventDefault()` and a stream's `Each`
- **THEN** translation fails, saying a later pass of the loop comes after the wait

#### Scenario: Wait in another branch
- **WHEN** a handler calls `double.Call(1)` in the `if` branch and `e.PreventDefault()` in the `else` branch
- **THEN** translation fails, as source order decides, saying the handler waits before it

#### Scenario: After a shared function that waits
- **WHEN** a handler calls `save()`, a shared function that calls a procedure, and then `e.PreventDefault()`
- **THEN** translation fails, saying `save`, called before it, waits for a procedure call, a stream or ui.CopyText

#### Scenario: Shared function that waits later in a loop
- **WHEN** a handler writes `for i := 0; i < 2; i++ { e.PreventDefault(); save() }`, where `save` is a shared function that calls a procedure
- **THEN** translation fails, saying `save`, called in the loop around it, waits for a procedure call, a stream or ui.CopyText

#### Scenario: Shared function given as the handler
- **WHEN** `on.KeyDown(submit)` is translated, where `submit` is `func(e Event) { e.PreventDefault(); save.Call(text.Get()) }`
- **THEN** the call is accepted, as in a handler literal of the same body, and the result reports that the handler prevents

#### Scenario: After ui.CopyText imported with a dot
- **WHEN** a file imports `ui` with a dot and a handler calls `CopyText("x")` and then `e.PreventDefault()`
- **THEN** translation fails, saying `e.PreventDefault()` would run after the event was handled

## ADDED Requirements

### Requirement: Translating the element-reading event methods
`e.Open()`, `e.ScrollLeft()`, `e.ScrollTop()`, `e.ScrollWidth()`,
`e.ScrollHeight()`, `e.ClientWidth()` and `e.ClientHeight()` on the root
literal's `Event` SHALL translate to calls of the event view's `open`,
`scrollLeft`, `scrollTop`, `scrollWidth`, `scrollHeight`, `clientWidth` and
`clientHeight`, like `e.Value()`. Any other use of the event SHALL stay
refused, with a message that says only its methods may be called.

#### Scenario: Open in a toggle handler
- **WHEN** `func(e Event) { if !e.Open() { saved.Set(true) } }` is translated
- **THEN** the output is `(saved) => (e) => { if ((!e.open())) { saved.set(true); } }`

#### Scenario: Scroll position
- **WHEN** `func(e Event) { at.Set(slideAt(e.ScrollLeft(), e.ClientWidth())) }` is translated
- **THEN** the output passes `e.scrollLeft()` and `e.clientWidth()` to the package function

#### Scenario: Event stored
- **WHEN** `func(e Event) { x := e; _ = x }` is translated
- **THEN** it is refused with "using the event e except to call its methods"

### Requirement: Ref methods with an argument
A call of `ScrollToChild(i)` on an element reference or on
`ElementByID(id)` SHALL translate to the decoded ref's `scrollToChild`
with the translated argument, under the placement rules of the other ref
methods. Ref methods without arguments SHALL keep their output.

#### Scenario: ScrollToChild on a ref
- **WHEN** `func() { track.ScrollToChild(current.Get()) }` is translated
- **THEN** the output calls `track.scrollToChild(current.get())`

#### Scenario: ScrollToChild by id
- **WHEN** `func() { ElementByID("track").ScrollToChild(2) }` is translated
- **THEN** the output calls `$.byID("track").scrollToChild(2n)`

### Requirement: Translating ui.CopyText
`ui.CopyText(text)` SHALL translate to `(await $.copyText(text))`, a
`bool`, and make the root literal asynchronous, as a procedure call does.
It SHALL count as a wait for the placement of `e.PreventDefault()` and
for shared functions. It SHALL be refused in a nested function literal,
outside a handler or `Effect` function, and in a package function.

#### Scenario: Copy as a condition
- **WHEN** `func() { if ui.CopyText(code.Get()) { copied.Set(true) } else { failed.Set(true) } }` is translated
- **THEN** the output is an `async` handler whose condition is `(await $.copyText(code.get()))`

#### Scenario: Copy in a nested literal
- **WHEN** `func() { later := func() { ui.CopyText("x") }; later() }` is translated
- **THEN** it is refused with "calling ui.CopyText in a nested function literal"

#### Scenario: Copy in a reactive value
- **WHEN** `ui.CopyText("x")` is translated as a reactive value
- **THEN** it is refused with "calling ui.CopyText outside a handler"

### Requirement: Translating ui.After
`ui.After(d, fn)` SHALL translate to `$.after(run$, site, ms, fn)`: the
run the root literal declares, a number unique to the call site within the
root literal, the delay in milliseconds and the translated literal. It
SHALL stand in a handler or an `Effect` function, nested literals
included, and be refused elsewhere with "calling ui.After outside a
handler".

#### Scenario: Revert after a delay
- **WHEN** `func() { copied.Set(true); ui.After(2500*time.Millisecond, func() { copied.Set(false) }) }` is translated
- **THEN** the output is `(copied) => (e$, run$) => { copied.set(true); $.after(run$, 1, 2500, () => { copied.set(false); }); }`

#### Scenario: Two call sites
- **WHEN** a handler calls `ui.After` twice
- **THEN** the two calls carry the site numbers 1 and 2

### Requirement: The delay and function of ui.After are checked
The delay of `ui.After` SHALL be a constant whole number of milliseconds
from 100ms to 1h, the bounds of `on.Interval`, and the function SHALL be
a function literal written in the call. Anything else SHALL be refused
with a message that names the rule.

#### Scenario: Delay not constant
- **WHEN** `func() { ui.After(wait, func() {}) }` is translated with `wait` a variable
- **THEN** it is refused with "the delay of ui.After has to be a constant, such as 2*time.Second"

#### Scenario: Delay too short
- **WHEN** `func() { ui.After(10*time.Millisecond, func() {}) }` is translated
- **THEN** it is refused with a message that names 100ms to 1h

#### Scenario: Function by name
- **WHEN** `func() { ui.After(time.Second, reset) }` is translated
- **THEN** it is refused with "ui.After takes a function literal, as ui.After(2*time.Second, func() { ... })"

### Requirement: Translating ui.Vibrate
`ui.Vibrate(d...)` SHALL translate to `$.vibrate([ms, ...])` with each
duration in milliseconds. It SHALL take from 1 to 16 constant durations,
each a whole number of milliseconds from 0 to 10s, written as arguments,
not a slice. It SHALL stand in a handler, also of `on.Flash`, or an
`Effect` function, and be refused elsewhere.

#### Scenario: A pattern
- **WHEN** `func() { ui.Vibrate(100*time.Millisecond, 50*time.Millisecond, 100*time.Millisecond) }` is translated
- **THEN** the output calls `$.vibrate([100, 50, 100])`

#### Scenario: Too many steps
- **WHEN** `ui.Vibrate` is called with 17 durations
- **THEN** it is refused with "ui.Vibrate takes from 1 to 16 durations"

#### Scenario: A step too long
- **WHEN** `func() { ui.Vibrate(11*time.Second) }` is translated
- **THEN** it is refused with a message that names 0 to 10s

### Requirement: Translating ui.PostToWorker
`ui.PostToWorker(message)` SHALL translate to `$.postToWorker(message)`
with any string expression, not awaited. It SHALL stand in a handler,
trigger or `Effect` function, and be refused elsewhere with "calling
ui.PostToWorker outside a handler".

#### Scenario: Post on mount
- **WHEN** `func() { ui.PostToWorker("warm:" + page.Get()) }` is translated
- **THEN** the output calls `$.postToWorker(("warm:" + page.get()))`

#### Scenario: Post in a reactive value
- **WHEN** a package function calls `ui.PostToWorker("x")` and a reactive value calls that function
- **THEN** the translation is refused
