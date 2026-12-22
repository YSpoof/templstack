## MODIFIED Requirements

### Requirement: Declaring snapshot state
`Snapshot(ctx, key, initial)` SHALL return a signal of the render, of any
value type the codec carries, used like a signal of `State`, whose value is
kept with the history entry. The key SHALL follow the key rule of URL state,
be a constant, and be declared at most once per render; a second declaration
SHALL fail the render with a message that names the key. `templstack generate`
SHALL refuse a template that evaluates two `Snapshot` declarations of one key
exactly once and unconditionally, as it does for URL state (capability
`url-state`, requirement "Keys of URL state"); a `Snapshot` and a `Query` of one
key are two kinds and are not refused. A route tree SHALL be refused too where a
page, an error page or an inner layout declares a `Snapshot` key exactly once
that a layout around it declares as a `Snapshot` exactly once (capability
`url-state`, requirement "A page and its layouts declare a key once between
them").

#### Scenario: Draft box
- **WHEN** a page declares `{{ draft := Snapshot(ctx, "draft", "") }}` and binds it to a `textarea`
- **THEN** the field follows `draft` as for any bound signal

#### Scenario: Key declared twice
- **WHEN** a page declares `Snapshot(ctx, "draft", "")` twice
- **THEN** the render fails with a message naming `draft`

#### Scenario: Declared twice in a template
- **WHEN** a template declares `{{ a := Snapshot(ctx, "d", 1) }}` and writes `@shown(Snapshot(ctx, "d", 1))`
- **THEN** generation fails at the second, `page.templ:43:9: Snapshot declares the key "d" a second time in this render (first by Snapshot at 41:10), where the server panics: declare it once and pass the signal` (`internal/templgen` `TestKeyDeclaredTwice`, `testdata/keytwice/page.templ`: `Snapshots`)

#### Scenario: A snapshot and URL state of one key
- **WHEN** a template writes `Query(ctx, "s", 1)` and `Snapshot(ctx, "s", 1)`
- **THEN** generation reports no error (`internal/templgen` `TestKeyDeclaredTwice`: `KindsApart`)

#### Scenario: A layout's snapshot and its page's
- **WHEN** a layout declares `Snapshot(ctx, "draft", "")` and a page under it declares `Snapshot(ctx, "draft", "")`, and another page declares `Query(ctx, "draft", 1)`
- **THEN** generation of the tree fails at the first, `dash.templ:11:9: Snapshot declares the key "draft" that the layout keytree.Layout around it declares too (by Snapshot at .../app.templ:17:14): ...`, and reports no error for the second (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`: `admin-area/dash.templ`, `kinds.templ`)
