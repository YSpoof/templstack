## MODIFIED Requirements

### Requirement: Explain lists the render keys
`templstack generate -explain` and `-explain=all` SHALL print, under the line
of each page, one line per render key its template writes, a `Query` or `QueryFlag`
call with a constant key declared by a statement or written where its signal
is used (capability `url-state`, requirement "Render keys"), in source
order, also under a page the server alone renders: `  render key "KEY"
(at FILE:L:C): USE (at FILE:L:C): a link, a GET form or a history move that
changes it renders the page again`, the first place being the key's `Query` or
`QueryFlag` call, USE the use the browser does not follow that makes it a
render key as written, followed by what that use is, and for a key written as
a component's argument the parameter it lands in (`step in orderBody, a read in
a statement`; `given to kit.SearchBox, which the generator does not read
(...)`; `a read in a block that stops, which the server alone renders`; `page.Get(), a read in a
statement`; `q.Get(), an argument of the resource read search.Get`; `v.Get()
in Results, the seed of State shown, through v, a Derived of it`), and the
second place that use, with files from the working directory. A page without
a render key SHALL get no line. In the section of a package's components, a
component that is no page SHALL carry the lines of the keys it declares under
its own line. `-explain=all -json` SHALL carry them as the member `renderKeys`
of the page's object, a list of objects with `key`, `file`, `line`, `col`,
`use`, `useFile`, `useLine` and `useCol`, and SHALL leave the member out for a
page without any.

#### Scenario: Keys under a page and a component
- **WHEN** `-explain` runs over a tree with a page `Home` that reads `page` in a statement and calls the component `Filter`, which reads its own key `tag` in a statement, a page `Search` whose key seeds the `State` of `Results` through a `Derived`, and a page `Dialog` with no render key
- **THEN** a line for `page` follows `/home`, a line for `q` with the use `v.Get() in Results, the seed of State shown, through v, a Derived of it` follows `/search`, none follows `/dialog`, and the line for `tag` follows `Filter` in the components section, as the pinned golden has (`cmd/templstack` `TestExplainRenderKeys`, `testdata/explain_renderkeys.golden`)

#### Scenario: Keys in the JSON
- **WHEN** `-explain=all -json` runs over the same tree
- **THEN** the objects of `/home` and `/search` carry `renderKeys` with the key, its place and the use and its place, and the object of `/dialog` has no such member (`cmd/templstack` `TestExplainRenderKeys`, `testdata/explain_renderkeys.golden`)

#### Scenario: Keys of an example
- **WHEN** `-explain=all` runs over the examples
- **THEN** the page `Home` of `examples/get_forms` lists `q` and `page` with the use `an argument of the resource read search.Get` at the call (`cmd/templstack` `TestExamplesExplainAll`, `testdata/examples_explainall.golden`)

#### Scenario: A key given to a component, under a page the server renders
- **WHEN** `-explain` and `-explain=all -json` run over a tree whose page `Order` gives `Query(ctx, "step", 1)` to `orderBody`, which reads it in a statement, and whose page `QueryBlock` declares `q` in a block that stops
- **THEN** `/order` and `/queryblock` carry the lines `render key "step" (at cmd/templstack/testdata/renderkeys/order.templ:16:13): step.Get() in orderBody, a read in a statement (at cmd/templstack/testdata/renderkeys/order.templ:21:10): ...` and `render key "q" (at internal/templgen/testdata/pageviews/queryblock.templ:11:11): a read in a block that stops, which the server alone renders (at internal/templgen/testdata/pageviews/queryblock.templ:10:5): ...`, and `renderKeys` in the JSON; the verdict of `/order` is `SSR+CSR`, the page's view declaring the call it writes (requirement "A page signal written where it is used"), and that of `/queryblock` is `SSR: declares Query inside a block, which renders again in the browser: declare it at page level (at queryblock.templ:11:6)` (`cmd/templstack` `TestExplainRenderKeys`, `testdata/explain_renderkeys.golden`, the lines of `/order`, its verdict and the footer `pages: 4; SSR+CSR: 4`; `TestExplain`, `testdata/explain.golden`; `TestExplainAll`, `testdata/explainall_json.golden`, the lines of `/queryblock`)


## ADDED Requirements

### Requirement: A page signal written where it is used
A page signal (`Query`, `QueryFlag`, `LocalStorage`, `SessionStorage`, `Memory`,
`Snapshot`) written inside an expression at page level, where the page evaluates
it exactly once and unconditionally, SHALL be declared by the page's view under a
generated name right before the statement that uses it, as a declaration
`{{ x := Query(ctx, …) }}` would be, and the page SHALL keep its view. The name
is the call's key when that is a constant Go identifier, else the function's
name with a lower-case first letter; two inline calls, also of one key, get two
names, and a call nested in another's initial is declared first. The server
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
- **WHEN** a page writes `@shown(Query(ctx, "twice", 1))` twice
- **THEN** its view declares two signals, `v_twice` and `v_twice_2`, one per call (`internal/templgen` `TestInlinePageSignals`, `inlinequery.golden`: `Twice`)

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
