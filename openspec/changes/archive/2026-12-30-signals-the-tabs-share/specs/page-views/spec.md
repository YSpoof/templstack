# Spec Delta

## MODIFIED Requirements

### Requirement: A page signal written where it is used
A page signal (`Query`, `QueryFlag`, `LocalStorage`, `SessionStorage`, `Memory`,
`Broadcast`, `Leader`, `Snapshot`) written inside an expression at page level, where the page evaluates
it exactly once and unconditionally, SHALL be declared by the page's view under a
generated name right before the statement that uses it, as a declaration
`{{ x := Query(ctx, …) }}` would be, and the page SHALL keep its view. The name
is the call's key when that is a constant Go identifier, else the function's
name with a lower-case first letter, and a call nested in another's initial is
declared first; a key written inline twice in one render is refused at generation
(capability `url-state`, requirement "Keys of URL state"). The server
evaluates the call where it stands, in the same order among the page's
statements. The places where the page evaluates the call exactly once are: a
component's argument, a component value's argument, a read (`.Get()`) in a
statement, a `switch` tag of a
static switch, a `range` operand and an int range of a static loop,
`templ.Raw`, the first condition of a static `if`, a conditional attribute's
condition, the arguments of `If`, a shard's arguments, a class
`templ.KV`, a spread's value and the initial value of another page signal.
What a declared signal makes the view stop at, written inline stops it the same
way: a signal given to a helper (`offset(Query(ctx, "off", 1))`) or held by a
struct's field (`options{Step: Query(ctx, "step", 1)}`) stops with the stop of
the declared one (`parameter p of offset of type rx.Signal[int] is not supported
in a reactive expression`; `composite literal of type ... with the field
options.Step of type rx.Signal[int] is not supported in a reactive expression`).

