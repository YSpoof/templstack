## MODIFIED Requirements

### Requirement: A page and its layouts declare a key once between them
A page and its layouts are one render, and so is an error page, which renders
inside its own layouts in place of a page: a key of URL state (`Query` and
`QueryFlag` share it) or of a snapshot declared twice there answers 500 on every
request of the page. `templstack generate` SHALL refuse a route tree in which a
page, an error page or an inner layout declares a key exactly once and
unconditionally (capability `url-state`, requirement "Keys of URL state": a
declaration written where it is used or through a template of the package counts)
where a layout around it declares the same key of the same kind exactly once and
unconditionally. The error SHALL be at the inner declaration and say `NAME
declares the key "k" that the layout PKG.TEMPL around it declares too (by NAME at
FILE:L:C): one render, where the server panics: use another key, or declare it in
one of the two`, where `PKG.TEMPL` is the layout's package name and template name
and `FILE:L:C` the place of its declaration from the module's root. A key SHALL be
refused once for each declaration, whatever the number of pages and error pages
under the layout, and the errors of a tree SHALL be listed sorted by file, line
and column, those of one place sorted by their text. A layout marked `root` has around it the root's layout alone, and a
page marked `bare` has none.

The check SHALL NOT refuse: a `Query` or `QueryFlag` and a `Snapshot` of one key
(two kinds), a storage signal, one key in two pages under one layout, a
declaration that may not run in either (capability `url-state`, requirement "Keys
of URL state"), and a key a layout declares after
`{ children... }` where the page ends the render unconditionally
(`@ui.Redirect`, `@ui.Moved`, `@ui.Fail`), which the server never reaches, whichever of the layouts around the page it is, not only the one directly around it. A key
declared through a component of another package, a page or layout written as a Go
function and a tree generated one directory at a time without its root are left to
the render, which fails the request as before.

#### Scenario: A page declares its layout's key
- **WHEN** a layout declares `{{ page := Query(ctx, "page", 1) }}` and `{{ draft := Snapshot(ctx, "draft", "") }}`, and its pages declare `@shown(Query(ctx, "page", 1))`, `{{ page := QueryFlag(ctx, "page") }}`, `{{ page := Query(ctx, "page", "") }}` and, under an inner layout, `{{ draft := Snapshot(ctx, "draft", "") }}`
- **THEN** generation of the tree fails at each page's declaration, `home.templ:9:9: Query declares the key "page" that the layout keytree.Layout around it declares too (by Query at internal/templgen/testdata/keytree/app.templ:16:13): one render, where the server panics: use another key, or declare it in one of the two`, likewise `flag.templ:13:13` (`QueryFlag`), `typed.templ:9:13` and `dash.templ:11:9` (`Snapshot` of `draft`, by `Snapshot at .../app.templ:17:14`) (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`, `testdata/keytree`: `home.templ`, `flag.templ`, `typed.templ`, `admin-area/dash.templ`)

#### Scenario: Through a component
- **WHEN** a layout renders `@sorter()`, which declares `Query(ctx, "sort", "")`, and a page renders `@sorter()` too
- **THEN** generation fails at the page's call, `sorted.templ:7:3: @sorter (its Query) declares the key "sort" that the layout keytree.Layout around it declares too (by @sorter (its Query) at .../app.templ:26:5): ...` (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`: `sorted.templ`)

#### Scenario: An error page
- **WHEN** an error page declares `Query(ctx, "page", status)` under the root layout, which declares `page`, and another declares `Query(ctx, "filter", "")` under an inner layout, which declares `filter`
- **THEN** generation fails at each error page's declaration: `failed.templ:10:9` for `page` of `keytree.Layout`, and `failed.templ:10:9` of the inner directory for `filter` of `admin.Layout` (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`: `failed.templ`, `admin-area/failed.templ`)

#### Scenario: An inner layout and the layout around it
- **WHEN** an inner layout declares `{{ page := QueryFlag(ctx, "page") }}`, which the root layout declares, and has three components under it, a page, an error page and a page that declares nothing
- **THEN** generation fails once, at the inner layout's declaration, `admin.templ:16:13: QueryFlag declares the key "page" that the layout keytree.Layout around it declares too (by Query at .../app.templ:16:13): ...`, and the inner layout's other key `filter` is refused at the page and the error page that declare it, not at the page that declares nothing (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`: `admin-area/admin.templ`, `admin-area/dash.templ`, `admin-area/failed.templ`, `admin-area/list.templ`)

#### Scenario: A layout marked root and a page marked bare
- **WHEN** a page under a layout marked `root`, below the inner layout, declares `filter`, which the inner layout declares, and `draft`, which the root layout declares, and a page marked `bare` declares `page`
- **THEN** generation fails at `draft` alone, `deep.templ:11:14: Snapshot declares the key "draft" that the layout keytree.Layout around it declares too (...)`, and not at `filter` nor at the bare page (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`: `admin-area/deep/deep.templ`, `solo.templ`; `internal/routes` `TestChains`)

#### Scenario: Declarations that are not refused
- **WHEN** a page declares the layout's `Query` key `page` as a `Snapshot` and its `Snapshot` key `draft` as a `Query`, the layout's `LocalStorage` key `stored`, a key another page under the layout declares too, `maybe`, which the layout declares in an `if`, and `page` through `@maybe(true)`, a component that declares it in an `if`
- **THEN** generation reports no error for any of them (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`: `kinds.templ`, `stored.templ`, `siblinga.templ`, `siblingb.templ`, `maybe.templ`)

#### Scenario: A layout's key after its children
- **WHEN** a layout declares `Query(ctx, "late", 1)` after `{ children... }`, a page declares `Query(ctx, "late", 1)`, and another page declares `late`, then `page`, which the layout declares before its children, and then writes `@ui.Redirect("/")`
- **THEN** generation fails at the first page, `late.templ:9:9: Query declares the key "late" that the layout keytree.Layout around it declares too (by Query at .../app.templ:31:11): ...`, and at the second page's `page`, `ends.templ:14:9`, not at its `late` (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`: `late.templ`, `ends.templ`)

#### Scenario: An ssr=false page
- **WHEN** a page marked `ssr=false` declares `Query(ctx, "page", 1)`, which its layout declares
- **THEN** generation fails at the page's declaration, `off.templ:11:9: Query declares the key "page" that the layout keytree.Layout around it declares too ...`, as for a page of any mode: the server renders such a page whole for a navigation in place, which answers 500 logging `key "page" declared twice`, while its document load answers 200 with the layout and no page, where the browser refuses the second binding (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`: `off.templ`; `ui` `TestLayoutKeySSRFalsePage`)

#### Scenario: Left to the render
- **WHEN** a layout is written as a Go function that declares `Query(ctx, "gokey", 1)`, its page declares the same key, and the inner directories of a tree are generated before its root
- **THEN** generation reports no error for the page, and none for a directory generated by itself (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`: `golayout`, the subdirectories generated with `Package` first)

#### Scenario: Every error of a tree
- **WHEN** the tree of `testdata/keytree` is generated
- **THEN** its twelve errors are listed once each, sorted by file path, line and column, none for a key that is not refused (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`)

#### Scenario: At run time
- **WHEN** a layout declares `Query(ctx, "page", 1)` and its page declares `Query(ctx, "page", 1)`, `Query(ctx, "page", "")`, `QueryFlag(ctx, "page")`, or both declare a `Snapshot` of one key
- **THEN** the request answers its error page inside the layout, `<nav>layout</nav><p>error page</p>`, with status 500, and logs `Query: key "page" declared twice in this page` (`QueryFlag: ...`, `Snapshot: ...`); a `Query` in the layout and a `Snapshot` of one key in the page answer 200 (`ui` `TestLayoutAndPageDeclareOneKey`: `same type`, `other type`, `flag`, `snapshot`, and its last request)

#### Scenario: A late key of an inner layout under a page that ends the render
- **WHEN** a root layout declares `Query(ctx, "k", 1)` before its children, an inner layout declares `Query(ctx, "k", 1)` after `{ children... }`, and the page under both is `@ui.Redirect("/")`
- **THEN** generation reports no error for the inner layout's key (`internal/templgen` `TestKeyTreeEdges`, `testdata/keyedge/ends`)

#### Scenario: Three layouts declare one key
- **WHEN** a root layout, a layout inside it and a third inside that, each before its children, and the page under the three declare `Query(ctx, "k", 1)`
- **THEN** generation fails at the second layout, the third layout and the page, each `Query declares the key "k" that the layout keyedge.Layout around it declares too (by Query at internal/templgen/testdata/keyedge/app.templ:15:10): ...`, naming the first layout, the root's, alone (`internal/templgen` `TestKeyTreeEdges`, `testdata/keyedge/three`, `three/deep`)

#### Scenario: A csr=false page
- **WHEN** a page marked `csr=false` declares `@shown(Query(ctx, "k", 1))` under the root layout that declares `k`
- **THEN** generation fails at the page's declaration, as for a page of any mode (`internal/templgen` `TestKeyTreeEdges`: `testdata/keyedge/csroff.templ`)

#### Scenario: A page written in Go and a key through another package
- **WHEN** a page is a Go function that calls `Query(ctx, "k", 1)`, and another page renders a component of another package that declares `k`, under the root layout that declares `k`
- **THEN** generation reports no error for either (`internal/templgen` `TestKeyTreeEdges`: `testdata/keyedge/gopage.go`, `foreign.templ`, `shared`)

#### Scenario: Errors at one place
- **WHEN** a page renders one component that declares `a`, `b` and `c`, and the root layout declares `a` and `c` and an inner layout declares `b`
- **THEN** the three errors are at one place, the call of the component, and come in one order every time the check runs, `a`, `b`, `c`, sorted by their text (`internal/templgen` `TestKeyTreeOnePlaceKeepsItsOrder`, `testdata/keyoneplace`)

### Requirement: A return that may run, between declarations
A declaration that follows a `return` that may run (a `return` in an `if`, such as
`{{ if ui.Request(ctx) == nil { return nil } }}`) runs exactly when every other
declaration after that return runs. So `templstack generate` SHALL refuse two
declarations of one key after the same such return in one template, as it does
without the return. In a route tree a key declared after such a return SHALL NOT
be compared with the keys of the layouts or pages around it, the render deciding.

#### Scenario: Two declarations after one return
- **WHEN** a template writes `{{ if ui.Request(ctx) == nil { return nil } }}` and then `@shown(Query(ctx, "k", 1))` twice
- **THEN** generation fails at the second, `page.templ:15:9: Query declares the key "k" a second time in this render (first by Query at 14:9), where the server panics: declare it once and pass the signal` (`internal/templgen` `TestKeyTwiceAfterAReturn`, `testdata/keyreturn`)

#### Scenario: A layout's key after a return
- **WHEN** a layout declares `Query(ctx, "guarded", "")` after `{{ if ui.Request(ctx) == nil { return nil } }}` and a page under it declares `@shown(Query(ctx, "guarded", ""))`
- **THEN** generation reports no error for the key (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`: `admin-area/admin.templ`, `admin-area/dash.templ`)

#### Scenario: A page's key after a return
- **WHEN** a page declares `@shown(Query(ctx, "k", 1))` after `{{ if ui.Request(ctx) == nil { return nil } }}`, under a root layout that declares `k` before its children
- **THEN** generation reports no error for it (`internal/templgen` `TestKeyTreeEdges`: `testdata/keyedge/afterreturn.templ`)
