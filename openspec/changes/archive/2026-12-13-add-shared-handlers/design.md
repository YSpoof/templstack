# Design

## Context

See `proposal.md` for the motivation. The current state that shapes the
approach:

- A handler `{ on.Click(fn, opts...)... }` is rewritten in
  `internal/templgen/handlers.go` to `OnRef`, `HandlerRef` or
  `ActiveHandlerRef(ctx, ..., "key.N", fn, captures...)`. The generator
  translates `fn` with `transpile.Expr`, adds the result to the file's
  table, wraps the float products of `fn`'s text (`wrapped`, `value.go`),
  and writes the captures' Go expressions at the marker call. Before that it
  inspects `fn`'s syntax: `preventsDefault` and, inside `on.Window` and
  `on.Document`, `readsNoElement`. Triggers (`triggers.go`, `on.Leave`
  included) follow the same path with `TriggerRef`.
- A marker used as a value is rejected (`rewrite.go`, `usedAsValue`), and
  must stay so: the generator needs the element.
- `on.Handler` is `func() | func(rx.Event)`, so `on.Click(choose)` with
  `choose` a `func()` variable type-checks. So do `Derived(ctx, label)`
  (`rx/derived.go`, `T any`) and `Effect(choose, ...)` (`rx/effect.go`).
  Today the translator rejects all of them: `choose` is a capture of
  function type (`capture`, `expr.go`).
- Templ compiles a component to a top-level Go function, and the children
  block of a component call (`@Card() { ... }`) to a function literal inside
  it (`examples/components/app_templ.go`). A local of the component is
  visible in that literal.
- Package functions (`funcs.go`) use translator state that means "inside a
  package function": `current()` and `chain`. With it set, `packageVar`
  refuses every capture, `dispatchCall` refuses `Dispatch`, `binary` and
  `fieldUpdate` refuse float products and `*=`, and `define` sets `callPos`
  when the chain is empty. `checkOrder` runs on the root (`Expr`) and on
  each package function (`define`). `panickingFunc` (`order.go`) decides a
  property of a function by a memoized syntax walk.
- Four constructs depend on the literal depth: a procedure `Call`
  (`proc.go`), a stream `Each` (`stream.go`), `PreventDefault`
  (`prevent.go`) and `SetOptimistic` (`optimistic.go`): each is refused in
  a nested literal. `waitsBefore` and `waitingLoop` (`prevent.go`) scan the
  root's syntax when `PreventDefault` is translated.
- The implicit pass (`implicit.go`, `reactive`) reports a translation error
  for `{ expr }` only when `expr` itself reads state; otherwise it leaves the
  text to templ, rendered once.
- The coherence harness (`internal/coherence/discover_test.go`) knows a case
  literal translated whole, and a literal whose body is exactly `return x`.
- A handler's Go code never runs on the server: the server only passes the
  function value into the generated form.

## Goals / Non-Goals

**Goals:**

- Write handler logic once per component and run it from several handlers,
  on different events and with different options.
- Keep every per-element check of the generator exact.
- Keep the output of every existing template byte-identical.

**Non-Goals:**

- A handler marker as a value, or a function that crosses a component
  boundary.
- Shared functions in reactive values. A value calls a package function.
- A shared function given by name as an `Effect` function (only called
  from one).
- One copy per file instead of per handler (decision 12).

## Decisions

### 1. A plain local function variable, recognized at its use

The author writes Go: `{{ choose := func() { ... } }}`. A handler that names
`choose`, by calling it or by giving it as its function, makes it a shared
function. Recognition is by the variable's declaration, found through
`info.Defs` in the package's files: a short variable declaration or a `var`
with one name and one function literal, inside a function. Any local of the
same generated component function qualifies, also when the handler stands
in a children block, which is a function literal inside it; Go's scoping
decides visibility. The enclosing function, for every walk below, is the
outermost function declaration or literal that holds the declaration (the
component function in a template; the case literal in a coherence case).

Alternative refused, (b) a marker `on.Func(func() { ... })`: the only
function of `on` that is not a spread, against "One handler form"; a
generic identity function with its own rewrite; and no place to check that
(a) lacks. Package functions are recognized without a marker too.

