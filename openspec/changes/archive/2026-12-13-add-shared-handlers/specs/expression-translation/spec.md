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
- **THEN** translation fails, saying `save`, called before it, waits for a procedure call or a stream

#### Scenario: Shared function that waits later in a loop
- **WHEN** a handler writes `for i := 0; i < 2; i++ { e.PreventDefault(); save() }`, where `save` is a shared function that calls a procedure
- **THEN** translation fails, saying `save`, called in the loop around it, waits for a procedure call or a stream

#### Scenario: Shared function given as the handler
- **WHEN** `on.KeyDown(submit)` is translated, where `submit` is `func(e Event) { e.PreventDefault(); save.Call(text.Get()) }`
- **THEN** the call is accepted, as in a handler literal of the same body, and the result reports that the handler prevents

## ADDED Requirements

### Requirement: Shared functions travel with the handler
A handler that calls a shared function SHALL define it, and every shared
function it reaches through it, once, inside its own body, before its first
statement. Each handler SHALL carry its own copy. A handler given a shared
function as its function SHALL translate as the literal of that function
written in its place; a shared function used as a value SHALL NOT. The output of a handler that reaches no shared
function SHALL be unchanged.

#### Scenario: Called twice in one handler
- **WHEN** a handler calls `choose()` in both branches of an `if`
- **THEN** its output defines `choose` once and calls it twice

#### Scenario: Two handlers
- **WHEN** two handlers of a template call `choose`
- **THEN** each handler's output defines `choose`

#### Scenario: Given as the handler
- **WHEN** `on.Click(reset)` is translated, with `reset` declared as `func() { count.Set(0) }`
- **THEN** its output equals the output of `on.Click(func() { count.Set(0) })`

#### Scenario: Used as a value
- **WHEN** the value `label` of `Derived(ctx, label)` is translated, with `label` a shared function
- **THEN** translation fails, saying only handlers may use `label`

#### Scenario: Handler without shared functions
- **WHEN** a handler that reaches no shared function is translated
- **THEN** its output is byte-identical to the output before this change

### Requirement: Rules inside a shared function
A shared function's body SHALL be translated under the rules of each handler
that reaches it: what that handler's own body may do, it may do, and what it
may not, it may not. Its parameters and its result SHALL be value types, with
at most one result. The function itself, its parameters and its locals
SHALL NOT be captures; what it reads from outside SHALL be.

#### Scenario: Dispatch from a shared function
- **WHEN** a click handler calls `announce`, a shared function that calls `rx.Dispatch("item-added")`
- **THEN** the handler's output defines `announce` inside the handler's body, where it dispatches `item-added` through the handler's event view

#### Scenario: Signal parameter
- **WHEN** a handler calls `bump(count)`, with `bump` declared as `func(s Signal[int]) { s.Set(s.Get() + 1) }`
- **THEN** translation fails, naming the parameter `s` of `bump` and its type

#### Scenario: Evaluation order inside the body
- **WHEN** a shared function returns `a + f()`, where `a` is its local and `f` a literal of its own that assigns `a`
- **THEN** translation fails and the message starts with the function's name and names `a`

#### Scenario: Float products in a shared function
- **WHEN** `on.Click(scale)` is translated, with `scale` declared as `func() { x.Set(a.Get() * b.Get()) }` over `float64` signals
- **THEN** translation succeeds, the result lists no float products, and the generated form passes `scale` unchanged

#### Scenario: Locals are not captures
- **WHEN** a handler calls `choose`, which declares the local `v`
- **THEN** the capture list does not hold `v`

#### Scenario: Shared function not captured
- **WHEN** the handler `func() { choose() }` is translated, where `choose` is a shared function that reads `typed` and sets `chosen`
- **THEN** the capture list holds `typed` and `chosen`, in the order `choose` first uses them, and not `choose`

### Requirement: Shared functions that wait
A shared function that calls a procedure, reads a stream with `Each`, or
calls a shared function that waits, SHALL wait in the browser, and each call
of it SHALL wait for it to finish before the handler goes on. A nested
function literal SHALL NOT call a shared function that waits.

#### Scenario: Statement after the call
- **WHEN** a handler runs `save(); done.Set(true)`, where `save` calls a procedure
- **THEN** `done` is set after the procedure's answer, as in Go

#### Scenario: Waiting call in a nested literal
- **WHEN** a handler declares `later := func() { save() }`, where `save` calls a procedure
- **THEN** translation fails, saying `save` waits and cannot be called in a nested function literal

### Requirement: Optimistic values in shared functions
A shared function that calls `SetOptimistic`, or calls a shared function
that does, SHALL NOT be called from a nested function literal, as
`SetOptimistic` written there is refused. The refusal SHALL name the
function and say it sets an optimistic value.

#### Scenario: Optimistic value from a stream callback
- **WHEN** a handler calls `hold()` inside the callback of a stream's `Each`, where `hold` calls `likes.SetOptimistic(1)`
- **THEN** translation fails, saying `hold` sets an optimistic value and cannot be called in a nested function literal

#### Scenario: Optimistic value in the handler's body
- **WHEN** a handler calls `hold()` as a statement of its own body
- **THEN** translation succeeds and the output's definition of `hold` sets the value with the run the handler takes

### Requirement: Event parameter of a shared function
A shared function with an `Event` parameter SHALL be accepted only as a
handler's function. A call of it SHALL be rejected with a message that
gives it to the handler as its function or passes it what it reads from
the event.

#### Scenario: Calling a function that takes the event
- **WHEN** a handler writes `func(e Event) { submit(e) }`, with `submit` a shared function of type `func(Event)`
- **THEN** translation fails at the call, naming `submit` and showing `on.KeyDown(submit)`

### Requirement: Rejections in a shared function are reported at the use
A rejection found in the body of a shared function SHALL be reported at the
handler's use of the function, the call or the name given as the handler,
with a message that names the function, the rejected construct and the
construct's position in the template. Every handler that reaches the
function SHALL report its own error.

#### Scenario: Unsupported call in a shared function
- **WHEN** two handlers call `choose`, whose body calls `strings.ToUpper`
- **THEN** generation fails at each call of `choose`, and each message starts with `in function choose:`, names `strings.ToUpper` and gives its line in the template

#### Scenario: Error in a function reached through another
- **WHEN** a handler calls `choose`, which calls the shared function `clear`, whose body calls `strings.ToUpper`
- **THEN** generation fails at the handler's call of `choose`, and the message starts with `in function clear:`

#### Scenario: Error in a function given as the handler
- **WHEN** a template writes `on.Click(choose)`, whose body calls `strings.ToUpper`
- **THEN** generation fails at `choose` in the handler's call, and the message starts with `in function choose:`
