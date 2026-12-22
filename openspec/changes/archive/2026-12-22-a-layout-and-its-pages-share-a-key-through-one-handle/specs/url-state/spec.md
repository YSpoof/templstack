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
FILE:L:C): one render, where the server panics: use another key, or share it
through one handle: var H = rx.CTOR at package level, and H.Use(ctx) in each
template`, where `PKG.TEMPL` is the layout's package name and template name,
`FILE:L:C` the place of its declaration from the module's root, and `CTOR` the
constructor of the handle of the inner declaration's kind, `NewQueryState(KEY,
INITIAL)` for `Query`, `NewQueryFlagState(KEY)` for `QueryFlag` and
`NewSnapshotState(KEY, INITIAL)` for `Snapshot` (requirement "A layout and its
pages share a key through one handle"). A key SHALL be
refused once for each declaration, whatever the number of pages and error pages
under the layout, and the errors of a tree SHALL be listed sorted by file, line
and column, those of one place sorted by their text. A layout marked `root` has around it the root's layout alone, and a
page marked `bare` has none.

The check SHALL NOT refuse: a layout and a page, error page or inner layout
that declare the key through one handle (requirement "A layout and its pages
share a key through one handle"), a `Query` or `QueryFlag` and a `Snapshot` of one key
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
- **THEN** generation of the tree fails at each page's declaration, `home.templ:9:9: Query declares the key "page" that the layout keytree.Layout around it declares too (by Query at internal/templgen/testdata/keytree/app.templ:16:13): one render, where the server panics: use another key, or share it through one handle: var H = rx.NewQueryState(KEY, INITIAL) at package level, and H.Use(ctx) in each template`, likewise `flag.templ:13:13` (`QueryFlag`, ending with `rx.NewQueryFlagState(KEY)`), `typed.templ:9:13` and `dash.templ:11:9` (`Snapshot` of `draft`, by `Snapshot at .../app.templ:17:14`, ending with `rx.NewSnapshotState(KEY, INITIAL)`) (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`, `testdata/keytree`: `home.templ`, `flag.templ`, `typed.templ`, `admin-area/dash.templ`)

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
- **THEN** generation fails at the second, `page.templ:15:9: Query declares the key "k" a second time in this render (first by Query at 14:9), where the server panics: declare it once and pass the signal, or share it through one handle: var H = rx.NewQueryState(KEY, INITIAL) at package level, and H.Use(ctx) in each template` (`internal/templgen` `TestKeyTwiceAfterAReturn`, `testdata/keyreturn`)