Alternative refused, (c) signal parameters for package functions: a hidden
`Get` would make a value reactive through a body in another file, a hidden
`Set` would let a value write state, and the order check would treat every
such call as changing variables. Package functions stay pure.

Alternative refused: only locals of the function whose body holds the
handler. A children block would then refuse a function of its own
component.

### 2. The value is fixed

A shared function must get its value once. The translator walks the whole
enclosing function once per variable, memoized, and refuses the variable
when any of these names it (`info.Uses` or `info.Defs` equal to the
variable, other than its declaration):

- an `AssignStmt` with `=`, as `choose = f` or `choose, x = f, 1`;
- an `AssignStmt` with `:=` that redeclares it, as `choose, n := g, 1`
  (go/types records `choose` in `Uses`);
- a `RangeStmt` with `=`, as `for _, choose = range fns`;
- a unary `&choose`;

anywhere in the function, also inside a `{{ }}` closure or another literal.
Messages (each followed by ` is not supported in a reactive expression`):

| Rejected | Construct text |
| --- | --- |
| Not set once to a function literal (a parameter, a call result, a package variable, two names in one declaration) | today's whole message (`capturing choose of type func() is not supported in a reactive expression`), followed, in a function-literal root only, by `; a handler shares only a function variable set once to a function literal of its component` |
| Assigned again (all forms above but `&`) | `sharing function variable choose, which is assigned again,`, `At` = the assignment |
| Address taken | `sharing function variable choose, whose address is taken,`, `At` = the `&` |

Since the variable never changes, the body the generator translated is the
one the variable holds wherever it goes: passing `choose` to Go code, or
calling it during the server render, runs that same body as ordinary Go,
which nothing compares with the browser. Recursion cannot occur: a literal
cannot name its own variable in its `:=`, and reassignment is refused. A
shared function may call another declared before it.

### 3. Two entry points: a handler given by name is a handler

`transpile.Expr(fset, info, files, expr)` keeps its contract: a shared
function used as a value (`Derived(ctx, label)`, `Effect(choose, ...)`,
`Text(label)`) is refused (decision 9). A new entry point,
`transpile.Handler(fset, info, files, use *ast.Ident)`, is called only by
the handler path (`handlers.go`) and the trigger path (`triggers.go`) when
their function argument is an identifier. It resolves `use` to its shared
literal, refuses anything else with the messages of decision 2, and
translates the literal as the root. Its output is the output of the same
literal written in place, so `PreventDefault`, `Dispatch`, waiting and the
event parameter follow the root rules unchanged. The generator resolves the
same name to the literal for `preventsDefault` and `readsNoElement`, and
keeps writing the name as the Go function value of the generated form.

Each use gets its own table entry, even for the same function: merging
equal entries would change existing templates that have two equal handlers.

Alternative refused: `Expr` turning a name into its literal. `Derived` and
`Effect` take `T any`, so the function would be silently accepted as a
value.

### 4. Its own state, apart from package functions

Shared bodies keep a separate stack, `shared []*types.Var` (outermost
first), and never touch `current()` or `chain`. So a shared body may
capture, dispatch and multiply floats as a handler does; inside it, a call
of a package function still pushes `chain`, and that function's rules
apply there.

- Prefix: `fail` takes the innermost name of the two stacks; a package
  function called from a shared body is the innermost. In a chain `choose`
  → `clear`, an error in `clear` reads `in function clear: ...`, as for
  package functions.
- Position: `callPos` is set once, at the root's use of the outermost
  function reached (the call in the handler body, or the name given as the
  handler), when both stacks are empty. `define` of a package function
  sets it only when both stacks are empty, so a package function called
  from a shared body keeps the root's position.
- `At` is the construct's position, in the same template.

Alternative refused: reusing `chain` for shared functions. `packageVar`
would refuse every capture, `Dispatch` would be refused, products and `*=`
rejected, and `callPos` overwritten with a position inside the shared body.

### 5. Placement: inside the handler's body, one copy per handler

A handler that calls shared functions gets, at the start of its body, one
`const` definition per shared function it reaches, in the order first
reached:

```js
(chosen, typed) => (e) => { const choose = () => { chosen.set(typed.get()); typed.set(""); }; if (...) { e.preventDefault(); choose(); } }
```

