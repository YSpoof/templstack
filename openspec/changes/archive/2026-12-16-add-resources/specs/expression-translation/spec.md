## ADDED Requirements

### Requirement: Translating resource reads
A resource of package `ui` SHALL be captured with code and descriptor `q`.
`q.Get(ctx, args...)` SHALL be `q.get(args...)`, reactive even with
constant arguments; in a handler or an Effect function, in the root
literal's own body, it SHALL be `(await q.fetch(run$, args...))`, which makes
the literal async and takes the run. The context, `ctx` or
`templstackref.Consumed(ctx)`, SHALL be checked and never captured.

#### Scenario: A read in a text
- **WHEN** `posts.Get(ctx, page.Get())` is translated
- **THEN** the result is `(posts, page) => posts.get(page.get())`, codes `qs`, types `["q","si"]`, and reactive

#### Scenario: Constant arguments
- **WHEN** `quote.Get(ctx).Title` is translated
- **THEN** the result is `(quote) => quote.get().Title` and reactive

#### Scenario: The generator's consumer form
- **WHEN** `posts.Get(templstackref.Consumed(ctx), page.Get())` is translated
- **THEN** the result is the one of `posts.Get(ctx, page.Get())`

#### Scenario: A read in a handler
- **WHEN** the handler `func() { label.Set(quote.Get(ctx).Title) }` is translated
- **THEN** the result is `(label, quote) => async (e$, run$) => { label.set((await quote.fetch(run$)).Title); }`

#### Scenario: A procedure call and a resource read
- **WHEN** the handler `func() { count.Set(double.Call(pair.Get(ctx, count.Get(), "a"))) }` is translated
- **THEN** the result is `(count, double, pair) => async (e$, run$) => { count.set((await double.call((await pair.fetch(run$, count.get(), "a"))))); }`, codes `spq`

#### Scenario: An Effect
- **WHEN** an Effect's compute expression is `quote.Get(ctx).ID + page.Get()` and its function `func(v int) { posts.Refresh(); count.Set(pair.Get(ctx, v, "x")) }`
- **THEN** they translate to `(quote, page) => $.add(quote.get().ID, page.get())` and `(posts, count, pair) => async (v, run$) => { posts.refresh(); count.set((await pair.fetch(run$, v, "x"))); }`

### Requirement: Resource refresh, state and order
`q.Refresh()` SHALL be translated to `q.refresh()`, not awaited, only where
a shard's `Refresh` is accepted; `Pending()` and `Failed()` SHALL be
translated as a procedure's. In a handler a resource read SHALL count as a
call that waits, for the evaluation order and for `e.PreventDefault()`;
elsewhere it SHALL order as a signal's `Get`.

#### Scenario: Refresh outside a handler
- **WHEN** an expression calls `rows.Refresh()` in a literal called in place
- **THEN** translation fails: refreshing a resource outside a handler

#### Scenario: Division beside a read in a handler
- **WHEN** the handler `func(d int) { count.Set(10/d + rows.Get(ctx, d)) }` is translated
- **THEN** translation fails: integer division beside a call, && or || that Go runs first

#### Scenario: Division beside a read in an expression
- **WHEN** `10/n + pair.Get(ctx, 1, "a")` is translated
- **THEN** the result is `(n, pair) => $.add($.div(10n, n), pair.get(1n, "a"))`

### Requirement: Refused resource uses
Creating a resource, a `Get` in a nested literal of a handler, a `Get` in
the body of a called package function, another context, the resource used
as a plain value and a result type without a browser form SHALL each be
rejected with a message naming it.

#### Scenario: A nested literal
- **WHEN** a handler reads a resource in a function literal of its own
- **THEN** translation fails: reading a resource in a nested function literal

#### Scenario: Another context
- **WHEN** `rows.Get(context.Background(), 1)` is translated
- **THEN** translation fails: passing a context other than the component's ctx to a resource

#### Scenario: A called function
- **WHEN** an expression calls a package function whose body reads a resource
- **THEN** translation fails: reading a resource inside a called function

#### Scenario: Creating a resource
- **WHEN** an expression calls `ui.NewResource0`
- **THEN** translation fails: creating a resource

#### Scenario: A plain use
- **WHEN** a handler writes `r := rows`
- **THEN** translation fails: using the resource rows except to call Get, Pending, Failed or Refresh

## MODIFIED Requirements

### Requirement: Translating PreventDefault
`e.PreventDefault()` SHALL be translated to `e.preventDefault()` on the
handler's event view, and the result SHALL report that the handler prevents.
It SHALL be accepted only as a statement of the root handler literal's own
body, also inside its `if` and `for` blocks, after no call that waits,
resource reads included, in source order, and
in no loop that holds one. Each other place SHALL be rejected with a message
that it would run after the event was handled.

#### Scenario: Before a procedure call
- **WHEN** the handler `func(e Event) { e.PreventDefault(); count.Set(double.Call(1)) }` is translated
- **THEN** the result is `(count, double) => async (e) => { e.preventDefault(); count.set((await double.call(1n))); }`

#### Scenario: After a procedure call
- **WHEN** a handler calls `double.Call(1)` and then `e.PreventDefault()`
- **THEN** translation fails, saying `e.PreventDefault()` would run after the event was handled

#### Scenario: After a resource read
- **WHEN** a handler reads `rows.Get(ctx, 1)` and then calls `e.PreventDefault()`
- **THEN** translation fails, saying the handler waits for a procedure call, a stream, ui.CopyText or a resource read before it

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
- **THEN** translation fails, saying `save`, called before it, waits for a procedure call, a stream, ui.CopyText or a resource read

#### Scenario: Shared function that waits later in a loop
- **WHEN** a handler writes `for i := 0; i < 2; i++ { e.PreventDefault(); save() }`, where `save` is a shared function that calls a procedure
- **THEN** translation fails, saying `save`, called in the loop around it, waits for a procedure call, a stream, ui.CopyText or a resource read

#### Scenario: Shared function given as the handler
- **WHEN** `on.KeyDown(submit)` is translated, where `submit` is `func(e Event) { e.PreventDefault(); save.Call(text.Get()) }`
- **THEN** the call is accepted, as in a handler literal of the same body, and the result reports that the handler prevents

#### Scenario: After ui.CopyText imported with a dot
- **WHEN** a file imports `ui` with a dot and a handler calls `CopyText("x")` and then `e.PreventDefault()`
- **THEN** translation fails, saying `e.PreventDefault()` would run after the event was handled