A page signal written in a position the page evaluates not exactly once SHALL
stop the view, with a stop of class `query`, `storage` or `snapshot` that says
to declare it at page level: `calls NAME where the page evaluates it not exactly
once (the right of && or ||, an else if, a case, a loop, a branch, a
component's children, a shard's fallback): declare it at page level, {{ x :=
NAME(ctx, …) }}, and use x there`. Those positions are the right of `&&` and
`||`, the condition of an `else if`, a `case` value, a loop's condition, post
statement and body, the body of an `if` or `switch` (an `else` and a `case`
included), the `Then` and `Else` of a conditional attribute, the children of a
component and a shard's fallback. Inside a block, which renders again in the
browser, it SHALL stop as a declaration there does (`declares NAME inside a
block, which renders again in the browser: declare it at page level`). In a
function literal, in the initial statement of an `if` or a `switch`, the
translator SHALL refuse it (`calling NAME is not supported in a reactive
expression`). Read directly in a text, in a bool attribute, in the attribute of
a child of `ui.Head` or in the value of an attribute of a conditional
attribute's `Then` or `Else`, it SHALL be refused at generation with `calling
NAME is not supported in a reactive expression`, as before.

A render key SHALL be judged for an inline call as for a declared one
(capability `url-state`, requirement "Render keys"): the keys the page's view
declares with `true` are those the server's code marks with `RenderKey`.

#### Scenario: Given to a component, read in a statement, a flag, a storage signal, a default
- **WHEN** a page writes `@shown(Query(ctx, "page", 1))`, `{{ q := Query(ctx, "q", "").Get() }}`, `@flag(QueryFlag(ctx, "all"))`, `@shown(LocalStorage(ctx, "size", 3))` and, after `{{ base := Query(ctx, "base", 2) }}`, `@shown(Query(ctx, "from", base.Get()))`
- **THEN** the page has a view that declares `v_page` with `$.query(b, ("page"), "i", (1n))` right before the component call that reads it, `v_q` before the statement, `v_all` with `$.queryFlag`, `v_size` with `b.stored("l", ...)` and `v_from`, whose initial reads `base` (`internal/templgen` `TestInlinePageSignals`, `testdata/inlinequery/inlinequery.golden`: `Inline`)

#### Scenario: Two calls of one key
- **WHEN** a page writes `@shown(Query(ctx, "i", 1))` twice
- **THEN** generation fails at the second, `page.templ:21:9: Query declares the key "i" a second time in this render (first by Query at 20:9), ...`, the view declaring no second signal (`internal/templgen` `TestKeyDeclaredTwice`, `testdata/keytwice/page.templ`: `Inline`)

#### Scenario: Storage, memory and snapshot
- **WHEN** a page writes `@shown(SessionStorage(ctx, "tab", 1))`, `@shown(Memory(ctx, "mem", 2))` and `@shown(Snapshot(ctx, "snap", 3))`
- **THEN** the page has a view that declares each before the component call that uses it, `v_tab` with `b.stored("t", ...)`, `v_mem` with `b.stored("m", ...)` and `v_snap` with `b.snapshot(...)` (`internal/templgen` `TestInlinePageSignals`, `testdata/inlinequery/inlinequery.golden`: `Kept`)

#### Scenario: A component's own body
- **WHEN** a page renders `@own()`, whose body writes `@shown(Query(ctx, "own", 1))`
- **THEN** the page's view declares `v_own` with `$.query(b, ("own"), "i", (1n))` right before the call that uses it, the component's body being its own place (`internal/templgen` `TestInlinePageSignals`, `inlinequery.golden`: `OwnPlace`)

#### Scenario: A render key on the server and in the view
- **WHEN** the page `Inline` writes `@shown(Query(ctx, "page", 1))`, which reads its parameter in markup only, and `{{ q := Query(ctx, "q", "").Get() }}`, a read in a statement
- **THEN** the server's code writes `templstackref.RenderKey` around `q` alone, and the view declares `q` alone with `true`, as `{{ q := Query(ctx, "q", "") }}` and its read would (`internal/templgen` `TestInlinePageSignals`)

#### Scenario: The keys listed, the server's and the view's
- **WHEN** `templstack generate -explain` and the view's declarations are compared over every route tree and fixture of the repository
- **THEN** the keys the views pass `true` for are those the server marks and those listed, an inline call among them; the page `Order`, which gives `Query(ctx, "step", 1)` to `orderBody`, has a view (`cmd/templstack` `TestRenderKeysAsListed`; `TestExplainRenderKeys`, `testdata/explain_renderkeys.golden`: `/order` is `SSR+CSR`)

#### Scenario: A helper's argument and a struct's field
- **WHEN** a page writes `offset(Query(ctx, "off", 1))` and another `options{Step: Query(ctx, "step", 1)}`, whose field is a `Signal[int]`
- **THEN** each stops with the stop its declared form (`{{ page := Query(ctx, "off", 1) }}` then `offset(page)`; `{{ step := Query(ctx, "step", 1) }}` then `options{Step: step}`) stops with, the helper's `parameter p of offset of type rx.Signal[int] is not supported in a reactive expression`, the struct's `composite literal of type ... options with the field options.Step of type rx.Signal[int] is not supported in a reactive expression` (`internal/templgen` `TestInlinePageSignals`, `inlinequery.golden`: `Helper`, `HelperDeclared`, `Field`, `FieldDeclared`)

#### Scenario: Inside a block
- **WHEN** a page writes `@shown(Query(ctx, "page", 1))` inside an `if` over a `State`
- **THEN** its verdict is `declares Query inside a block, which renders again in the browser: declare it at page level`, as for a declaration there (`internal/templgen` `TestInlinePageSignals`, `inlinequery.golden`: `Blocked`)

#### Scenario: The right of && and ||
- **WHEN** a page writes `{{ and := ok && QueryFlag(ctx, "and").Get() }}` and `{{ or := ok || QueryFlag(ctx, "or").Get() }}`
- **THEN** its verdict is `calls QueryFlag where the page evaluates it not exactly once (the right of && or ||, ...): declare it at page level, {{ x := QueryFlag(ctx, …) }}, and use x there` at the first, and the second is a stop of class `query` as well (`internal/templgen` `TestInlinePageSignals`, `inlinequery.golden`: `Partial`)

#### Scenario: Evaluated once: a switch tag, a range operand, a nested default, If's arguments, a computed key
- **WHEN** a static `switch` is over `Query(ctx, "tab", 1).Get()`, a static `for _, r := range first(Query(ctx, "rows", 2).Get())`, a page writes `@shown(Query(ctx, "a", Query(ctx, "b", 0).Get()))`, `If(ok, Query(ctx, "if", 1).Get(), 0)` and `@shown(LocalStorage(ctx, "seen:"+id, 0))`
- **THEN** each page has a view that declares the signal before its statement: `v_tab`, `v_rows`, `v_b` before `v_a`, a signal named `query` for the key `if` (not a Go identifier) and `localStorage` for the computed key (`internal/templgen` `TestInlinePageSignalPositions`, `testdata/inlinequerypos/inlinequerypos.golden`: `SwitchTag`, `ForRange`, `Nested`, `Chosen`, `ComputedKey`)

#### Scenario: Evaluated once: more positions
- **WHEN** a page writes a static `if` over `QueryFlag(ctx, "first").Get()`, a conditional attribute whose condition is `QueryFlag(ctx, "cond").Get()`, `@results.Defer(Query(ctx, "q", ""), nil)`, `@wrap(shown(Query(ctx, "cv", 1)))`, `templ.KV("on", QueryFlag(ctx, "kv").Get())` in a class, `templ.Attributes{"data-x": Query(ctx, "sp", "").Get()}...` in a spread, a static `for i := range Query(ctx, "ir", 2).Get()` and `@templ.Raw(Query(ctx, "raw", "").Get())`
- **THEN** each page has a view that declares the signal before its statement, the `Raw` one as a render key (`true`), and the shard's argument as the island's argument (`internal/templgen` `TestInlinePageSignalMorePositions`, `testdata/inlinequerymore/inlinequerymore.golden`: `FirstIf`, `CondAttr`, `ShardArg`, `ComponentValue`, `ClassKV`, `Spread`, `IntRange`, `Raw`)

#### Scenario: An else if, a case, a loop
- **WHEN** a static page writes `QueryFlag(ctx, "elif").Get()` as an `else if` condition, `Query(ctx, "want", 1).Get()` as a `case` value, `Query(ctx, "n", 2).Get()` in a loop's condition, or `@shown(Query(ctx, "row", 1))` in a loop's body
- **THEN** each page's verdict is the stop `calls NAME where the page evaluates it not exactly once ... declare it at page level ...` at the call (`internal/templgen` `TestInlinePageSignalPositions`, `inlinequerypos.golden`: `ElseIfStatic`, `SwitchCase`, `ForCond`, `LoopBody`)

#### Scenario: A branch, children, a conditional attribute's branches, a shard's fallback
- **WHEN** a page writes `@shown(Query(ctx, "body", 1))` in an `if` body, `@shown(Query(ctx, "else", 1))` in an `else`, `@shown(Query(ctx, "case", 1))` in a `case` body, `@shown(Query(ctx, "child", 1))` in the children of `@frame()`, `Query(ctx, "then", "").Get()` in a spread in a conditional attribute's `Then` (and its `Else`), and `shown(Query(ctx, "fb", 1))` as the fallback of `@results.Defer(...)`
- **THEN** each page's verdict is that stop, at the call (`internal/templgen` `TestInlinePageSignalPositions`, `inlinequerypos.golden`: `IfBody`, `Children`; `TestInlinePageSignalMorePositions`, `inlinequerymore.golden`: `ElseBody`, `CaseBody`, `CondAttrThen`, `Fallback`)

#### Scenario: A function literal and an initial statement
- **WHEN** a page writes `Query(ctx, "lit", 1).Get()` in a function literal, or `Query(ctx, "init", 1).Get()` in the initial statement of an `if`, or `Query(ctx, "sinit", 1).Get()` in that of a `switch`
- **THEN** the page's verdict is the translator's `calling Query is not supported in a reactive expression` (`has an expression the browser cannot run: ...` for the literal, `has an initializer the browser cannot run: ...` for the initial statements) (`internal/templgen` `TestInlinePageSignalPositions`, `inlinequerypos.golden`: `FuncLit`; `TestInlinePageSignalMorePositions`, `inlinequerymore.golden`: `IfInit`, `SwitchInit`)

#### Scenario: Refused at generation
- **WHEN** a page reads `Query(ctx, "q", "").Get()` directly in a text, `QueryFlag(ctx, "off").Get()` in `disabled?={ ... }`, `Query(ctx, "desc", "").Get()` in the `content` of a `<meta>` in `ui.Head`, or `Query(ctx, "then", "").Get()` in `data-then={ ... }` of a conditional attribute's `Then`, and the same in its `Else`
- **THEN** generation fails with `calling Query is not supported in a reactive expression` (`calling QueryFlag ...` for the flag) at each, five errors (`internal/templgen` `TestInlinePageSignalMorePositions`, `testdata/inlinequerytext`)

#### Scenario: A broadcast and a leader signal
- **WHEN** a page writes `@badge(Broadcast(ctx, "inline", 3))` and another `@follower(Leader(ctx, "inline"))`, and two pages write such a call in a loop's body
- **THEN** the first two have views that declare `v_inline` with `b.stored("b", ...)` and `b.stored("e", ...)` before the call, and the other two stop with `calls NAME where the page evaluates it not exactly once ...` (`internal/templgen` `TestTabSignalViews`, `testdata/tabstate/tabstate.golden`: `Shared`, `Leads`, `PartlyShared`, `PartlyLeads`)

### Requirement: A declared page signal that repeats stops the view
`Query`, `QueryFlag` and `Snapshot` declared with `{{ x := … }}` in the body of a
loop or in the children of a component SHALL stop the page's view, as the same
call written inline does there, because the page may evaluate the declaration
more than once and the server refuses a key declared twice in one render
(capability `url-state`, requirement "Keys of URL state"). The stop is of class
`query` or `snapshot` and SHALL say `declares NAME where the page may evaluate
it more than once (a loop's body, a component's children), and the server refuses
a key declared twice: declare it before, {{ x := NAME(ctx, …) }}, and use x
there`. A declaration in a branch of an `if` SHALL keep the view, declared in that
branch, and a storage signal (`LocalStorage`, `SessionStorage`, `Memory`, `Broadcast`,
`Leader`) in a
loop's body SHALL keep it, its key being one signal.

#### Scenario: Declared in a loop's body or a component's children
- **WHEN** a page declares `{{ row := Query(ctx, "row", 1) }}` in the body of a `for`, and another declares `{{ kept := Snapshot(ctx, "kept", 1) }}` in the children of `@frame()`
- **THEN** each page's verdict is `declares NAME where the page may evaluate it more than once (a loop's body, a component's children), and the server refuses a key declared twice: declare it before, {{ x := NAME(ctx, …) }}, and use x there`, a stop of class `query` and `snapshot`, at the declaration (`internal/templgen` `TestInlinePageSignalPositions`, `testdata/inlinequerypos/inlinequerypos.golden`: `DeclaredInLoop`, `DeclaredInChildren`)

#### Scenario: Declared in a branch
- **WHEN** a page declares `{{ a := Query(ctx, "branch", 1) }}` in the `if` branch and `{{ b := Query(ctx, "branch", 2) }}` in its `else`
- **THEN** the page has a view that declares the key in the branch that runs (`internal/templgen` `TestInlinePageSignalPositions`, `inlinequerypos.golden`: `DeclaredInIf`)

#### Scenario: A storage signal in a loop's body
- **WHEN** a page declares `{{ seen := LocalStorage(ctx, "seen", 1) }}` in the body of a `for`
- **THEN** the page has a view that declares it with `b.stored("l", ("seen"), "i", (1n))` in the loop (`internal/templgen` `TestInlinePageSignalPositions`, `inlinequerypos.golden`: `DeclaredStoredInLoop`)