#### Scenario: A layout's key after a return
- **WHEN** a layout declares `Query(ctx, "guarded", "")` after `{{ if ui.Request(ctx) == nil { return nil } }}` and a page under it declares `@shown(Query(ctx, "guarded", ""))`
- **THEN** generation reports no error for the key (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`: `admin-area/admin.templ`, `admin-area/dash.templ`)

#### Scenario: A page's key after a return
- **WHEN** a page declares `@shown(Query(ctx, "k", 1))` after `{{ if ui.Request(ctx) == nil { return nil } }}`, under a root layout that declares `k` before its children
- **THEN** generation reports no error for it (`internal/templgen` `TestKeyTreeEdges`: `testdata/keyedge/afterreturn.templ`)

### Requirement: Keys of URL state
A key SHALL be a constant string of an ASCII letter followed by ASCII
letters, digits, `-`, `_` and `.`, at most 32 bytes, by the same rule in the
generator, the render and the browser, pinned in one shared table. One render
SHALL declare a key at most once, counting `Query` and `QueryFlag` together;
a second declaration SHALL fail the render with a message that names the
key and the way to share it, one handle (requirement "A layout and its pages
share a key through one handle"), whose every `Use` in a render is the key's
one declaration.

`templstack generate` SHALL refuse a template that evaluates two declarations
of one constant key of one kind, each exactly once and unconditionally, with
`NAME declares the key "k" a second time in this render (first by NAME at
LINE:COLUMN), where the server panics: declare it once and pass the signal, or
share it through one handle: var H = rx.CTOR at package level, and H.Use(ctx) in
each template`, at the second declaration, `CTOR` being the constructor of the
handle of the second declaration's kind (requirement "A layout and its pages
share a key through one handle"). Two uses of one handle are one declaration and
are not refused against each other. `Query` and `QueryFlag` are one kind and `Snapshot` is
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
- **THEN** generation fails at the second declaration of each: `page.templ:13:10: Query declares the key "k" a second time in this render (first by Query at 12:10), where the server panics: declare it once and pass the signal, or share it through one handle: var H = rx.NewQueryState(KEY, INITIAL) at package level, and H.Use(ctx) in each template`, and likewise `21:9` (first at `20:9`) and `28:9` (first at `26:10`), nothing rendering these templates (`internal/templgen` `TestKeyDeclaredTwice`, `testdata/keytwice/page.templ`: `Declared`, `Inline`, `Mixed`)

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


### Requirement: URL state in the page is checked strictly
The browser SHALL bind a signal to the URL only from an entry of a signal
table that carries the page's token, or the token of the shard answer it came
with, or from an entry inside a marker that carries that token, and that names the key, a scalar type and an initial value of that
type. It SHALL refuse a second signal bound to the same key, unless both bindings are a handle's
(requirement "A handle's declarations are one signal in the browser"), and an entry
that binds a known signal differently; an entry without a binding SHALL
reuse the signal as it is.

#### Scenario: Forged binding
- **WHEN** content placed as data carries a marker or a signal table without the token that binds a signal to `q`
- **THEN** the address bar never follows that signal

#### Scenario: Shard content
- **WHEN** a shard rendered again writes the entry of its argument `q` without a binding
- **THEN** `q` stays bound to the URL

#### Scenario: A second signal of a key that is not shared
- **WHEN** the layout binds `q` through a handle and the page binds `q` directly, or the layout binds `q` directly and the page binds it through a handle
- **THEN** the second binding is skipped, and one console error says `q q is bound to another signal: a layout and its pages share a key through one handle, rx.NewQueryState, NewQueryFlagState or NewSnapshotState, and its Use(ctx) in each template` (`browser/test/urlState.shared.test.mjs`: `a direct binding and a handle's, or two handle bindings of another initial, are refused with the way to share`)

## ADDED Requirements

### Requirement: A layout and its pages share a key through one handle
A layout cannot hand a page its signal, so a key a layout and the pages under it
both read or set SHALL be declared through one handle, declared once at package
level. `rx.NewQueryState(key, initial)`, `rx.NewQueryFlagState(key)` and
`rx.NewSnapshotState(key, initial)` SHALL return a `QueryHandle[T]` (`T` one of
`int`, `float64`, `string`, `bool`; a flag's `T` is `bool`) or a
`SnapshotHandle[T]`, and SHALL panic, when the package starts, for a key outside
the key rule of URL state (requirement "Keys of URL state"), naming the
constructor. `H.Use(ctx)` SHALL declare in the render of `ctx` what the direct
call declares, `Query`, `QueryFlag` or `Snapshot` with the handle's key and
initial value: a signal of the same type, started from the request the same
way.

Every `Use` of one handle in a render SHALL be the key's one declaration: a
layout and the pages, error pages, inner layouts and components under it may each
`Use` it, also twice in one template. On the server each `Use` SHALL return a
signal started from the same request. The browser SHALL bind them to one signal
(requirement "A handle's declarations are one signal in the browser"). A handle
shares a key only with itself: a direct call of the key beside a handle of it,
two direct calls, or two handles of one key in one render SHALL panic as a key
declared twice does. The panic of a direct call beside a handle names the handle as
the way to share:
`Query: key "q" declared twice in this page; declare it once and pass the signal,
or share it through one handle: var H = rx.NewQueryState(KEY, INITIAL) at package
level, and H.Use(ctx) in each template` (`rx.NewQueryFlagState(KEY)` for a
`QueryFlag`, `rx.NewSnapshotState(KEY, INITIAL)` for a `Snapshot`); that of two
handles of one key says so and asks for one: `Query: key "q" declared twice in
this page, by two handles: a key names one signal, which one handle declares;
declare one handle for the key at package level and use it in each template`.
Inside a shard `Use` SHALL panic as the direct call does. A page marked
`csr=false` MAY use a handle: the server renders it alone.

The binding of a signal a handle declares SHALL carry the word `"shared"` after
the words of a direct declaration, in the order `"flag"`, `"shared"`,
`"render"`; a snapshot's binding is `["s", key, "shared"]`. A direct
declaration's binding SHALL carry no new word.

#### Scenario: Uses of one handle in one render
- **WHEN** a render, made for `/?q=go&open=&page=3`, calls `searchQ.Use(ctx)` twice, `openFlag.Use(ctx)` twice, `sharedPage.Use(ctx)` and `draftState.Use(ctx)` twice, where `searchQ = rx.NewQueryState("q", "")`, `openFlag = rx.NewQueryFlagState("open")`, `sharedPage = rx.NewQueryState("page", 1)` and `draftState = rx.NewSnapshotState("draft", "")`
- **THEN** no call panics, both `searchQ` signals hold `go`, the flag holds true, `sharedPage` holds 3, and the entries' bindings are `["q","q","","shared"]`, `["q","open",false,"flag","shared"]` and `["s","draft","shared"]` (`rx` `TestHandleUsesShareTheKey`)

#### Scenario: A render key's binding
- **WHEN** the server renders `ref.RenderKey(searchQ.Use(ctx))` on `/?q=go`
- **THEN** the entry's binding is `["q","q","","shared","render"]` (`rx` `TestHandleRenderKey`)

#### Scenario: A handle shares only with itself
- **WHEN** a render calls `rx.Query(ctx, "q", "")` and then `searchQ.Use(ctx)`, `searchQ.Use(ctx)` and then `rx.Query(ctx, "q", "")`, `searchQ.Use(ctx)` and then `rx.QueryFlag(ctx, "q")`, or `draftState.Use(ctx)` and then `rx.Snapshot(ctx, "draft", "")`
- **THEN** each panics with `... key "q" declared twice in this page` (`"draft"` for the snapshot), the first with the whole message that ends `share it through one handle: var H = rx.NewQueryState(KEY, INITIAL) at package level, and H.Use(ctx) in each template`, the flag's naming `rx.NewQueryFlagState(KEY)` and the snapshot's `rx.NewSnapshotState(KEY, INITIAL)` (`rx` `TestHandlePanics`)

#### Scenario: Two handles of one key
- **WHEN** a render calls `searchQ.Use(ctx)` and then `otherQ.Use(ctx)`, a second handle of the key `q`
- **THEN** it panics with `Query: key "q" declared twice in this page, by two handles: a key names one signal, which one handle declares; declare one handle for the key at package level and use it in each template` (`rx` `TestHandlePanics`: `two handles`)

#### Scenario: A handle in a shard
- **WHEN** a render inside a shard instance calls `searchQ.Use(ctx)`
- **THEN** it panics with a message that says to declare it in the page and pass the signal as an argument (`rx` `TestHandlePanics`: `in a shard`)

#### Scenario: A key outside the rule
- **WHEN** the package calls `rx.NewQueryState("_form", "")`, `rx.NewQueryFlagState` with a key of 33 bytes, or `rx.NewSnapshotState("1x", 0)`
- **THEN** each panics with `NewQueryState: key "_form" is not an ASCII letter followed by ASCII letters, digits, -, _ and ., at most 32 bytes` (the constructor's name and the key) (`rx` `TestHandleConstructorsCheckTheKey`)

#### Scenario: The layout's box and the page's list on the server
- **WHEN** a layout declares `{{ q := search.Use(ctx) }}` and binds it to `<input id="filter" { Bind(q)... }>`, the list page declares `search.Use(ctx)` too and lists the fruits that hold its text, `/list?q=an` is requested, and a page marked `csr=false` that declares `search.Use(ctx)` is requested at `/plain?q=go`
- **THEN** `/list` answers 200 with the box holding `an` and the items `banana` and `mango`, and `/plain` shows `go` in the layout's box (`examples/page_modes` `TestSharedQueryOnTheServer`)

### Requirement: A handle's declarations are one signal in the browser
The browser SHALL bind every binding of one key that carries `"shared"` (a
handle's) to one signal, whoever binds first: the layout's, or the page region's
when it binds first. Any of the declarations MAY read and set the signal. The
address SHALL be written once per change. A binding of a handle that finds its key
bound by another handle's binding of the same type, flag and initial value SHALL
join that entry; a binding of a direct declaration beside a handle's, or of a
handle's beside a direct one or one of another type, flag or initial value, SHALL
be skipped and reported once for the key with `KIND KEY is bound to another
signal: a layout and its pages share a key through one handle, rx.NewQueryState,
NewQueryFlagState or NewSnapshotState, and its Use(ctx) in each template`.

The shared signal SHALL live as long as any of its declarations: a page region
swapped out SHALL leave the layout's, and the write back to the address SHALL
stop with the last of the declarations. When only pages declare the key, it is a
page's `Query` in each: it ends with the page. The key SHALL render a page's view
again, as a render key does (requirement "Render keys"), while any live
declaration of it carries `"render"`.

A page's view SHALL declare a handle's `Use` as `$.query(b, key, type, initial,
render, true)`, `$.queryFlag(b, key, render, true)` or `b.snapshot(key, type,
initial, true)`: it reads the destination's address as the server renders it,
then follows the signal of the layout's binding both ways.

A URL-state binding that joins a key's entry SHALL give the entry the joining
markup's value at bind time: the address's, which the navigation sets right
after, so that no shard of the new region asks the server again. A snapshot's
joining binding, rendered with another value than the entry's, SHALL write on its
first run: after a navigation in place the new page shows the shared signal's
value, for a region the server rendered and for one a view rendered. The browser cannot tell two handles of
one key apart (bindings of the same type, flag and initial value join); the
server and generation refuse two handles first.

#### Scenario: A layout's and its page's bindings are one signal
- **WHEN** a layout binds `["q","q","","shared"]` on `/list?q=go`, a page region binds the same, the page region is disposed, the layout's signal is set to `rust`, and a new page region binds again
- **THEN** both bindings return the layout's signal, the table holds the key `q` once, the new binding returns the same signal holding `rust`, the address is written once, `/list?q=rust`, nothing is reported, and disposing the document's top empties the table (`browser/test/urlState.shared.test.mjs`: `a layout's and its page's handle bindings are one signal; the entry outlives the page region`)

#### Scenario: The page region binds first
- **WHEN** the page region binds `["q","q","","shared"]` before the layout does, the layout's binding returns the page's signal, the page region is disposed, the layout's signal is set to `go`, and the address changes to `?q=x`
- **THEN** the address is written once, `/list?q=go`, and the signal holds `x` after the change of address (`browser/test/urlState.shared.test.mjs`: `the page region binds first: its signal is the entry's, and the write-back lives on with the layout's binding`)

#### Scenario: Only pages hold the handle
- **WHEN** only a page region binds `["q","q","","shared"]`, is disposed and its signal is set
- **THEN** the table holds no key and nothing is written (`browser/test/urlState.shared.test.mjs`: `only pages hold the handle: the entry and its write-back end with the page, as a direct binding's`)

#### Scenario: The render flag of the live declarations
- **WHEN** the layout binds `["q","q","","shared"]`, and a page region binds `["q","q","","shared","render"]`, which is then disposed
- **THEN** `q` is a state key (a key whose change alone renders nothing) with the layout's binding alone, is not one while the page's binding is live, and is again once the page region is disposed (`browser/test/urlState.shared.test.mjs`: `the render flag is the OR of the live declarations, recomputed when one goes`)

#### Scenario: A binding that is not shared
- **WHEN** a layout binds `["q","q","","shared"]` and the page region binds `["q","q",""]`, then `["q","q","x","shared"]`, then `["q","q",false,"flag","shared"]`; and in another document the layout binds `["q","q",""]` and the page `["q","q","","shared"]`
- **THEN** each of those bindings returns a signal that is not the layout's, and one console error is reported for each document, `q q is bound to another signal: a layout and its pages share a key through one handle, rx.NewQueryState, NewQueryFlagState or NewSnapshotState, and its Use(ctx) in each template` (`browser/test/urlState.shared.test.mjs`: `a direct binding and a handle's, or two handle bindings of another initial, are refused with the way to share`)

#### Scenario: A page's view
- **WHEN** a page's view declares `$.query(b, "q", "t", "", false, true)`, `$.queryFlag(b, "open", false, true)` and `b.snapshot("draft", "t", "", true)` for `/list?q=go`, under a layout whose signal holds `rust`
- **THEN** the view's `q` holds `go` before its bindings run, and the view's and the layout's `q` hold `go` after (the address is the truth), setting the view's signal sets the layout's, setting the layout's to `rust` sets the view's, `q` and `open` are keys of URL state (`open` a flag), the snapshot `draft` is the view's signal, and nothing is reported (`browser/test/urlState.shared.test.mjs`: `a page's view handle follows the layout's signal both ways`)

#### Scenario: A region the server renders shows the shared value
- **WHEN** a layout and a page region bind the snapshot `draft` through a handle and the key `q` through a handle, the layout's `draft` is set to `x`, the visitor follows a link to another page in place, and then a link to `/b?q=zz`
- **THEN** the layout's and the new page's texts of `draft` are `x`, and those of `q` are `zz` (`browser/test/navigate.sharedKey.test.mjs`: `a region the server renders joins the layout's shared snapshot and shows its value`)

#### Scenario: A shard of the new region asks nothing
- **WHEN** a page region holds a shard that takes the shared `q`, and the visitor follows a link in place to `/b?q=zz`, whose region the server rendered for `zz`
- **THEN** the layout's text, the page's text and the shard's text show `zz`, and no shard request is sent (`browser/test/navigate.sharedKey.test.mjs`: `a region shard that takes the shared URL state asks nothing after a swap: the region was rendered for the address's value`)

#### Scenario: A region its view renders shows the shared value
- **WHEN** the layout's `draft` is set to `x` and the visitor follows a link to a page the browser renders, whose view declares `draft` with `b.snapshot("draft", "t", "", true)` and `q` with `b.query("q", "t", "", false, true)`
- **THEN** the layout's and the view's texts of `draft` are `x`, those of `q` are empty, and the page was rendered by the browser (`browser/test/navigate.sharedKey.test.mjs`: `a region its view renders joins the layout's shared snapshot and URL state and shows their values`)

#### Scenario: In Chrome, in every way the page is reached
- **WHEN** the list page is loaded at `/list?q=an`, the layout's box is typed `ap`, the page's button clears the key, a link that changes only `q` is pressed, a link to a page that does not use the handle is followed and Back and then Forward and Back again are pressed, and, with the browser rendering and then the server rendering the navigation, the list is reached from another page with the box holding `pe` and the box is then typed `man`
- **THEN** the box, the list and the address agree after each step (`an|banana,mango|?q=an`, `?q=ap` with `apple`, `apricot` and `grape`, the box empty and the address without `q` after the clear, `ch` with `cherry` and `peach`), the link that changes only `q` sends no request, the page without the handle shows the address's value (none) in the box and Back shows `ch` again, Forward shows the page without the handle with the box empty and no `q` in the address, Back shows `ch` with `?q=ch` again, each navigation shows `pe` in the box and `grape` and `peach` in the list and typing `man` changes both and the address, with `VIEW /list` in the requests when the browser renders and `NAVIGATE GET /list` when the server does and no document request, and the console has no error (`examples/page_modes` `TestSharedQueryInTheBrowser`, build tag `e2e`)

#### Scenario: A page the browser renders on its first load
- **WHEN** the `ssr=false` tool page declares `search.Use(ctx)` and shows `q.Get()`, under the layout whose box is bound to the same handle, and `/tool?q=ap` is loaded and `man` is typed into the box
- **THEN** the document load shows `ap` in the page's text and the box, and typing changes the page's text to `man` and the address to `?q=man`, with no console error (`examples/page_modes` `TestSharedQueryOnABrowserRenderedPage`, build tag `e2e`)

#### Scenario: The list page in the differential test
- **WHEN** the differential test of `page_modes` navigates to `/list`, which uses the handle under a layout that uses it
- **THEN** the browser's render and the server's are compared like every page of the tree (`examples/page_modes` `TestDifferPageModes`)

### Requirement: The generator reads a handle
`templstack generate` SHALL read the declaration of a handle used as `X.Use(ctx)`:
a package-level variable of the module, declared once as `var NAME =
rx.NewQueryState(KEY, INITIAL)` (or `NewQueryFlagState(KEY)`,
`NewSnapshotState(KEY, INITIAL)`) and assigned nowhere else, of any package of
the module, a variable initialised by its constructor with constants. A `Use` on
an inline constructor call, a local variable, a struct field or a function's
result SHALL be refused, with the wording of the storage handle: `X.Use: the
generator cannot read this handle's declaration: declare it once in this module,
var NAME = rx.NewQueryState(KEY, INITIAL) (or NewQueryFlagState(KEY),
NewSnapshotState(KEY, INITIAL)), assigned nowhere else, and write {{ x :=
NAME.Use(ctx) }}`, `X` being the call as written, as each such `Use` may be another
handle of the key, which the server refuses. The handle's identity SHALL be its variable, `PATH.NAME`. It SHALL treat the
`Use` as the direct call it stands for: the key of URL state for the check of a
key declared twice in one template, for the check of a route tree, for render
keys and for state keys, and the page's view declares it from the handle's
declaration, so its initial value is a constant, as for a direct call. A `Use` in a
shard component SHALL be refused as the direct call is.

Two uses of one handle SHALL be one declaration for both checks: not refused
against each other in one template, nor between a layout and the page, error
page, inner layout or component under it. A `Use` beside a direct call of its
key, in one template or between a layout and a template under it, SHALL be
refused as two direct calls are, with the message of the direct call, ending
with the way to share: `or share it through one handle: var H = rx.CTOR at
package level, and H.Use(ctx) in each template` (requirement "A page and its
layouts declare a key once between them"), the handle's `Use` named as written
(`sharedkit.Q.Use`) where it is the first or the second declaration. Two
handles of one key in a program SHALL be refused at each declaration after the
first, `URL state handle "q" has the key of the URL state handle at PLACE: a URL
state key names one signal, which one handle declares; use that handle, or rename
one`, `Query` and `QueryFlag` handles in one key space and `Snapshot` handles in
another, a storage handle of the key not counted. A handle whose key is outside
the key rule SHALL be refused at its `Use`, `bad.Use: the key "_x" of the handle at
PLACE is not an ASCII letter followed by ASCII letters, digits, -, _ and ., at
most 32 bytes`. The server SHALL write a `Use` the page reads where the browser does not
follow it, as a render key does, `templstackref.RenderKey(sharedkit.Q.Use(ctx))`.

#### Scenario: A layout and its page share keys through handles
- **WHEN** a layout declares `sharedkit.Q.Use(ctx)`, `sharedkit.Open.Use(ctx)` (a flag) and `sharedkit.Draft.Use(ctx)` (a snapshot), and the page under it declares them too, reads `q.Get()` in a statement, and declares `sharedkit.Filter.Use(ctx)` twice
- **THEN** generation reports no error; the server's code writes `templstackref.RenderKey(sharedkit.Q.Use(ctx))` once, and the page's view declares `$.query(b, ("q"), "t", (""), true, true)`, `$.queryFlag(b, ("open"), false, true)`, `b.snapshot(("draft"), "t", (""), true)` and, for `Filter` twice, `$.query(b, ("filter"), "t", (""), false, true)` twice (`internal/templgen` `TestSharedKeyThroughOneHandle`, `testdata/sharedkeys`, `testdata/sharedkit`)

#### Scenario: An error page and an ssr=false page under the layout
- **WHEN** an error page declares `sharedkit.Q.Use(ctx)` and `sharedkit.Draft.Use(ctx)`, and a page marked `ssr=false` declares `sharedkit.Q.Use(ctx)` and writes `q.Get()`, under the layout that declares them
- **THEN** generation reports no error, the error page's server code calls `sharedkit.Draft.Use(ctx)`, and the page's view declares `$.query(b, ("q"), "t", (""), false, true)` (`internal/templgen` `TestSharedKeyThroughOneHandle`: `failed_templ.go`, `tool_templ.go`, `testdata/sharedkeys/failed.templ`, `tool.templ`)

#### Scenario: A handle used where the generator cannot read it
- **WHEN** a template uses `rx.NewQueryState("inline", "").Use(ctx)`, a local `h := rx.NewQueryFlagState("local")` and `h.Use(ctx)`, `kit.Q.Use(ctx)` where `kit` is a variable of a struct whose field holds a handle, and `handle().Use(ctx)` where `handle` is a function that returns a handle
- **THEN** generation fails at each `Use`, `shapes.templ:7:10: rx.NewQueryState("inline", "").Use: the generator cannot read this handle's declaration: declare it once in this module, var NAME = rx.NewQueryState(KEY, INITIAL) (or NewQueryFlagState(KEY), NewSnapshotState(KEY, INITIAL)), assigned nowhere else, and write {{ x := NAME.Use(ctx) }}`, likewise `14:10` (`h.Use`), `20:10` (`kit.Q.Use`) and `26:10` (`handle().Use`) (`internal/templgen` `TestErrors`: `testdata/errors/statehandleshapes`)

#### Scenario: A handle used in a shard
- **WHEN** a shard component declares `q.Use(ctx)` of a handle of URL state and `draft.Use(ctx)` of a snapshot handle
- **THEN** generation fails at each, `shard.templ:16:10: q.Use declares URL state inside the shard Feed; declare it in the page and pass the signal as an argument` and `17:10: draft.Use declares snapshot state inside the shard Feed; ...` (`internal/templgen` `TestErrors`: `testdata/errors/statehandleshard`)

#### Scenario: A direct call on an ssr=false page
- **WHEN** a page marked `ssr=false` declares `Query(ctx, "q", "")` under a layout that declares `sharedkit.Q.Use(ctx)`
- **THEN** generation of the tree fails at the page, `tool.templ:10:10: Query declares the key "q" that the layout sharedclash.Layout around it declares too (by sharedkit.Q.Use at ...app.templ:13:10): ...` ending with the handle hint (`internal/templgen` `TestSharedKeyRefusals`: `testdata/sharedclash/tool.templ`)

#### Scenario: A handle beside a direct call in a tree
- **WHEN** a layout declares `sharedkit.Q.Use(ctx)`, `sharedkit.Draft.Use(ctx)` and `Query(ctx, "sort", "")`, and its pages declare `Query(ctx, "q", "")` and `Snapshot(ctx, "draft", "")` directly, and `sharedkit.Sort.Use(ctx)`
- **THEN** generation of the tree fails at the three, `direct.templ:9:10: Query declares the key "q" that the layout sharedclash.Layout around it declares too (by sharedkit.Q.Use at internal/templgen/testdata/sharedclash/app.templ:13:10): one render, where the server panics: use another key, or share it through one handle: var H = rx.NewQueryState(KEY, INITIAL) at package level, and H.Use(ctx) in each template`, `direct.templ:10:14: Snapshot declares the key "draft" ... (by sharedkit.Draft.Use at ...:14:14)` ending with `rx.NewSnapshotState(KEY, INITIAL)`, and `handle.templ:9:13: sharedkit.Sort.Use declares the key "sort" ... (by Query at ...:15:13)` (`internal/templgen` `TestSharedKeyRefusals`, `testdata/sharedclash`)

#### Scenario: A handle and a direct call in one template
- **WHEN** a template declares `filter.Use(ctx)` twice and then `Query(ctx, "filter", "")`
- **THEN** generation fails at the direct call, `page.templ:12:10: Query declares the key "filter" a second time in this render (first by filter.Use at 10:10), where the server panics: declare it once and pass the signal, or share it through one handle: var H = rx.NewQueryState(KEY, INITIAL) at package level, and H.Use(ctx) in each template`, and not at the second `Use` (`internal/templgen` `TestErrors`: `testdata/errors/sharedmixed`)

#### Scenario: Two handles of one key
- **WHEN** a package declares `rx.NewQueryState("q", "")`, another `rx.NewQueryState("q", "")`, `rx.NewQueryFlagState("q")`, two `rx.NewSnapshotState("draft", "")` and `rx.NewMemoryState("q", "")`
- **THEN** generation fails at the second and third handle of `q` (`handles.go:7:28`, `8:32`: `URL state handle "q" has the key of the URL state handle at ...handles.go:6:28: a URL state key names one signal, which one handle declares; use that handle, or rename one`) and at the second of `draft` (`10:31`, `Snapshot handle "draft" ...`), and not at the storage handle (`internal/templgen` `TestErrors`: `testdata/errors/stateclash`)

#### Scenario: A handle whose key is outside the rule
- **WHEN** a page uses `bad.Use(ctx)` where `bad = rx.NewQueryState("_x", "")`
- **THEN** generation fails at the `Use`, `page.templ:7:10: bad.Use: the key "_x" of the handle at ...handles.go:6:11 is not an ASCII letter followed by ASCII letters, digits, -, _ and ., at most 32 bytes` (`internal/templgen` `TestErrors`: `testdata/errors/statekey`)

### Requirement: The generator warns of a layout's change to a key a template inside it reads
A Set of a render key, or a field bound to one, writes the address and renders
nothing (requirements "The generator warns of a Set of a render key" and "The
generator warns of a field bound to a render key"), judged per template; a
layout and the templates inside it share a key through one handle, so
`templstack generate` SHALL warn, without failing, when a layout calls `Set` of
a handle's signal or binds it to a field (`Bind`), and a template of a chain
inside that layout (an inner layout, a page, an error page) reads the key where
the browser does not follow it, that is, the key is a render key there. The
warning SHALL be at the layout's `Set` or `Bind`, once for each pair of that place
and reading template, and SHALL name the signal, the key, the reading template
(`PKG.TEMPLATE`), the read and its place, and the ways out. For a `Set`: `NAME.Set
changes URL state "KEY", which PKG.TEMPLATE, inside this layout, reads where the
browser does not follow it (READ, at FILE:L:C): the address changes but
PKG.TEMPLATE is not rendered again; read it there where the browser follows it
(in markup, or inside a block that builds), or link to the address instead (a
link, a GET form or ui.Go render the page for it)`. For a `Bind`: `NAME is bound
to a field, and URL state "KEY" is read by PKG.TEMPLATE, inside this layout,
where the browser does not follow it (READ, at FILE:L:C): typing changes the
address but PKG.TEMPLATE is not rendered again, so that read keeps the old value;
read it there where the browser follows it (in markup, or inside a block that
builds), or submit the field in a GET form (name="KEY"), which renders the page
again`. A template that reads the key where the browser follows it, and one that
does not use the handle, SHALL get none. The warnings SHALL come sorted by
place, then by text, in one order each time the tree is checked. The warning
crosses the templates of the chain alone, not a component a page calls. It sees
the `Use` in each template of the chain and a signal passed from it to a
component of its package; it does not see a component that calls `Use` itself (a
layout's component that binds the handle, a page's component that reads it in a
Go statement), and a package generated without its tree's root gets none.

#### Scenario: A layout's box and a page's statement
- **WHEN** a root layout binds `sharedkit.Q`'s signal to `<input { Bind(q)... }>`, a page reads `strings.ToUpper(q.Get())` in a statement, a second page reads `q.Get()` in markup, a third does not use the handle, an inner layout has a button that calls `q.Set("x")`, and a page inside the inner layout reads `len(strings.TrimSpace(q.Get()))` in a statement
- **THEN** generation of the tree succeeds with three warnings, `app.templ:20:27: q is bound to a field, and URL state "q" is read by inner.Page, inside this layout, where the browser does not follow it (q.Get(), an argument of helper len, at internal/templgen/testdata/sharedwarn/inner/page.templ:14:32): ...`, the same place for `sharedwarn.A` (`q.Get(), an argument of helper strings.ToUpper, at .../a.templ:14:30`), and `inner/layout.templ:14:31: q.Set changes URL state "q", which inner.Page, inside this layout, reads where the browser does not follow it (...): ...`, none for the page that reads in markup nor the page that does not use the handle, and twenty checks of the tree give the same list in the same order (`internal/templgen` `TestSharedKeyLayoutEditWarns`, `testdata/sharedwarn`)
