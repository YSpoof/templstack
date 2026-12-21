## MODIFIED Requirements

### Requirement: Keys of URL state
A key SHALL be a constant string of an ASCII letter followed by ASCII
letters, digits, `-`, `_` and `.`, at most 32 bytes, by the same rule in the
generator, the render and the browser, pinned in one shared table. One render
SHALL declare a key at most once, counting `Query` and `QueryFlag` together;
a second declaration SHALL fail the render with a message that names the
key.

`templstack generate` SHALL refuse a template that evaluates two declarations
of one constant key of one kind, each exactly once and unconditionally, with
`NAME declares the key "k" a second time in this render (first by NAME at
LINE:COLUMN), where the server panics: declare it once and pass the signal`, at
the second declaration. `Query` and `QueryFlag` are one kind and `Snapshot` is
another, so a `Query` and a `Snapshot` of one key are not refused; a storage
signal (`LocalStorage`, `SessionStorage`, `Memory`) never is, its declarations
of a key being one signal. A declaration is evaluated by the template where it
is declared (`{{ a := Query(ctx, "k", 1) }}`) or written where it is used
(`@shown(Query(ctx, "k", 1))`), in Go's order of evaluation, and by a template
of the same package it renders there, `@filter()`, which `NAME` then names as
`@filter (its Query)`: also one of another file of the package, a generic one,
one that renders the first again and one whose argument is the declaration. A
template nothing renders is refused too. A declaration in the two branches
of an `if` or `switch` is not refused, as one runs. The check does not follow
a declaration the render may not evaluate (in a branch beside one outside it,
in a loop, in the children of a component, in a function literal, on the right
of `&&` or `||`, in a callee that declares conditionally), a component value
rendered twice, a template given as an argument or a method template: the
server alone refuses such a key when both declarations run.

The scan of a template SHALL stop where it ends the render unconditionally,
written at its top level: `@ui.Fail`, `@ui.Redirect`, `@ui.Moved`, or a template
of the package that does; a second declaration after it is not refused.
`@ui.NotFound`, which renders on, and an end inside an `if` do not stop it.

#### Scenario: Reserved form
- **WHEN** a template declares `Query(ctx, "_form", "")`
- **THEN** generation fails and names the key rule

#### Scenario: Key declared twice
- **WHEN** a layout and its page both declare `Query(ctx, "q", "")`
- **THEN** the render fails with a message naming `q`

#### Scenario: A flag and a value on one key
- **WHEN** a page declares `Query(ctx, "add", "")` and `QueryFlag(ctx, "add")`
- **THEN** the render fails with a message naming `add`

#### Scenario: Declared twice in one template
- **WHEN** a template declares `{{ a := Query(ctx, "k", 1) }}` and `{{ b := Query(ctx, "k", 1) }}`, another writes `@shown(Query(ctx, "i", 1))` twice, and another declares `a` and then writes `@shown(Query(ctx, "m", 1))` of the same key
- **THEN** generation fails at the second declaration of each: `page.templ:13:10: Query declares the key "k" a second time in this render (first by Query at 12:10), where the server panics: declare it once and pass the signal`, and likewise `21:9` (first at `20:9`) and `28:9` (first at `26:10`), nothing rendering these templates (`internal/templgen` `TestKeyDeclaredTwice`, `testdata/keytwice/page.templ`: `Declared`, `Inline`, `Mixed`)

#### Scenario: A flag and a value on one key, a snapshot twice
- **WHEN** a template declares `Query(ctx, "f", false)` and `QueryFlag(ctx, "f")`, and another declares `Snapshot(ctx, "d", 1)` and writes `Snapshot(ctx, "d", 1)` where it is used
- **THEN** generation fails at the second of each: `page.templ:34:10: QueryFlag declares the key "f" a second time in this render (first by Query at 33:10)` and `page.templ:43:9: Snapshot declares the key "d" a second time in this render (first by Snapshot at 41:10)`, each with the way out (`internal/templgen` `TestKeyDeclaredTwice`: `Kinds`, `Snapshots`)

#### Scenario: Through a template it renders
- **WHEN** a template renders `@filter()` twice, a template declares `Query(ctx, "tag", "")` and then renders `@filter()`, a template renders `@outer()`, which renders `@filter()`, and then `@filter()`, where `filter` declares `Query(ctx, "tag", "")`
- **THEN** generation fails at the second call of each, `page.templ:49:3: @filter (its Query) declares the key "tag" a second time in this render (first by @filter (its Query) at 48:3)`, `56:3` (first by `Query` at `54:10`) and `62:3` (first by `@outer (its Query)` at `61:3`) (`internal/templgen` `TestKeyDeclaredTwice`: `Called`, `CalledAfter`, `Deep`)

#### Scenario: A template of another file, a generic one, an argument, a cycle
- **WHEN** a template renders `@far()`, declared in another file of the package, twice, a template renders the generic `@gen[int](1)` and `@gen(2)`, a template gives `Query(ctx, "arg", 1)` as the argument of `@withKey(...)`, which declares the same key, and templates `ping` and `pong` render each other unconditionally, `pong` declaring `Query(ctx, "pong", 1)`
- **THEN** generation fails with `page.templ:124:3: @far (its Query) ...` (first at `123:3`), `138:3: @gen (its Query) ...` (first at `137:3`), `144:3: @withKey (its Query) ...` (first by `Query` at `144:11`) and `217:3: @ping (its Query) ...` (first by `Query` at `216:9`) (`internal/templgen` `TestKeyDeclaredTwice`: `Far`, `Generic`, `Argument`, `Cycle`)

#### Scenario: Declarations that are not refused
- **WHEN** a template declares `Query(ctx, "x", 1)` and `Query(ctx, "y", 1)`, `Query(ctx, "s", 1)` and `Snapshot(ctx, "s", 1)`, `LocalStorage(ctx, "l", 1)` twice, and one key in each branch of an `if`/`else` and of a `switch`
- **THEN** generation reports no error for any of them (`internal/templgen` `TestKeyDeclaredTwice`, `testdata/keytwice/page.templ`: `DifferentKeys`, `KindsApart`, `Stored`, `Branches`)

#### Scenario: The render ends between two declarations
- **WHEN** a template declares `Query(ctx, "early", 1)`, writes `@ui.Redirect("/")` and declares it again, the same with `@ui.Fail(404)` and with `@ui.Moved("/")`, and with `@guard()`, a template that writes `@ui.Redirect("/login")`
- **THEN** generation reports no error for any of them (`internal/templgen` `TestKeyDeclaredTwice`: `Early`, `EarlyFail`, `EarlyMoved`, `EarlyCallee`)

#### Scenario: A render that goes on
- **WHEN** a template declares `Query(ctx, "nf", 1)`, writes `@ui.NotFound(nil)` and declares it again, and another declares `Query(ctx, "maybeEnd", 1)`, writes `@ui.Redirect("/")` inside an `if on` and declares it again
- **THEN** generation fails at the second declaration of each, `page.templ:297:9` (first at `295:9`) and `307:9` (first at `303:9`) (`internal/templgen` `TestKeyDeclaredTwice`: `NotFoundGoesOn`, `EarlyIf`)
