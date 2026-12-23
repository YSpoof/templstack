## MODIFIED Requirements

### Requirement: URL state in the page is checked strictly
The browser SHALL bind a signal to the URL only from an entry of a signal
table that carries the page's token, or the token of the shard answer it came
with, or from an entry inside a marker that carries that token, and that names the key, a scalar type and an initial value of that
type. It SHALL refuse a second signal bound to the same key, unless both bindings are a handle's
(requirement "A handle's declarations are one signal in the browser"), and an entry
that binds a known signal differently; an entry without a binding SHALL
reuse the signal as it is.
The words of a binding come in the order `"flag"`, `"shared"`, `"render"`, each
at most once, and a snapshot's only word is `"shared"`: a binding with words out
of order, repeated or unknown is malformed, and the browser SHALL skip it and
report it.

#### Scenario: Forged binding
- **WHEN** content placed as data carries a marker or a signal table without the token that binds a signal to `q`
- **THEN** the address bar never follows that signal

#### Scenario: Shard content
- **WHEN** a shard rendered again writes the entry of its argument `q` without a binding
- **THEN** `q` stays bound to the URL

#### Scenario: A second signal of a key that is not shared
- **WHEN** the layout binds `q` through a handle and the page binds `q` directly, or the layout binds `q` directly and the page binds it through a handle
- **THEN** the second binding is skipped, and one console error says `q q is bound to another signal: a layout and its pages share a key through one handle, rx.NewQueryState, NewQueryFlagState or NewSnapshotState, and its Use(ctx) in each template` (`browser/test/urlState.shared.test.mjs`: `a direct binding and a handle's, or two handle bindings of another initial, are refused with the way to share`)

#### Scenario: Words out of order, repeated or unknown
- **WHEN** bindings carry `shared` before `flag`, `render` before `flag` or before `shared`, `shared` twice or another word, or a snapshot's carries `render` or `shared` twice, and one carries `flag`, `shared`, `render`
- **THEN** each of the first is skipped with one console error `binding "q" skipped` naming a `malformed binding`, and the last binds `q` with no error (`browser/test/urlState.shared.test.mjs`: `binding words out of order, repeated or unknown are refused as malformed`)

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

#### Scenario: An error page under a layout
- **WHEN** a layout and the error page under it both `Use` the handle of the key `q`, and `/nothing?q=zig`, which names no page, is asked with `Accept: text/html`
- **THEN** the answer is 404 with the error page, and the layout and the page both show `zig` (`ui` `TestErrorPageSharesAHandleWithItsLayout`)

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
- **THEN** generation fails at the second and third handle of `q` (`handles.go:10:28`, `11:32`: `URL state handle "q" has the key of the URL state handle at ...handles.go:9:28: a URL state key names one signal, which one handle declares; use that handle, or rename one`) and at the second of `draft` (`13:31`, `Snapshot handle "draft" ...`), and not at the storage handle (`internal/templgen` `TestErrors`: `testdata/errors/stateclash`)

#### Scenario: A handle whose key is outside the rule
- **WHEN** a page uses `bad.Use(ctx)` where `bad = rx.NewQueryState("_x", "")`
- **THEN** generation fails at the `Use`, `page.templ:7:10: bad.Use: the key "_x" of the handle at ...handles.go:6:11 is not an ASCII letter followed by ASCII letters, digits, -, _ and ., at most 32 bytes` (`internal/templgen` `TestErrors`: `testdata/errors/statekey`)

#### Scenario: A handle whose initial value is computed
- **WHEN** a template uses `computed.Use(ctx)` where `computed = rx.NewQueryState("computed", os.Getenv("COMPUTED"))`
- **THEN** generation fails at the `Use`, `shapes.templ:32:10: computed.Use: the initial value of the handle at ...handles.go:16:16 is not a constant or a literal built of constants, which a page's view writes as the server renders it: declare the handle with one, such as "", 0, false or []string{}, and set the value in an event handler or an Effect` (`internal/templgen` `TestErrors`: `testdata/errors/statehandleshapes`)

#### Scenario: Two handles of one key in two packages
- **WHEN** a package declares `rx.NewQueryState("q", "")` and imports one that declares `rx.NewQueryFlagState("q")`, `rx.NewSnapshotState("q", "")` and `rx.NewLocalState("q", "")`
- **THEN** generation fails at the imported package's flag handle, `kit/kit.go:7:33: URL state handle "q" has the key of the URL state handle at ...handles.go:9:28: ...`, and not at its other two (`internal/templgen` `TestErrors`: `testdata/errors/stateclash`)