There the definitions see the handler's event view and run, which
`Dispatch` and `SetOptimistic` in a shared body need, and the captures,
which are parameters of the outer function. Arrow functions bound with
`const` may refer to one another in any order: none runs before the
handler's first statement. While it translates a shared body, the
translator switches its range to the shared literal, so the body's
parameters and locals are not captures. Package functions stay in `t.defs`
at the capture level.

Alternative refused: definitions at the capture level. They would not see
the event view or the run.

### 6. The body is held to the handler's rules

A shared body is translated at the handler's own level (`literals` as for
the root literal's body), not as a nested literal, so it may do what the
handler that reaches it may: procedures, streams, `Dispatch`, navigation,
refs, forms, optimistic values, package and shared functions. In an
`Effect` function it may do what an effect function may; `Dispatch` is
refused there as in the effect function's own body. Literals inside the
shared body follow the nested-literal rules.

Parameters and the result: value types only, at most one unnamed result. A
signal or function parameter is refused
(`parameter s of bump of type rx.Signal[int]`): the caller passes values.

Order: when a shared function is defined, `checkOrder` runs on its literal,
with the statement walk and the literal as the outermost literal, as for a
package function body; so `a + f()` inside it is checked as in a handler.
At the call site a call of a shared function is a call of a function value
(`valueCall`).

### 7. Waiting and optimistic values: decided from syntax, before the call

Two properties of a shared function are decided by a memoized walk of its
literal's syntax, following calls of other shared functions, as
`panickingFunc` does for package functions (in-progress counts as "no"):

- waits: a procedure `Call`, a stream `Each`, or a call of a shared
  function that waits;
- sets an optimistic value: a `SetOptimistic`, or a call of a shared
  function that does.

They are known before the function is defined, so they are right wherever
asked. A waiting function is defined `async`, each call becomes
`(await choose())`, and the handler becomes `async`. `waits` in
`prevent.go` also counts a call of a waiting shared function, so
`waitsBefore` and `waitingLoop` see it also when the call comes later in
the source: `for i := 0; i < 2; i++ { e.PreventDefault(); save() }` is
rejected. A call from a nested literal (a literal inside the handler, or
the callback of `Each`) is refused for each property, as the construct
written in place is:

- `e.PreventDefault() would run after the event was handled: save, called before it, waits for a procedure call or a stream; call it first`
  (in a loop: `... save, called in the loop around it, waits ...; call it before the loop`);
- `calling save, which waits for a procedure call or a stream, in a nested function literal`;
- `calling hold, which sets an optimistic value, in a nested function literal`.

Alternative refused: deciding from the translation. `waitingLoop` runs
when `PreventDefault` is translated, before a later call has defined the
function.

### 8. The event: only through the handler

A shared function with an `Event` parameter is accepted only when given as
the handler (decision 3). A call of it is refused: passing the event would
store it, and `PreventDefault` inside it could not be placed against the
caller's waits. Message:
`calling submit, which takes an Event: give it to the handler as on.KeyDown(submit), or pass it what it reads, as e.Value()`.

### 9. Only roots that are function literals

A shared function is accepted where the root is a function literal
(handlers, triggers, `on.Leave`, `Effect` functions) or through `Handler`.
In any other root, a use is refused:
`choose is a shared handler function: only handlers may use it; a reactive value may call a package function instead`.
`Effect` functions are accepted: the translator already gives them the
rules of a root literal.

