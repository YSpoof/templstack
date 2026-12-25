# Reactive expressions: events and shared handler functions

The `Event` an `on.` handler takes, and a function that several handlers share.
The rest of the rules of reactive expressions is `docs/expressions.md`.

## Events

An event handler is a function literal that is the whole argument of an `on.`
function (`on.Click`, `on.Input`, ...), spread on an element. It may take one
parameter of type `Event`:

```templ
<input { on.Input(func(e Event) { name.Set(e.Value()) })... }/>
```

| Method | Result |
| --- | --- |
| `e.Value()` | `string`, the value of the element the handler is attached to |
| `e.Checked()` | `bool`, the checked state of that element |
| `e.Key()` | `string`, the key of a keyboard event |
| `e.Detail()` | `string`, the detail of an event of the application (`docs/handlers.md`); `DetailOf(e, fallback)` reads one that is not a text |
| `e.Open()` | `bool`, in an `on.Toggle` handler: whether the element is open now; in an `on.BeforeToggle` handler: whether it is going to be |
| `e.ScrollLeft()`, `e.ScrollTop()` | `int`, how far that element is scrolled |
| `e.ScrollWidth()`, `e.ScrollHeight()` | `int`, the size of its content |
| `e.ClientWidth()`, `e.ClientHeight()` | `int`, the size of its visible area |
| `e.ClientX()`, `e.ClientY()` | `int`, where the pointer was, from the top left of the window's visible area |
| `e.PageX()`, `e.PageY()` | `int`, the same from the top left of the whole page |
| `e.PointerType()` | `string`, `"mouse"`, `"touch"` or `"pen"` for a pointer event, "" for another event |
| `e.Button()`, `e.Buttons()` | `int`, the button that changed and the buttons held down, as the DOM numbers them |
| `e.CtrlKey()`, `e.ShiftKey()`, `e.AltKey()`, `e.MetaKey()` | `bool`, whether that modifier key was held when the event fired, false for an event without it |
| `e.TargetMatches(selector)` | `bool`, whether the event started on or inside an element that matches the constant CSS selector, below the handler's element |
| `e.TargetData(selector, name)` | `string`, the attribute `data-NAME` of that element, "" without one |
| `e.PreventDefault()` | a statement: prevents the event's default action (`docs/handleroptions.md`) |

The event is a snapshot taken when the event fires: later changes to the
element do not change it, which matters when the handler waits for a procedure
call. `Value()` and `Checked()` read the element the handler is attached to,
not the element the event started on. Each result is empty or false when the
element or event has none. In JavaScript the methods are `e.value()`,
`e.checked()`, `e.key()`, `e.detail()`, `e.open()`, `e.scrollLeft()`,
`e.clientX()` and the other scroll, size and pointer methods by the same
names, `e.targetMatches(selector)`, `e.targetData(selector, name)` and
`e.preventDefault()`.

`e.Open()` reads the toggle event's new state: true when a popover was shown,
a `<details>` opened or a `<dialog>` shown, false when it closed. In an engine
whose toggle event has no state (a `<details>` without `ToggleEvent`) it reads
the element's `open` property, when the handler first asks: a handler that
waits reads it first. A popover that saves a draft when it closes:

```templ
<div popover { on.Toggle(func(e Event) { if !e.Open() { saved.Set(true) } })... }>
```

In an `on.BeforeToggle` handler, which fires before the state changes, `e.Open()`
is the state it goes to. Prefer it to `on.Toggle` to keep a signal that a click
reads: `toggle` arrives later (`docs/refs.md`, "A popover beside its opener").

The scroll and size methods return the element's property of the same name,
rounded to an `int`. Reading them may force the browser to lay the page out,
so they are read once, all six, the first time the handler calls one of
them, and stay fixed for that run: read them before the handler waits for a
procedure call. A throttled or debounced handler reads them when it runs, so
`on.Scroll(..., on.Throttle(100*time.Millisecond))` sees the position of its
run. A carousel's dot follows a scroll by hand (`examples/carousel`):

```templ
<div { on.ScrollEnd(func(e Event) { at.Set(slideAt(e.ScrollLeft(), e.ClientWidth())) })... }>
```

The pointer methods read the event's `clientX`, `clientY`, `pageX` and
`pageY`, rounded to an `int`, all four once, the first time the handler
calls one of them; 0 for an event without them, as a key. A menu opens at
the pointer (`examples/carousel`):

```templ
<div { on.ContextMenu(func(e Event) { x.Set(e.ClientX()); y.Set(e.ClientY()); menu.Set(true) }, on.Prevent)... }>
<menu hidden?={ !menu.Get() } { Style("position: fixed", "left", Format(x.Get())+"px", "top", Format(y.Get())+"px")... }>
```

In Chrome the keyboard's context menu (Shift+F10, the menu key) is also a `contextmenu` event, with pointer type `mouse`, at the centre of the focused element, so one handler covers mouse and keyboard; its `e.Button()` is -1, where a right click has 2 (`browser/e2e/contextmenukey_e2e_test.go`).