Implicit reactive text: `{ label() }`, whose own expression reads no
state, is left to templ today, rendered once, and the translation error is
dropped. The implicit pass gains one check: when the translation fails and
the expression calls a shared function whose body reads state (the
pass's `readsState` on the shared literal), it warns with the existing
text, `reads state but is rendered once on the server`, followed by
`; it calls choose, a shared handler function, which a reactive text cannot call; call a package function with the values instead`.
When the expression reads state itself, the error is reported as today.

### 10. Captures as an in-place literal; shadowing refused

A shared function's captures are passed by the handler's generated form,
as Go expressions written at the marker call, exactly as an in-place
literal's are: their values are read when the handler is rendered. A
variable named by the function and assigned between handlers (declared
before a loop, assigned in it) is passed with its value at each handler,
as an in-place literal would get it.

A name could mean another variable at the marker call: `chosen` declared
again in a block between `choose` and the handler. When a capture or field
path (`addCapture`, `capturePath` in `path.go`) is recorded inside a shared
body, the translator looks the first name of its Go expression up in the
scope that encloses the root expression (`Pkg().Scope().Innermost` at the
root's position; for a literal root, the parent of the literal's own
scope), which is where the captures are written, and refuses another
object:
`in function choose: chosen names another variable at this handler; rename one of them`.
A local of the handler literal with the same name is not seen there, so
`on.Click(func() { chosen := 1; _ = chosen; choose() })` is accepted. In a
loop, each pass declares its own function and variables.

### 11. Floating-point products are not wrapped

A shared body never adds products to `JS.FloatProducts`, also when it is
the root through `Handler`; it needs no conversion, and `*=` is accepted.
So `wrapped` gets no position outside the text it copies (a position in
the shared body, measured from the name, would give negative offsets and a
panic in `apply`).

Why this is safe: the wrapping exists so the server's render of a reactive
value agrees with the browser to the last bit. A shared function runs as a
handler only in the browser. Go code of the server that also calls it
(decision 2) computes a server value that nothing compares with a browser
run; it is ordinary Go, with Go's own rounding, like any server code.

Alternative refused: the rule of package functions (`float64(...)`, no
`*=`). It protects a comparison that does not exist here.

### 12. Size

Every handler carries a copy of each shared function it reaches. Threshold
as in decision 1 of the archived `add-expression-functions`: the shared
table follow-up opens when 50 handlers reaching one realistic shared
function add more than 100 KiB raw or 10 KiB gzip to `exprs.js`. Task 5.2
measures the example's function and records the numbers here. A function
given by name adds nothing: its entry is the literal.

Measured (task 5.2): the example's definition,
`const choose = () => { choice.set(draft.get()); draft.set(""); };`, adds
to the expression table, against the same handlers calling `choose()`
without it:

| Calling handlers | Raw | Gzip (level 9) |
| --- | --- | --- |
| 1 | 66 B | 35 B |
| 10 | 660 B | 42 B |
| 50 | 3300 B | 49 B |

At 50 handlers that is 3.2 KiB raw and under 0.1 KiB gzip, far below the
100 KiB and 10 KiB of the threshold: the shared table follow-up stays
closed. Handlers that differ compress less well than these equal ones;
the raw figure bounds them.

### 13. Output unchanged

The new paths start only for a function variable declared outside the
root, which today ends in a rejection, or for an identifier given to a
handler or trigger, which today ends in the same rejection. Every accepted
expression of today takes the old path. Proof: the goldens under
`internal/transpile/testdata` and `internal/templgen/testdata` unchanged,
and `TestCommittedCodeIsCurrent` (`cmd/templstack`), which generates every
example and the integration application in memory and compares them with
the committed files, passing before any example is edited (task 3.5).
Warnings are not output; decision 9's warning is new only where a template
already calls a function variable that reads state.

### 14. Coherence: a new case shape

The harness gets a third shape: a case literal whose body is declarations
followed by `return func(...) { ... }`. The returned literal is the
expression under test, with the case literal's parameters as captures and
its declarations as shared functions. The Go side calls the case literal
with the inputs and then the returned function; JavaScript runs the
translation of the returned literal. "Two handlers" is two cases with the
declaration copied. Since the enclosing function of decision 1 is the
outermost literal, the case literal plays the component.

## Risks / Trade-offs

- [Copies grow `exprs.js`] → Measured in task 5.2.
- [Errors repeat per handler] → Each names the function and its template
  line.
- [Waiting hidden behind a call] → A waiting call counts for
  `PreventDefault`, nested literals and `async`; documented.
- [Captures read at the handler, not by reference] → Same as an in-place
  literal; documented with the loop example.
- [New warning in existing templates] → Only where a function variable
  reading state is called in text, which renders once already.

## Migration Plan

Additive. Templates that use no shared function generate the same bytes.
Rollback is reverting the change.

## Decisions taken by the owner

- Shared functions are allowed in `Effect` functions (called, not given by
  name).
- The `Event`-parameter rule stays narrow: such a function is only given
  as a handler.