`e.PointerType()` reads the event's `pointerType`, "" for an event that is
not a pointer event; `e.Button()` and `e.Buttons()` read `button` (0 the
main button, 2 the secondary one) and `buttons` (a bit per button held: 1,
2, 4; a pen's tip is 1) with the rule of the position reads: once, 0 where
the event has none. `e.CtrlKey()`, `e.ShiftKey()`, `e.AltKey()` and `e.MetaKey()` read the event's modifier keys, false where the event has none. A dialog of links closes on a plain click, while a modified click opens the link in another tab and the page stays: `if e.TargetMatches("#body a") && !e.CtrlKey() && !e.MetaKey() && !e.ShiftKey() { open.Set(false) }`. To bind a shortcut use `on.Keys("ctrl", "k")` (`docs/handleroptions.md`); these methods read the state inside a handler. A handler cannot wait for a later event, such as the
`pointerup` of a press: a long press is a signal that the press sets and the
release clears, and a timer that reads it (`docs/browsercalls.md`, "Waiting
a moment"):

```templ
<button { on.PointerDown(func() { held.Set(true); ui.After(600*time.Millisecond, func() { if held.Get() { menu.Set(true) } }) })... } { on.PointerUp(func() { held.Set(false) })... }>
```

A press restarts the pending timer of the same call site, so a quick second
press does not open the menu early.

`e.TargetMatches("button, a")` tells a click on a button or a link of a list
from a click on its empty space, with one handler on the list:

```templ
<ul { on.Click(func(e Event) { if e.TargetMatches("button, a") { picked.Set(true) } })... }>
```

It looks from the element the event started on, its target as the handler's
element sees it, up through its ancestors, to the handler's element, which
does not count: a list that matches the selector itself is no match. A click
inside a custom element's shadow root counts as a click on the custom
element (`e.TargetMatches("my-item")`); the shadow content (a `button` in
it) is not matched. In a handler of
`on.Window` or `on.Document` every ancestor counts. The browser matches
(`closest`) when the handler calls it: call it before the handler waits.
The selector is a constant string that is not empty (`the selector of
TargetMatches is a constant string that is not empty, as
e.TargetMatches("button, a")`); one the browser cannot parse makes the
handler fail there, reported in the console.

`e.TargetData(selector, name)` reads the row a click came from, with one
handler on a list whose rows any package may render:

```templ
<ul { on.Click(func(e Event) { picked.Set(e.TargetData("li", "key")) })... }>
	<li data-key="7"><button>Play</button></li>
</ul>
```

It finds the element as `TargetMatches` does, the nearest match, and returns
its attribute `data-NAME`: `"7"` for a click on the button, `""` for a click
on empty space of the list or on an `li` without `data-key`. In JavaScript it
is `e.targetData("li", "key")`. The name is a constant of lower-case letters,
digits and hyphens, so only `data-*` attributes are read (`the name of
TargetData is a constant of lower-case letters, digits and hyphens, as
e.TargetData("li", "track-id") for data-track-id`), and not one of the
framework's markers (`the name of TargetData may not start with ts- or
templstack-`); the selector follows the
rule of `TargetMatches`. `on.NotEditable`
(`docs/handleroptions.md`) is the fixed form for typing, which
also keeps `on.Prevent` from acting.

The methods that read the element (`Value`, `Checked`, `Open` and the scroll
and size methods) are refused in a handler of `on.Window` or `on.Document`,
which has no element; the pointer methods read the event and stand there
too.

`e.PreventDefault()` acts on the live event, not on the snapshot, so it
stands only where the event is still being handled: in the handler's own
body, also inside its `if` and `for` blocks, before the first procedure
`Call` or stream `Each` in source order, also when the wait is in another
branch (one that returns, or the `if` of an `else`) or in a loop that has
ended, and not in a loop that holds one. Anywhere else, such as a nested
function literal, it is rejected:

```
e.PreventDefault() would run after the event was handled: the handler waits for a procedure call, a stream, ui.CopyText or a resource read before it; call it first
e.PreventDefault() would run after the event was handled: a nested function literal may run at any time; call it in the handler's own body
e.PreventDefault() would run after the event was handled: the loop around it waits for a procedure call, a stream, ui.CopyText or a resource read, so a later pass comes after the wait; call it before the loop
```

`Event` is allowed only as the parameter of the literal that is the whole
expression. A nested function literal that declares one is rejected. On the
server the type exists so that templates type-check; its methods return zero
values and handlers never run there.

### Handlers of a flash or a failure

The function of `on.Flash` and `on.Failure` (`docs/triggers.md`) takes the
framework's value instead of an `Event`: `on.FlashMessage` (`Kind`, `Text`)
or `on.RequestFailure` (`Kind`, `Name`, `Status int`, `Reason`; `Status` 0
without an answer). In JavaScript it is an object with those fields, `Status`
a `BigInt`, a copy per handler; the parameter may be unnamed. It is a
handler: `Reset` and `Cancel` stand there, not in an `Effect` function of the
same type. `Dispatch` is refused there:
`rx.Dispatch needs the event of an element; on.Flash and on.Failure have none`.

## Shared handler functions

A template component may set a local variable once to a function literal and
use it from several of its handlers, triggers and `Effect` functions, also in
a children block: called in a handler's body, or given by name as the
handler (`docs/handlers.md`, "Shared handler functions"):

```templ
{{ choose := func() { chosen.Set(typed.Get()); typed.Set("") } }}
<input { Bind(typed)... } { on.KeyDown(choose, on.Keys("enter"), on.Prevent)... }/>
<input { on.KeyDown(func(e Event) { if e.Key() == "Enter" { e.PreventDefault(); choose() } })... }/>
```

A handler that calls one defines it, and every shared function it reaches
through it, once, at the start of its own body, in the order first reached.
Each handler carries its own copy (`sharedTwoB` below; `sharedCall`,
`sharedTwice`, `sharedChain` in `internal/transpile/shared_test.go`):

```js
(chosen, typed) => (e) => { const choose = () => { chosen.set(typed.get()); typed.set(""); }; if ((e.key() === "Enter")) { e.preventDefault(); choose(); } }
```

A name given as the handler translates as its literal written in place:
`on.Click(reset)` gives the entry of `on.Click(func() { count.Set(0) })`
(`TestSharedByName`). A handler that reaches no shared function is translated
as before.

The body runs at the handler's own level, under the rules of each handler
that reaches it: it may read and set signals, call procedures, read streams,
dispatch, navigate, use element references and forms, set optimistic values,
and call package functions and other shared functions declared before it
(`sharedDispatch`, `sharedPkgFunc`, `sharedHold`). In an `Effect` function it
may do what the effect function may (`sharedEffect`). Its parameters and its
result are value types, with at most one unnamed result; the function, its
parameters and its locals are no captures (`sharedLocal`, `sharedResult`).

- Waiting: a shared function that calls a procedure, reads a stream with
  `Each`, or calls a shared function that waits, waits; each call of it
  waits too, and the handler becomes `async` (`sharedSave`,
  `sharedSaveChain`). `e.PreventDefault()` after such a call, or in a loop
  that holds one, is rejected, as after a procedure call. A nested function
  literal may not call a shared function that waits or that sets an
  optimistic value. This is decided from the source, before the call is
  translated.
- The event: a shared function that takes an `Event` can only be given as the
  handler, `on.KeyDown(submit)`; a call `submit(e)` is rejected. Pass it what
  it reads instead, as `e.Value()`.
- Captures: what the body reads from outside is captured by each handler, at
  the place the handler is written, as for a literal written there: a
  variable assigned between two handlers passes the value it has at each
  (`show` in `internal/templgen/testdata/golden/sharedhandlers`; each pass of
  a loop has its own function, `sharedLoop`). A name of the body that means another variable at the
  handler (declared again in a block between them) is rejected; a local of
  the handler's own body with the same name does not count
  (`sharedOwnLocal`, `sharedLaterName`).
- The value is fixed: the variable must be set once, to a literal of its
  component, with `:=` or `var` and no named function type (a method of
  that type could change it). Since it never changes, Go code of the server that passes or
  calls it runs the same body, as ordinary Go that nothing compares with the
  browser.
- Floating-point products: a shared body runs as a handler, only in the
  browser, so no server render is compared with it; its products need no
  conversion (`sharedFloat`, `sharedFloatName`) and `*=` is accepted
  (`sharedTimes`; coherence case `sharedFloatAssign`).
- Values: `Text`, `Attr`, `Derived`, `Class`, `Style` and an `Effect`'s
  watched value cannot use a shared function. A value calls a package
  function with values instead.

A rejection inside a shared body is reported at the handler's use of the
function, the call or the name, in the form of package functions
(`internal/templgen/testdata/errors/sharedhandlers`):

```
shared.templ:32:21: in function upper: calling fmt.Sprint is not supported in a reactive expression (at shared.templ:31:34)
```

The rejections, with their tests in
`internal/transpile/testdata/rejected/shared.go`:

```
capturing fn of type func() is not supported in a reactive expression; a handler shares only a function variable set once to a function literal of its component
sharing function variable choose, which is assigned again, (at the assignment)
sharing function variable choose, whose address is taken, (at the &)
sharing function variable act of the named type rejected.Act is not supported in a reactive expression; declare it with := and a function literal
recursive function variable again, which calls itself directly or through another function,
calling variadic function add
label is a shared handler function: only handlers may use it; a reactive value may call a package function instead
using shared function label except to call it
parameter s of bump of type rx.Signal[int]
calling two, which returns more than one result,
calling submit, which takes an Event: give it to the handler as on.KeyDown(submit), or pass it what it reads, as e.Value()
e.PreventDefault() would run after the event was handled: save, called before it, waits for a procedure call, a stream, ui.CopyText or a resource read; call it first
calling save, which waits for a procedure call, a stream, ui.CopyText or a resource read, in a nested function literal
calling hold, which sets an optimistic value, in a nested function literal
in function choose: chosen names another variable at this handler; rename one of them
in function bad: reading a next to a call that may change it
```
