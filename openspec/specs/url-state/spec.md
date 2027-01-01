# url-state Specification

## Purpose

Keeps a search term, a filter, a sort order or a page number in the URL's
query: a signal declared with `Query` starts from the page request's URL on
the server and is written back to the address bar in the browser, so it
survives a reload, can be shared as a link, and back undoes it.

## Requirements

### Requirement: Declaring URL state
`Query(ctx, key, initial)` SHALL return a signal of the render, of type
`int`, `float64`, `string` or `bool`, that is used like a signal of `State`
(`Bind`, expressions, effects, handlers, shard arguments) and whose value
lives in the page URL's query under `key`.

#### Scenario: Bound search box
- **WHEN** a page declares `{{ q := Query(ctx, "q", "") }}` and renders `<input { Bind(q)... }>`
- **THEN** the field follows `q` as for any bound signal

#### Scenario: Unsupported type
- **WHEN** a template declares `Query(ctx, "f", []string{})`
- **THEN** generation fails with a message that names the four allowed types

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
signal (`LocalStorage`, `SessionStorage`, `Memory`, `Broadcast`, `Leader`)
never is, its declarations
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

### Requirement: Initial value from the request
The server SHALL start URL state from the page request's URL: when exactly
one well-formed pair carries the key and its value is in the type's text
form within the length limit, the signal SHALL start from that value;
otherwise (absent, repeated, malformed, not canonical, too long) from
`initial`. An invalid value SHALL never cause an error status.

#### Scenario: Value in the URL
- **WHEN** `/search?q=go+lang&page=2` is requested and the page declares `q` as `string` and `page` as `int`
- **THEN** the page renders with `q` equal to `go lang` and `page` equal to 2

#### Scenario: Invalid value
- **WHEN** `/search?page=02` is requested and `page` is declared with initial value 1
- **THEN** the page renders with status 200 and `page` equal to 1

#### Scenario: Repeated key
- **WHEN** `/search?q=a&q=b` is requested
- **THEN** `q` starts from its initial value

### Requirement: Text forms of URL state
The server and the browser SHALL parse a query and write a value by one rule,
pinned in one shared table read by the tests of both: pairs split at `&` and
at the first `=`, `+` as space, percent escapes as UTF-8, a pair with a
malformed escape, invalid UTF-8 or `;` skipped; an `int` in canonical
decimal, a `float64` in the value codec's text form, a `bool` as `true` or
`false`, a `string` as itself; at most 1024 bytes per decoded value.

#### Scenario: Same verdict on both sides
- **WHEN** the shared table holds the raw query `n=%ZZ&n=5` for an `int` key `n`
- **THEN** the server and the browser both read 5

#### Scenario: Float text
- **WHEN** the URL holds `x=1.50` for a `float64` key `x` with initial value 0
- **THEN** both sides read 0

### Requirement: Where URL state is declared
URL state SHALL be declared in a page render outside every shard. A
declaration inside a shard's own render SHALL fail that render, and the
generator SHALL refuse it where it sees it in a shard component, both with a
message that says to declare it in the page and pass it as an argument.
Without a request (a context made for a test), the initial value SHALL be
used.

#### Scenario: Declared in a shard
- **WHEN** a shard component declares `Query(ctx, "q", "")`
- **THEN** generation fails with a message that says to pass the signal as an argument

#### Scenario: Passed as a shard argument
- **WHEN** the page declares `q` and passes it to a shard, and the visitor changes `q`
- **THEN** the shard is rendered again with the new value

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

### Requirement: Changes are written back
A change of URL state SHALL replace the current history entry's URL 300 ms
after the last change, never add an entry. The key's pair SHALL be set where
it was, or appended; it SHALL be removed when the value equals the initial
value. Other pairs SHALL keep their text and order and the fragment SHALL
stay. A value whose text exceeds the length limit SHALL NOT be written and
SHALL be reported once in the console; the signal keeps it.

#### Scenario: Typing
- **WHEN** a visitor on `/search?sort=new` types `go` into the field bound to `q`
- **THEN** 300 ms after the last key the address is `/search?sort=new&q=go`, and history holds no new entry

#### Scenario: Back to the initial value
- **WHEN** the visitor clears the field
- **THEN** the address becomes `/search?sort=new`

### Requirement: Writes are spaced
Two writes of URL state SHALL be at least one second apart, and nothing SHALL
be written while a navigation in place is under way. A write the browser
refuses SHALL be reported once in the console and SHALL stop nothing.

#### Scenario: A value that keeps changing
- **WHEN** a bound value changes every 400 ms for 30 seconds
- **THEN** the address is written at most once a second, and holds the last value at the end

### Requirement: Pending writes and navigation
A write of URL state not yet made SHALL be made at once when the runtime
starts a navigation and when the page is hidden, and SHALL be dropped when
back or forward changes the current entry first, with the change of URL state
held back while writes were paused for a navigation under way, which was for
the entry left (`dropWrites`). A waiting write (`Bind(s, Debounce(d))`,
`Lazy`) of a field SHALL be held by the focused field alone, or by one a press
has just left (capability `client-reactivity`, "Debounced and lazy fields"): a
field that loses the focus has that write made, also where the browser reports
no `change`. On a back or forward (a
traversal) that write SHALL be made first, in this order: the effects of the
state left run once with the typed text, the write of URL state they cause is
dropped, so that neither the entry left nor the entry reached is written to
(no `replaceState` touches either, no write comes late), then the entry
reached is shown as it was, its field included; forward alike. This holds for
a traversal within the page (URL state alone), to another page shown in
place, from a page that showed a flash, and, under the Navigation API driver,
for an entry the runtime loads as a document and for a traversal to another
document (the `navigate` event fires before the page goes); under the History
driver an entry the runtime loads as a document gets it too, while a back or
forward to another document gives the page no event, so no write is made. A
field bound to a `Query` signal itself SHALL do the same. A link, a GET form,
`ui.Go` and `ui.Replace` SHALL make the write when the navigation begins, as
before. A traversal the leave guard refuses (Navigation API driver only) SHALL
make no write at the refusal: the page stays, and the write lands after its
own wait, on the entry still shown. While a traversal makes the focused
field's waiting write, the traversal SHALL win: a navigation the effects of the
state left start (`ui.Go`, to another page or to a state-only address) SHALL do
nothing and return false (no flush, no address write, no navigation), so that
the entry reached is shown, not rewritten, and the effect ran once with the
typed text; this window is the flush of the waiting write alone, a microtask
after the traversal begins: an effect that awaits anything first and then calls
`ui.Go` is past it, its navigation SHALL take over and the back or forward SHALL
be dropped, so that the page shown and the address agree on the Go's
destination, and the waiting write of the state left is not written to the
entry the back reached; and the traversal SHALL show its entry reached
whatever dropping the write does (`then` runs in a `finally`); under the Navigation API driver the handlers of the traversal SHALL
return without showing the entry when a newer navigation took over while they
awaited the write, and a second back by the visitor meanwhile SHALL end on the
entry it reaches. Limits: a procedure an effect calls with
the typed text is an ordinary call, which the browser may cancel when the page
goes (only a leave handler's lasting call outlives it); an unrelated URL-state
write still waiting for the entry left is dropped by the Navigation API driver
on a back to another document, while without the Navigation API `pagehide`
writes it into the entry left (a `replaceState` inside a traversal's `navigate`
handler would abort the traversal).

#### Scenario: Link right after typing
- **WHEN** the visitor types into the field bound to `q` and clicks a link to another page within 300 ms, then goes back
- **THEN** the entry gone back to holds the typed value and shows it

#### Scenario: A link with typed text waiting
- **WHEN** a visitor follows a link to `/a?q=an&page=2`, types `x` into a field bound with a waiting write, and follows a link to `/b`
- **THEN** the effects of the page left see `an` and `anx`, `/b` is shown, no address is written and no shard request leaves for the typed text, under both drivers (`browser/test/navigate.waitingWritePages.test.mjs`: `history: a link with typed text waiting: the effects see it before the page leaves; nothing is written`, and `api: ...`)

#### Scenario: Back with typed text waiting
- **WHEN** a visitor follows a link to `/a?q=an&page=2`, types `x` into the focused field bound with `Debounce(300)` or `Lazy`, whose effect on the text saves it and sets `q` and `page`, and goes back before the wait ends
- **THEN** the effect saw `an`, `anx` and `` once each in that order, the address is `/a`, the field shows nothing, no shard request is made for the typed text (the requests are those of the entries: `an` and then the one reached), neither entry was written and nothing is saved late, under both drivers (`browser/test/navigate.waitingWrite.test.mjs`: `history, debounce:300: back with typed text waiting shows the entry reached as it was; the typed text reaches the effects first`, `history, lazy: ...`, `api, debounce:300: ...`, `api, lazy: ...`)

#### Scenario: Forward with typed text waiting
- **WHEN** the visitor goes back to `/a`, types `x` and goes forward to `/a?q=an&page=2`
- **THEN** the effects saw `x` once, the entry reached is shown with its field `an`, and neither entry was written, under both drivers (`browser/test/navigate.waitingWrite.test.mjs`: `history: forward with typed text waiting shows the entry reached as it was`, and `api: ...`)

#### Scenario: A field bound to the key itself
- **WHEN** the field is bound to the `Query` signal `q` and the visitor types `x` and goes back
- **THEN** the effects saw the typed text once, the address is `/a`, `q` is empty and neither entry was written, under both drivers (`browser/test/navigate.waitingWrite.test.mjs`: `history: back with typed text waiting in a field bound to URL state itself`, and `api: ...`)

#### Scenario: Forward to another page
- **WHEN** the visitor goes back from `/b` to `/a`, types `x` and goes forward, and, in another run, `/b?tab=` was the entry (a URL state the writer would write as `/b`)
- **THEN** the effect saw `x` once, `/b` is shown, no entry is written and `/b?tab=` keeps its address, under both drivers (`browser/test/navigate.waitingWritePages.test.mjs`: `history: forward to another page with typed text waiting: the page left's effect sees it once; nothing is written`, `history: forward to another page's entry with its URL state written out: the entry keeps its address`, and `api: ...`)

#### Scenario: Back from a flashed page
- **WHEN** a page `/a` shows a flash, the visitor types `x` and goes back
- **THEN** the effect saw `x`, the page was fetched and is shown as it was without the flash and no entry was written, under both drivers (`browser/test/navigate.waitingWritePages.test.mjs`: `history: back from a flashed page with typed text waiting: fetched, shown as it was; nothing is written`, and `api: ...`)

#### Scenario: A traversal to a document
- **WHEN** a visitor types `x` and goes forward to an entry the runtime does not know (loaded as a document)
- **THEN** the effects saw `x` once before the load and nothing is written, under both drivers; under the Navigation API driver a traversal to another origin's document does the same (`browser/test/navigate.waitingWriteDocument.test.mjs`: `history: forward to an entry loaded as a document with typed text waiting: the effects see it before the load`, `api: ...`, `api: back to another document with typed text waiting: the effects see it before the page leaves`)

#### Scenario: A traversal the leave guard refuses
- **WHEN** a visitor types `x` and goes forward under the Navigation API driver and the leave guard's question is answered no
- **THEN** nothing is saved at the refusal and the page stays on `/a`; 300 ms later the effects saw `x` and the signal is set, and 3 seconds later the address is `/a?q=x` on the entry still shown (`browser/test/navigate.waitingWritePages.test.mjs`: `api: a forward the leave guard refuses keeps the page and its waiting write, which lands after its delay`)

#### Scenario: A navigation the effects of the state left start
- **WHEN** a visitor follows a link to `/a?q=an&page=2`, types `x` into the focused field, whose effect on text ending in `x` calls `ui.Go` to `/b` (in another run to `/a?q=zz`), and goes back before the wait ends
- **THEN** the `Go` returned false once, the effect saw `an` and `anx` and `` once each, the address is `/a`, the field shows nothing and `/a` is shown, no entry was written and no entry was added, and under the Navigation API driver no `replaceState` ran, under both drivers (`browser/test/navigate.waitingWriteGo.test.mjs`: `history: back while an effect of the typed text calls ui.Go to /b: the Go is not started; the entry reached is shown`, `history: ... to /a?q=zz: ...`, and `api: ...`)

#### Scenario: An effect that awaits and then navigates
- **WHEN** a visitor follows a link to `/a`, types `x` into the focused field, whose effect on text ending in `x` awaits something settled and then calls `ui.Go` to `/b`, and goes back before the wait ends
- **THEN** the `Go` is started, `/b` is shown at the address `/b`, the entry the back reached keeps its address (`/a`) and no `replaceState` ran under the Navigation API driver, under both drivers (`browser/test/navigate.waitingWriteLateGo.test.mjs`: `history: back while an effect of the typed text awaits, then calls ui.Go: the Go's page is shown at its address, the entry reached is not written`, and `api: ...`)

#### Scenario: A second back while the first makes the write
- **WHEN** a visitor follows a link to `/a?q=an&page=2`, then to `/a?q=b&page=3`, types `x` and goes back twice at once (a second back while the first makes the write)
- **THEN** the effects saw `bx` once, the address is `/a` with its field empty and nothing pending, the entries are those of before and none was written, under both drivers (`browser/test/navigate.waitingWriteGo.test.mjs`: `history: a second back while the first makes the waiting write: the entry it reaches is shown`, and `api: ...`)

#### Scenario: A change held back while writes are paused
- **WHEN** writes are paused for a navigation, a URL-state signal changes, back or forward drops the waiting writes, and writes resume
- **THEN** nothing is written to the address (`browser/test/runtime.urlstate.test.mjs`: `dropWrites forgets a change held back while writes are paused`)

#### Scenario: Back while a write waits for a press
- **WHEN** a field lost the focus to a press, its write waits, and the visitor goes back
- **THEN** the effects saw the typed text once, the entry reached is shown with its own field, and no write comes late (`browser` `navigate.waitingWritePress.test.mjs`: `history, lazy: back makes the write that waits for a press, once`, `history, debounce:300: ...`, `api, lazy: ...`, `api, debounce:300: ...`)

### Requirement: Back and forward between URL states
Back or forward to an entry of the page on screen that differs from the
current URL only in the page's URL-state keys, none of them a render key
(requirement "Render keys"), SHALL set each such signal from the entry's URL
(its initial value when absent or invalid), restore the entry's scroll
position, and fetch nothing. An entry that differs in a render key SHALL be
shown as any navigation in place to the same page. A page on screen whose
render showed a flash has no URL-state keys for this and no entry that counts
as its own (requirement "A flash goes with the next navigation"): every entry
is fetched, one of the same address and one of another fragment included,
under both drivers.

#### Scenario: Back to the previous page number
- **WHEN** a visitor on `/posts?page=2`, reached by a link from `/posts`, goes back
- **THEN** `page` is 1, the shards that take it render again, and the page itself is not fetched

#### Scenario: Back over a render key
- **WHEN** a visitor on `/a`, whose key `page` is a render key, follows a link to `/a?page=2` and goes back, under the History driver and under the Navigation API driver
- **THEN** the address is `/a`, the page was requested for `/a?page=2` and again for `/a`, and the body is the one answered for `/a` (`browser/test/navigate.renderKeys.test.mjs`: `history: back over a render key change shows the earlier page again`, `api: back over a render key change shows the earlier page again`)

#### Scenario: Back from a flashed page to a state entry
- **WHEN** a visitor on `/a` follows a link to `/b`, then to `/b?tab=z` (URL state the page follows), submits a form whose redirect to `/b` sets a flash `Saved`, goes back and then forward, under both drivers
- **THEN** back fetches `/b?tab=z` and shows it without the flash, as a fresh load does, and forward shows `/b` without the flash (`browser/test/navigate.flashed.test.mjs`: `history: back from a flashed page to a state entry of the same page is fetched; forward again shows no flash`, and `api: ...`)

### Requirement: Links that change only URL state
A link or GET form followed in place whose destination has the page's path,
no fragment, and differs from the current URL only in the page's URL-state
keys, none of them a render key (requirement "Render keys"), the other pairs
compared by key (requirement "Query pairs are compared by key"), SHALL add a
history entry (or replace it when asked), set the signals from the
destination, keep the scroll position, fetch and prefetch nothing, and fire
`templstack:navigate`. Any other destination SHALL be navigated as before,
and so SHALL every destination from a page on screen whose render showed a
flash (requirement "A flash goes with the next navigation").

#### Scenario: Pager link
- **WHEN** a visitor on `/posts` clicks `<a href="/posts?page=2">`, and `/posts` declares `page` and reads it only where the browser follows it
- **THEN** the address is `/posts?page=2`, `page` is 2, a history entry was added and no request for `/posts?page=2` was made (`browser/test/navigate.urlstate.test.mjs`: `history: a link that changes only URL state sets the signal, adds an entry and fetches nothing; back sets it again`, and `api: ...`)

#### Scenario: Another parameter
- **WHEN** the link is `/posts?page=2&tag=go` and `tag` is not declared
- **THEN** the destination is fetched and shown as for any link

#### Scenario: A render key beside a followed key
- **WHEN** the page `/a` declares `page` as a render key and `add` as a presence flag every read of which is followed, and a visitor follows a link to `/a?add=`
- **THEN** the signal `add` is true, the address is `/a?add=` and nothing was fetched, under both drivers (`browser/test/navigate.renderKeys.test.mjs`: `history: a link that changes a followed key alone beside a render key fetches nothing`, and `api: ...`)

#### Scenario: Other pairs in another order
- **WHEN** a visitor on `/a?a=1&utm=x&b=2`, a page whose `a` and `b` are render keys and `f` a followed key, follows the link `/a?b=2&utm=x&f=1&a=1`, then goes back and forward, under both drivers
- **THEN** nothing is fetched, each entry keeps its own address, and `f` is set by the entry (`browser/test/navigate.pairOrder.test.mjs`: `history: a link and back and forward between the same pairs in another order fetch nothing`, and `api: ...`)

### Requirement: Go and Replace to URL state
`ui.Go` and `ui.Replace` to a destination that differs from the current URL
only in the page's URL-state keys, none of them a render key (requirement
"Render keys"), SHALL set the signals from the destination without a fetch,
adding or replacing the history entry, and SHALL resolve as any navigation
shown. From a page on screen whose render showed a flash they SHALL fetch the
destination (requirement "A flash goes with the next navigation").

#### Scenario: Next page from a handler
- **WHEN** a handler on `/posts` runs `ui.Go("/posts?page=2")` and `/posts` declares `page`, which it reads only where the browser follows it
- **THEN** `page` is 2, a history entry was added and no request for the page was made (`browser/test/navigate.urlstate.test.mjs`: `history: ui.Go to a URL-state change sets the signal without a fetch`, and `api: ...`)

### Requirement: URL-state changes keep the document
A navigation that changes only URL state SHALL set no pending mark and SHALL
NOT ask the leave guard: the document and its unsaved input stay, and so does
the page's local state, a counter or a field no address holds. What the page
then shows SHALL be what a fresh load of the address it ends at shows in its
region text, title, current-link marks and field values, local state apart.

#### Scenario: Guarded page
- **WHEN** a leave guard is true and the visitor follows a pager link that changes only `page`
- **THEN** no confirmation appears and the signals are set

#### Scenario: Local state and a fresh load
- **WHEN** a visitor arrives by clicks at `/filter`, which reads `tag` only where the browser follows it (a text, an attribute, a block), raises a local counter twice, types `kept` into a local field, follows the filter links `?tag=sweet`, `?tag=salty`, goes back, forward, and follows `?tag=all`, in both navigation modes (`ui.ServerNavigation`)
- **THEN** after each step the counter reads 2 and the field `kept`, and the page's region text, title, current-link marks and field values equal those of a fresh load of the address, in a tab of its own browser context (`browser/e2e/freshload` `TestFreshLoad`: `server/filter` and `views/filter`, steps `more twice`, `filter sweet`, `filter salty`, `back`, `forward`, `filter all`, and the page's `check`)

### Requirement: URL state without JavaScript
The server render of a URL SHALL reflect its URL state, so a visitor without
JavaScript and a search engine get the state the URL names.

#### Scenario: Shared link
- **WHEN** a client without JavaScript requests `/search?q=go`
- **THEN** the response shows the results for `go`

### Requirement: Presence flags
`QueryFlag(ctx, key)` SHALL return a `bool` signal of the render that is URL
state under `key` by presence: true when the address holds exactly one
well-formed pair with the key, whatever its value; false otherwise (none,
repeated, over the length limit). Both sides SHALL read it by one rule,
pinned in the shared table. Its key and place SHALL follow `Query`'s rules.

#### Scenario: Empty value
- **WHEN** `/?add=` is requested and the page declares `QueryFlag(ctx, "add")`
- **THEN** the page renders with the flag true

#### Scenario: Absent key
- **WHEN** `/` is requested
- **THEN** the flag is false

#### Scenario: Any value
- **WHEN** `/?add=false` is requested
- **THEN** the flag is true

#### Scenario: Repeated flag
- **WHEN** `/?add&add=1` is requested
- **THEN** the flag is false on the server and in the browser

### Requirement: Writing a presence flag
Setting a flag true SHALL write the key with an empty value (`key=`) where
its pair was, or appended, unless the address already reads true, which
SHALL be left as it is; setting it false SHALL remove every pair of the key.
History entries, the spacing of writes, pending writes, back and forward and
links that change only URL state SHALL treat a flag as any URL state.

#### Scenario: Open
- **WHEN** a handler on `/` runs `add.Set(true)`
- **THEN** 300 ms later the address is `/?add=`, and history holds no new entry

#### Scenario: Close
- **WHEN** the flag is set false on `/?sort=new&add=`
- **THEN** the address becomes `/?sort=new`

#### Scenario: A value is kept
- **WHEN** the address is `/?add=1` and the flag, true, is set true again or another key is written
- **THEN** the pair stays `add=1`

#### Scenario: Link to the flag
- **WHEN** a visitor on `/` clicks `<a href="/?add=">`
- **THEN** the flag is true, a history entry was added and the page was not fetched; back sets it false

### Requirement: Render keys
A key of URL state whose signal has a use the browser does not follow SHALL be
a render key. The generator SHALL decide it: the key of a `Query` or
`QueryFlag` call with a constant key, WHEREVER THE CALL IS WRITTEN, is a render
key unless EVERY use of its signal is one the browser follows. A call declared
by a `{{ }}` statement (`{{ page := Query(...) }}`, `{{ var page = Query(...)
}}`, or `{{ var page Signal[int] }}` then `{{ page = Query(...) }}`: an
assignment with `=` is traced as a declaration) is judged by the uses of its
variable; a call written where its signal is used is judged by that use, as a
declared one is. The browser follows
a use inside a function literal (a handler, an `Effect`'s function) or a
marker (`@Text`, `@Effect`, a bound attribute, a `Derived` and the like, whose
arguments follow their state), inside a block the browser renders again, the
signal given to a shard placement (the server renders the shard again when it
changes), and the signal given to a component of the same package whose own
uses of the parameter are all followed, judged the same way through the
components that pass it on. A use that makes a render key: a `Get` in a `{{ }}`
statement outside every block (`{{ n := page.Get() }}`, a resource read's
argument as in `{{ list := posts.Get(ctx, page.Get()) }}`, the initial value
of another signal as in `{{ shown := State(ctx, open.Get()) }}`, a term that a
function literal captures later as in `{{ term := q.Get() }}`) or in a
component's argument outside every block (`@Pager(page.Get())`); the signal
given to a component (by a variable or by the call written as the argument,
`@Pager(Query(ctx, "page", 1))`) that does not follow every use of its parameter
(`@Pager(page)` whose body reads it in a statement, also through a component
that passes it on), or to a component of another package, a method or a
component value, which the generator cannot read and counts as a render key;
any other use outside function literals and markers and outside every block,
as an argument of a helper (`offset(page)`) or a method value (`page.Get`); a
function literal called during the render, which runs there: one called at
once (`{{ m := func() int { return c.Get() }() }}`) or through a local
variable declared in a statement (`{{ f := func() int { return c.Get() } }}`
then `{{ n := f() }}`), in a statement or a component's argument outside every
block, whose body names the signal (a handler's literal, which the render does
not call, stays followed); a function literal given to a helper, inline or by
its local variable's name, which may call it there (`{{ n := twice(func() int {
return c.Get() }) }}`, `{{ n := twice(f) }}`), and a literal another literal's
body names, each followed once; only the calls that keep a literal for later do
not count, those of package `on` (a handler) and a component's, whose literal
is treated as a handler, and `ui.OncePerRequest`'s function runs during the
render and counts. A literal such a call keeps for later is kept the same
written inline or given by the name of a local variable: the call does not
read it during the render and it makes no render key, unless a statement
calls the variable too (`{{ h() }}`), which runs it; a use of a value `Derived` from the key that is one
of these, also through a second `Derived`; a read inside a block that stops (a block the browser does
not render again, which only the server renders); and a title computed from
such a value, which is one more use of it. A `Peek` of the signal, or of a value
`Derived` from it, SHALL be no use that makes a render key, in a `State`'s
seed, a helper's argument or a `Derived`'s expression alike, and a `Derived`
that only peeks follows nothing: a key whose every other use is followed is no
render key. Only the signal `Peek` is called on is not followed: what its
receiver reads on the way (`rows[p.Get()].Peek()`) is an ordinary use
(requirement "Peek reads a value without following it"). The
generator SHALL write a render
key's `Query` or `QueryFlag` call in the server's generated code as
`templstackref.RenderKey(...)`, whose signal's binding carries the member
`"render"` after the initial value (after `"flag"` for a presence flag), and
the page's view SHALL declare it with `$.query(b, key, type, initial, true)` or
`$.queryFlag(b, key, true)`, so a page the server rendered and one the browser
rendered treat a key alike. A render key SHALL reach a page the server
rendered also when no markup reads its signal: `RenderKey` SHALL hold the
signal for the page's signal table, which SHALL then carry its entry with the
binding and the word `"render"` (a page with no render key gains no bytes),
and the runtime SHALL bind such entries before it walks the page, on a first
load and on a region the server rendered, so that the registry holds the key
as a view's declaration does and the links read its declared default: the
runtime SHALL mark the links of the document (requirement "Which links are
current" in `client-navigation`) once every key of the page is bound, on a
first load and on a body swap, after the page's and the region's held render
keys are bound (a page whose region the runtime skips binds its held keys with
the page's context before the marks). The entries of the page region (identities of its scope, `"0:"` and
`"0."`) SHALL be bound with the region's context, the others with the page's:
on a first load by `startRegion` for the region's, on a swap of the region or
a `RefreshPage` by `bindRegion`, so that the region's release ends its keys
and, after a navigation in place to another address of the same page, the key
is bound to the new region's signal, and a later write of another key keeps
the new value (`page=2`) on the address, as the old region's signal wrote
nothing any more. The browser SHALL accept the words `flag` and `render` after a
URL-state binding's initial value in that order, each once, and refuse any
other form (a console error, the signal not bound), as it refuses a malformed
binding. A render key SHALL stay URL state (the key space, the write-back and
the initial value are as for any key) but SHALL NOT be one of the keys whose
change alone is "a change of URL state alone": wherever these specifications
say a navigation changes only URL state or only the page's URL-state keys, a
render key is not counted. A navigation that changes a render key is a
navigation in place that shows the page as a fresh load shows it, but for what
it keeps (requirement "The page's `State` is kept across a navigation that changes a render key"): the `State` of the page that the framework can tell is the same
`State`, an open dialog or popover and the focus, by `id`; every other `State`
starts again from its seed, and the refs, effects, `on.Mount`, a half-typed
field that is not bound and the `State` of the shards inside the page start
again, as on a fresh load; a change of a key whose every use is followed keeps
everything.
A key written where it is used SHALL be judged by that use: as the argument of
a component of the same package, by the callee's own uses of the parameter (read
only in markup: followed, no render key; read in a statement: a render key,
also through any chain of components that pass it on, as `step in
inlineSteps`); given to a component of another package, to a method template
or to a Go function that returns a component: a render key, `given to NAME,
which the generator does not read (a component of another package or module, a
method or a component value)`; as a field of a struct literal, as a helper's
argument, as the receiver of a `.Get()` in a statement or in a component's
argument, written in the content a component receives (`children`) and then
judged as any call there, or inside a function literal a statement calls: a
render key; declared or read inside a block that stops: a render key (a
`Query` declared in a block stops it). A bare `{{ Query(...) }}` statement,
whose signal nothing uses, SHALL be no use, and a key assigned with `=` and
never read in a way the browser does not follow SHALL be no render key. A
cycle of components
that pass a parameter to each other SHALL be resolved: a verdict reached while
a component of the cycle is still being judged SHALL NOT be kept as unfinished,
so that the key is judged again once the cycle is done, and the answer is the
same whichever component the key is given to first. The keys a page's view
declares with `true` SHALL be those the server's code of the page marks with
`RenderKey`, and those `templstack generate -explain` lists for its file, in
every route tree and fixture of the repository.
These limits stand: a
signal given to a component of another package is conservatively a render key;
`Set` or `Bind` of the signal of a key warns where the key is written and
where it is a signal parameter of a component, once for each render key given
to that parameter, through any chain of components (requirements "The generator
warns of a Set of a render key" and "The generator warns of a field bound to a
render key"); a `State` seeded from a key with `Get` (also through a `Derived`, or in
a component that is given it) makes it a render key, even when an `Effect`
keeps that `State` current, as the generator does not match effects to seeds;
a statement of a layout read with a reused frame is not rendered again;
and a field bound to a render key leaves the reads of statements stale until a
navigation (the generator warns of it, requirement "The generator warns of a
field bound to a render key"); a component that calls a function parameter
during its render is not traced (a literal given to a component counts as a
handler).

#### Scenario: Reads that make a render key
- **WHEN** a route tree has a page that reads `page` in `{{ list := items.Get(ctx, page.Get()) }}`, a page that reads it in `{{ n := page.Get() }}` and in a text, and a page that gives `page.Get()` to a component outside a block, reads `open` in `State(ctx, open.Get())` and `q` in `{{ term := q.Get() }}` captured by a function literal
- **THEN** the generated server code writes `templstackref.RenderKey(Query(ctx, "page", ...))` three times, `RenderKey(QueryFlag(ctx, "open")` once and `RenderKey(Query(ctx, "q", ...))` once, and the views declare `page` three times, `open` and `q` with `true` (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys`: `Statement`, `Both`, `Given`)

#### Scenario: Reads that follow
- **WHEN** a page reads `page` and `open` only in a text, in the condition of an `if`, in a `Derived` and in a handler
- **THEN** neither key is written with `RenderKey` and neither view declaration carries `true` (`internal/templgen` `TestRenderKeys`: `Markup`)

#### Scenario: The binding
- **WHEN** the server renders `ref.RenderKey(rx.Query(ctx, "page", 1))` and `ref.RenderKey(rx.QueryFlag(ctx, "add"))` on `/?page=3`, and the same call around `rx.State(ctx, 1)`
- **THEN** the entries' bindings are `["q","page","1","render"]` and `["q","add",false,"flag","render"]`, and the state's entry has none (`rx` `TestRenderKeyEntriesCarryRender`)

#### Scenario: The binding is checked strictly
- **WHEN** a signal table binds `["q","page","1","render"]`, a flag `["q","open",false,"flag","render"]`, and then `["q","a","","render","flag"]`, `["q","b","","render","render"]` and `["s","c","render"]`
- **THEN** the first two are bound, `page` and `open` are URL-state keys but not state keys (keys whose change alone renders nothing), and three console errors report the others (`browser/test/runtime.urlstate.test.mjs`: `a render key binds in Query's key space, checked strictly, and is no state key`)

#### Scenario: A view declares a render key
- **WHEN** a page's view declares `page` with `$.query(b, "page", "i", 1n, true)` and `sort` without the flag, and the page is rendered by the browser for `/a?page=2`
- **THEN** `page` is bound as URL state and is not a state key, `sort` is (`browser/test/blockIsland.renderKey.test.mjs`: `a view's render key: a navigation that changes it renders the page again for the new address; a followed key changes alone`)

#### Scenario: Every use of a signal is judged
- **WHEN** a route tree has a page that gives `pager` to a component that reads it in a statement (`{{ cur := page.Get() }}`) and `outer` to a component that passes it on to that one, a page that reads `off` in `offset(off)` as a resource's argument and `m` as the method value `m.Get`, a page that reads a value `Derived` from `d` in a statement and one `Derived` twice from `e` in a statement, a page that reads `s` in an `if` whose body holds a `<script>`, which stops the block, a page that declares `v` with `{{ var v = Query(ctx, "v", 1) }}` and reads it in a statement, and a page that binds a field to `bq` and reads it in a statement
- **THEN** the generated server code writes `templstackref.RenderKey(Query(ctx, ...))` for `pager`, `outer`, `off`, `m`, `d`, `e`, `s`, `v` and `bq`, in that order, and the page's view declares each with `true` and no other (`internal/templgen` `TestRenderKeyUses`, `testdata/renderkeys/uses.templ`: `Passed`, `Helper`, `Derive`, `Stopped`, `VarDecl`, `Bound`)

#### Scenario: Uses the browser follows
- **WHEN** a page gives `shown` to a component that shows it in a text, `card` to a shard placement, and reads a value `Derived` from `f` in a text only
- **THEN** none of the three is a render key (`internal/templgen` `TestRenderKeyUses`: `Passed` and `Derive` of `testdata/renderkeys/uses.templ`)

#### Scenario: Keys that are peeked
- **WHEN** a page peeks `p1` in a `State`'s seed, `p3` in a helper's argument there and `p4` in a `Derived` read in a statement, and reads `p2` with `Peek` in a seed and with `Get` in a statement
- **THEN** of these four only `p2` is written with `templstackref.RenderKey` on the server and listed as a render key, with the use `p2.Get(), a read in a statement`; the `Set` of `p2` warns and those of `p1`, `p3` and `p4` do not (`internal/templgen` `TestRenderKeyPeek`, `TestRenderKeys`, `testdata/renderkeys/peek.templ`: `Peeked`, `renderkeys.golden`)

#### Scenario: A peeked receiver's own reads
- **WHEN** a page seeds `s5` with `rows[p5.Get()].Peek()` and `s6` with `pick(rows, p6.Peek()).Peek()`, `rows` being a slice of `State` signals, and a handler calls `p5.Set(1)` and `p6.Set(0)`
- **THEN** `p5` is written with `templstackref.RenderKey` and listed with the use `p5.Get(), the seed of State s5`, and its `Set` warns with the way out of a seed; `p6` is no render key and its `Set` does not warn (`internal/templgen` `TestRenderKeyPeek`, `TestRenderKeys`, `testdata/renderkeys/peek.templ`: `Peeked`, `renderkeys.golden`)

#### Scenario: A dialog opened by its address
- **WHEN** a page seeds `shown` with `shownDialog(add.Peek(), rename.Peek())` from the keys `add` (a presence flag) and `renameModel`, and an `Effect` over `rename.Get()` sets `shown`, and a handler calls `rename.Set("")` and `add.Set(false)`
- **THEN** neither key is a render key, no `Set` warns, and no key is listed for the page (`internal/templgen` `TestRenderKeyPeek`, `testdata/renderkeys/peek.templ`: `Dialog`)

#### Scenario: A search that keeps the last settled view
- **WHEN** a page binds a field to `Query(ctx, "search", "")` with `Bind`, derives `v` from a resource read of the key, and gives `v` to `Results`, which seeds a `State` with `v.Get()` and keeps it current with an `Effect`
- **THEN** `search` is a render key, listed with the use `v.Get() in Results, the seed of State shown, through v, a Derived of it` at the seed's place, and the field's `Bind` warns with the way out of a seed (requirement "The generator warns of a field bound to a render key"); the same page whose `PeekResults` seeds with `v.Peek()` has no render key and no warning (`internal/templgen` `TestRenderKeyPeek`, `testdata/renderkeys/peek.templ`: `Search`, `PeekSearch`, `renderkeys.golden`)

#### Scenario: A function that OncePerRequest runs
- **WHEN** a page reads `page.Get()` in the function it gives to `ui.OncePerRequest` in a statement
- **THEN** the key is a render key (`internal/templgen` `TestRenderKeyOncePerRequest`, `testdata/renderkeys/once.templ`: `Once`)

#### Scenario: A search in a GET form beside a pager
- **WHEN** the page of recipe 3.3 reads `rq` (a search term) and `rpage` in statements, with a search in a GET form and a pager
- **THEN** both are render keys and the file generates without a warning (`internal/templgen` `TestRenderKeyUses`, `testdata/renderkeys/recipe.templ`)

#### Scenario: A render key no markup reads reaches the table
- **WHEN** a render of `/?page=3` calls `ref.RenderKey(rx.Query(ctx, "page", 1))` and nothing reads the signal, and another render calls `rx.Query(ctx, "page", 1)` plainly
- **THEN** the first signal table holds `"s":[[0,"i","3",["q","page","1","render"]]]` and the second table is empty (`rx` `TestRenderKeyInTheTable`)

#### Scenario: The default-value link on a fresh load
- **WHEN** a page the server rendered carries the entry `["q","page","1","render"]` in its signal table, no marker reads `page`, it holds links to `/items?page=1` and `/items?page=2`, and the address is the bare `/items`
- **THEN** `page` is bound before the walk, a URL-state key and no state key, and the link to `?page=1` is the one marked current (`browser/test/urlState.tableKeys.test.mjs`: `a render key only the signal table holds is bound before the walk: the default-value link is current on the bare address`)

#### Scenario: A link that changes a key only the table holds
- **WHEN** the same kind of page is shown by a History driver and a link to `/a?page=2` is followed
- **THEN** the page is fetched for `/a?page=2` and shown: an ordinary navigation, not a change of URL state alone (`browser/test/urlState.tableKeys.test.mjs`: `history: a link that changes a render key only the signal table holds is an ordinary navigation`)

#### Scenario: A key of the page region after a navigation in place
- **WHEN** a page the server rendered holds a render key `page` of its page region, which the signal table carries, and a visitor follows a link to `/a?page=2` (a region swap), or a link to another page of the layout (a body swap), or the page refreshes in place (`RefreshPage`), then a layout control writes another key `tab`, and the old region's signal is set to 9
- **THEN** the new region's signal is bound and holds 2, the address holds `page=2` and `tab=y`, the old signal writes nothing, and no console error says the key is bound to another signal (`browser/test/navigate.regionRenderKey.test.mjs`: `after a region swap to page 2 the new region's key is bound and another key's write keeps page=2`, `after a body swap to page 2 ...`, `after a refresh in place the region's key is the new region's`)

#### Scenario: A function literal called during the render
- **WHEN** a page reads `c1` in `{{ m := func() int { return c1.Get() }() }}` and `c2` in a literal `f` called as `{{ n := f() }}`, `c4` in a literal given to a helper `twice(func() int { return c4.Get() })`, `c5` in a literal `f5` given to it by name, `c6` in a literal `f6` that another literal `g6` calls, and a handler's literal `func() { c3.Set(c3.Get() + 1) }` reads `c3`, and a literal `func() { c7.Set(c7.Get() + 1) }` given to a component through `on.Click` reads `c7`
- **THEN** the server's generated code writes `RenderKey` for `c1`, `c2`, `c4`, `c5` and `c6` and not for `c3` and `c7` (`internal/templgen` `TestRenderKeyUses`, `testdata/renderkeys/uses.templ`: `Called`, the rows `c1` to `c7`, and `renderkeys.golden`)

#### Scenario: A literal kept for later, written or named
- **WHEN** a page declares `c8` and `c9`, a local literal `h8` that sets `c8` from `c8.Get()` and one `h9` that sets the `State` `shown` from `c9.Get()`, gives each to `on.Click` by name inside an `if` whose block stops (it holds a `<script>`), and calls `h9()` in a statement
- **THEN** the server's generated code writes `RenderKey` for `c9` and not for `c8`, so that a named literal given to `on.*` is kept for later as an inline one is, and a statement that calls it makes the read (`internal/templgen` `TestRenderKeyUses`, `testdata/renderkeys/uses.templ`: `Called`, rows `c8` and `c9`, and `renderkeys.golden`)

#### Scenario: A key of the region the runtime skips
- **WHEN** a page the server rendered carries the entry `["0:1","i","1",["q","page","1","render"]]` in its signal table, its page region's comments stand in a table, so that the runtime skips the region, and the layout's header holds a link to `/a?page=1` before it
- **THEN** the key is bound with the page's context, `page` is 1, and the header link is marked current; a navigation away swaps the body and binds the key anew, with no console error that it is bound to another signal (`browser/test/navigate.skippedRegionKey.test.mjs`: `a skipped region's render key is bound with the page, and the link holding its default is marked`, `a navigation from a page whose region was skipped swaps the body and binds the key anew`)

#### Scenario: A key written as a component's argument
- **WHEN** a page writes `@shows(Query(ctx, "inlineMarkup", ""))` whose callee reads the parameter only in markup, `@reads(Query(ctx, "inlineStatement", ""))` whose callee reads it in a statement, and `@chain1(Query(ctx, "chain", ""))` where `chain1` passes it to `chain2`, which passes it to `chain3`, which reads it in a statement
- **THEN** `inlineMarkup` is no render key, and `inlineStatement` and `chain` are, with the uses `s.Get() in reads, a read in a statement` and `s.Get() in chain3 in chain2 in chain1, a read in a statement` (`internal/templgen` `TestRenderKeyShapes`, the rows `inlineMarkup`, `inlineStatement`, `chain`)

#### Scenario: A key given to a component the generator does not read
- **WHEN** a page writes `@kit.SearchBox(Query(ctx, "otherPackage", ""))`, `@thing{}.Show(Query(ctx, "methodTemplate", ""))` and `@goShow(Query(ctx, "goFunction", ""))`, a component of another package, a method template and a Go function that returns a component
- **THEN** each key is a render key, with the use `given to kit.SearchBox, which the generator does not read`, `given to thing{}.Show, ...` and `given to goShow, ...` (`internal/templgen` `TestRenderKeyShapes`, the rows `otherPackage`, `methodTemplate`, `goFunction`)

#### Scenario: A key in a struct, a helper, a read and children
- **WHEN** a page writes `options{S: Query(ctx, "structField", "")}`, `length(Query(ctx, "helperArgument", ""))`, `@plain(Query(ctx, "getInArgument", "").Get())`, `@wrap() { @reads(Query(ctx, "children", "")) }` and `func() string { return Query(ctx, "funcLiteral", "").Get() }()` in a statement
- **THEN** each is a render key: `Query(ctx, "structField", ""), a read in a statement`, `Query(ctx, "helperArgument", ""), an argument of helper length`, `Query(ctx, "getInArgument", "").Get(), an argument of component plain`, `s.Get() in reads, a read in a statement` and `(func() string literal)(), a read in a statement` (`internal/templgen` `TestRenderKeyShapes`, the rows `structField`, `helperArgument`, `getInArgument`, `children`, `funcLiteral`)

#### Scenario: A key declared or read inside a block that stops
- **WHEN** a page declares `blockStops` with `Query` inside an `if` block that holds a `<script>`, and reads it there, and the page `QueryBlock` of the pageviews tree declares `q` in a block
- **THEN** the key is a render key with the use `a read in a block that stops`, listed for the page, the page's view stopping at the declaration (`internal/templgen` `TestRenderKeyShapes`, the row `blockStops`; `cmd/templstack` `TestExplain`, `testdata/explain.golden` `/queryblock`, and `TestExplainAll`, `testdata/explainall_json.golden`)

#### Scenario: A Query declared in a block that stops
- **WHEN** a page declares `{{ q := Query(ctx, "declaredInABlock", "") }}` inside an `if` block over a `State` and reads `q.Get()` there
- **THEN** the key is a render key with the use `a read in a block that stops`: a block that declares a `Query` stops, so the page's view has no translating form of it (`internal/templgen` `TestRenderKeyShapes`, the row `declaredInABlock`, which asserts that use)

#### Scenario: A key whose key is no constant
- **WHEN** a page writes `@shows(Query(ctx, key, ""))` where `key` is a parameter of the template
- **THEN** generation fails with `page.templ:6:20: the key of Query has to be a constant of type string, such as "q"`, as for a declared one (`internal/templgen` `TestRenderKeyInlineKeyConstant`)

#### Scenario: A key assigned with =, and a Query written alone
- **WHEN** a page writes `{{ var q Signal[string] }}` then `{{ q = Query(ctx, "assigned", "") }}` read in markup, the same with `assignedRead` read in a statement, and `{{ Query(ctx, "bare", "") }}`
- **THEN** `assigned` and `bare` are no render keys, and `assignedRead` is one with the use `q.Get(), a read in a statement` (`internal/templgen` `TestRenderKeyShapes`, the rows `assigned`, `assignedRead`, `bare`)

#### Scenario: A key given to two call sites, and to a cycle of components
- **WHEN** a page gives `Query(ctx, "twoCallSites", "")` to `readsTwice`, which a second call gives a `State`, and two pages give a key to `cycleA` and to `cycleB`, which pass their parameter to each other, `cycleA` also giving it to `cycleC`, which reads it in a statement
- **THEN** `twoCallSites`, `cycleFirst` and `cycleThroughB` are render keys, with the uses `s.Get() in readsTwice, a read in a statement`, `s.Get() in cycleC in cycleA, a read in a statement` and `s.Get() in cycleC in cycleA in cycleB, a read in a statement` (`internal/templgen` `TestRenderKeyShapes`, the rows `twoCallSites`, `cycleFirst`, `cycleThroughB`)

#### Scenario: Keys written where they are used
- **WHEN** the page `Inline` writes `@inlineSteps(Query(ctx, "step", 1), false)`, `@Shown(Query(ctx, "shownInline", 1))`, `Query(ctx, "read", 1).Get()` in a statement, `offset(Query(ctx, "helped", 1))`, `@kit.SearchBox(Query(ctx, "boxed", ""))`, `stepOptions{Step: Query(ctx, "fielded", 1)}` and `QueryFlag(ctx, "flagged").Get()` in a statement
- **THEN** the server's code writes `RenderKey` around `step`, `read`, `helped`, `boxed`, `fielded` and `flagged` in that order and not around `shownInline`, and each is listed with its call site and the use, `step` with `step in inlineSteps, a read in a statement` at the callee's read (`internal/templgen` `TestRenderKeyInline`, `testdata/renderkeys/inline.templ`)

#### Scenario: The server, the view and the list say the same
- **WHEN** every template file of the examples, `internal/integration`, the fixtures and the generator's fixtures is generated
- **THEN** the keys its generated code marks with `RenderKey` are the keys `-explain` lists for the file, and the keys a page's view declares with `true` are the keys the server marks for the page, no key unreported and none reported that the page does not render again for (`cmd/templstack` `TestRenderKeysAsListed`)

### Requirement: A navigation that changes a render key shows the page
A link, a GET form, `ui.Go`, `ui.Replace`, back or forward to an address of
the page on screen that changes a render key, alone or with other URL state,
SHALL be an ordinary navigation in place to the same page, as between two
addresses of one page with other path parameters: the page SHALL be fetched
from the server, or rendered by its view, for the new address, with its reads
and its head (the title too), under the pending mark and after the leave
guard's question, scrolled to the top unless the link says
`data-templstack-noscroll`, and `templstack:navigate` SHALL fire with the
swap and the renderer it had. A page whose every changed key is followed SHALL
stay a change of URL state alone. A change of the signal of a render key by
`Set`, from a handler or a bound field, SHALL add no history entry and show the
page again in place for the address with the new value, by the rules of a write
(requirement "A write of a render key renders the page again"). The address so written SHALL be
the page on screen's, under both drivers: back to that entry from another
page SHALL show its page in place, not load a document, and a change of URL
state alone after the write SHALL end a navigation under way. Both drivers
SHALL behave alike. The page so shown SHALL be what a fresh load of the
address shows in its region text, title, current-link marks and field values,
but for the page's own `State`, which is kept by the rules of requirement "The page's `State` is kept across a navigation that changes a render key" (each `State`
that requirement keeps shows its value, every other starts again from its seed
as on a fresh load; the refs, the effects, `on.Mount`, a half-typed field that
is not bound and the `State` of the shards inside the page start again), and
what shows it, whether the server renders the navigation (the default) or the page's view
does (`ui.ServerNavigation(false)`), also after back and forward, the
default-value link of a key read only in statements included (requirement
"Which links are current" in capability `client-navigation`). A write of the
address that the browser refuses (`replaceState` throws) SHALL leave the page
on screen as it was, under both drivers: the address, the page the runtime
takes to be on screen and so the entries that are its own do not change.

#### Scenario: A link
- **WHEN** a visitor on `/a`, whose `page` is a render key, follows a link to `/a?page=2`, under the History driver and under the Navigation API driver
- **THEN** the address is `/a?page=2`, one request was made for `/a?page=2`, a second history entry exists, the body and the title are those answered for it, and `templstack:navigate` fired once with `swap` `body` and `render` `server` (`browser/test/navigate.renderKeys.test.mjs`: `history: a link that changes a render key shows the page again with its title, and announces it`, and `api: ...`)

#### Scenario: A render key and a followed key at once
- **WHEN** the visitor follows a link to `/a?page=2&add=`, where `add` is a followed flag
- **THEN** the page is fetched for `/a?page=2&add=` and shown (`browser/test/navigate.renderKeys.test.mjs`: `history: a link that changes a render key and a followed key at once shows the page again`, and `api: ...`)

#### Scenario: A GET form
- **WHEN** a GET form to `/a` submits the field `page` with `4`
- **THEN** the default is prevented, the page is fetched for `/a?page=4` and shown (`browser/test/navigate.renderKeys.test.mjs`: `history: a GET form that changes a render key shows the page again`, and `api: ...`)

#### Scenario: A view renders the page again
- **WHEN** a page rendered by its view in the browser has `page` as a render key and `sort` as a followed key, and navigations go to `/a?page=3`, then `/a?page=3&sort=new`
- **THEN** the first is one request to `/a?page=3` whose reads get the query `page=3` and the page shows `3`; the second makes no request, shows `new` for `sort` and announces `swap` `none` (`browser/test/blockIsland.renderKey.test.mjs`: `a view's render key: a navigation that changes it renders the page again for the new address; a followed key changes alone`)

#### Scenario: A fresh load of each step
- **WHEN** a visitor arrives by clicks at `/list` (`page` and `q` read in a statement), adds to the page's counter, types a note, opens a panel and expands a row, follows the pager to 2 and to 3, goes back and forward, searches with a GET form, follows the pager of the search and goes back, loads `/list?page=1` as a document, follows the pager to 2 and writes the order select (a `Query` key read in markup) to `za`; at `/wizard` (`step` read in a statement) follows steps 2, 3, goes back, forward and follows step 1; and at `/mixed` (`v` read in a text and in a statement) follows `b`, `c`, goes back, forward and follows `a`, in both navigation modes
- **THEN** after each step the region text, the title, the current-link marks and the field values, but for the elements marked `data-local`, which show the page's kept `State`, equal those of a fresh load of the address, in a tab of its own browser context (`browser/e2e/freshload` `TestFreshLoad`: `server` and `views`, pages `list`, `wizard` and `mixed`, steps `arrive again`, `more`, `type a list note`, `open the panel`, `expand row 2`, `pager 2`, `pager 3`, `back`, `forward`, `search e`, the GET form, `pager 2 of the search`, `back to the search`, `load page 1`, `pager 2 after the load`, `order Z to A`, `step 2`, `step 3`, `step 1`, `b`, `c`, `a`: every step compared, none skipped)

#### Scenario: A write the browser refuses
- **WHEN** a page declares `page` (followed) and `sort` (a render key), a visitor follows a link to `/a?page=2`, `replaceState` then throws a `SecurityError`, `sort` is set and its write falls due, `replaceState` works again, and the visitor goes back
- **THEN** the address stayed `/a?page=2` after the refused write, and back shows `/a` without a request: a change of URL state alone, as if no write had been tried, under both drivers (`browser/test/navigate.writerFails.test.mjs`: `history: a write of a render key that the browser refused leaves the page on screen the same: back over URL state fetches nothing`, and `api: ...`)

#### Scenario: Set of a render key
- **WHEN** the signal of the render key `page` is set to 3 on `/a`
- **THEN** the page is requested once for `/a?page=3`, shows that answer's body at that address, history holds no new entry and no document was loaded, under both drivers (`browser/test/navigate.renderKeys.test.mjs`: `history: a change of a render key's signal shows the page again at its address`, and `api: ...`)

#### Scenario: Back to an entry a field wrote
- **WHEN** a field wrote `page=3`, a render key, to the address of `/a`, the visitor followed a link to `/b` and went back
- **THEN** the address is `/a?page=3`, the page is shown in place with no document load, and the body is the one of `/a?page=3` (`browser/test/navigate.renderKeys.test.mjs`: `history: back to an entry whose render key a field wrote shows its page in place`, and `api: ...`)

#### Scenario: A change of URL state after a field's write
- **WHEN** a field wrote `page=3` to the address, a link to `/b` is followed and its request is still open, and the visitor follows a link to `/a?page=3&add=` where `add` is a followed flag
- **THEN** the link to `/b` aborted the render the write asked for, the request for `/b` is aborted, the address is `/a?page=3&add=` and `add` is set (`browser/test/navigate.renderKeys.test.mjs`: `history: after a field wrote a render key, a change of URL state alone ends a navigation under way`, and `api: ...`)

### Requirement: A flash goes with the next navigation
A page whose render got a flash from `ui.Flashed`, in a layout or in the page
(capability `flash-messages`, requirement "A page that showed a flash is
marked"), shows what a fresh load of any address shows no more, since the
flash is read once. While such a page is on screen no history entry SHALL
count as its own and it SHALL have no URL-state keys for the runtime: every
navigation from it SHALL be fetched, or, where the page's view renders
navigations (`ui.ServerNavigation(false)`), SHALL ask the server, and SHALL
replace what showed the flash: a link, a GET form, `ui.Go`, `ui.Replace`, back
and forward, also one whose destination differs from the address on screen
only in URL state, and a back or forward to an entry of the same address (one
a redirect made, or the application's `pushState`) or of another fragment of
it, under both drivers and in both navigation modes. The answer's frame
differs from the one on screen where a layout showed the flash, so the body,
and with it the layouts, are replaced and the flash is gone; a flash the page
region alone read is replaced with the page region. The mark SHALL count only
on the framework's script element, so a `data-templstack-flashed` written in
the page's own markup is ignored. The runtime SHALL read the mark again from
each page it shows, a document loaded with a flash included, so from a page
whose render got no flash a change of URL state alone SHALL fetch nothing, as
before. Since every traversal from a flashed page is fetched, one can be
stopped (the visitor presses Stop, or a newer navigation aborts it) before its
page is shown, also one to another state entry of the same page, which the
flashed page's address (no URL state) does not name: under the Navigation API
driver, where the browser commits the traversal before the fetch, the address
then shows the entry reached while the screen shows the flashed page, so the
runtime SHALL load the entry reached as a document, which shows what its
address names (address and screen agree). Under the History driver the fetch
goes on and shows the entry, or fails and loads it. A write of a render key on a page that showed a flash is rendered as on any page, and the render SHALL replace what showed the flash (requirement "A write of a render
key renders the page again"). Two limits stand: a write of a key the browser
follows, by a field bound to a `Query` signal or by `Set`, leaves the flash on
screen, and so does a click on a link to a fragment of the page, which moves
within it.

#### Scenario: A link of URL state alone from a flashed page, History driver
- **WHEN** a visitor follows a link from `/a` to `/b`, whose layout shows the flash `Saved`, then a link to `/b?tab=z`, where `tab` is URL state the page follows, then a link to `/b`, under the History driver
- **THEN** after the first the flash shows; the second is fetched, swaps the body and the flash is gone; the third, from a page without a flash, is a change of URL state alone: nothing is fetched and the swap announced is `none` (`browser/test/navigate.flashed.test.mjs`: `history: the flash of the layout is gone after the next navigation, one of URL state alone`)

#### Scenario: A navigation of URL state alone from a flashed page, Navigation API driver
- **WHEN** the same steps run under the Navigation API driver
- **THEN** the same happens: the second is fetched and swaps the body, the flash is gone, and the third swaps nothing and fetches nothing (`browser/test/navigate.flashed.test.mjs`: `api: the flash of the layout is gone after the next navigation, one of URL state alone`)

#### Scenario: Navigations rendered by views
- **WHEN** the page `/b` showed a flash, its navigations are rendered by views, and the visitor follows a link to `/b?tab=z`
- **THEN** the server is asked for the page with the frame the page on screen carries, answers it as `server` with a body swap, and the flash is gone; the link back to `/b`, from the page without a flash, asks nothing and swaps nothing (`browser/test/navigate.flashed.test.mjs`: `views: the flash of the layout is gone after the next navigation, one of URL state alone: the server answers it, as the frames differ`)

#### Scenario: An entry of the same address
- **WHEN** a procedure's redirect to the address on screen shows a flash, and the visitor goes back; then the redirect shows a flash again, the application calls `history.pushState` to the same address, and the visitor goes back
- **THEN** each back fetches the address (`/b`) and shows it without the flash, under both drivers (`browser/test/navigate.flashed.test.mjs`: `history: from a flashed page every back and forward is fetched, to an entry of the same address too`, and `api: ...`)

#### Scenario: A back that changes the fragment alone
- **WHEN** a page `/b` is shown with a flash, the application pushes the entry `/b#x`, and the visitor goes back to `/b`
- **THEN** the page is fetched and shown without the flash, under both drivers (`browser/test/navigate.flashed.test.mjs`: `history: from a flashed page a back that changes the fragment alone is fetched too`, and `api: ...`)

#### Scenario: `ui.Go` and a GET form from a flashed page
- **WHEN** `/b` is on screen with the flash `Saved` and `ui.Go("/b?tab=y")` runs, then, after another flash, a GET form to `/b` submits `tab=w`
- **THEN** each is fetched, shown without the flash, and the address is `/b?tab=y` and `/b?tab=w`; the form's default is prevented, under both drivers (`browser/test/navigate.flashed.test.mjs`: `history: from a flashed page ui.Go and a GET form that change URL state alone are fetched`, and `api: ...`)

#### Scenario: A stopped traversal from a flashed page
- **WHEN** a visitor followed a link to `/a?q=an&page=2`, a redirect to `/a` showed a flash, a back to the `/a?q=an&page=2` entry is committed under the Navigation API driver and stopped before its page is shown
- **THEN** the address is `/a?q=an&page=2` while the flash still shows, and the entry reached is loaded as a document (`reload` of `https://site.test/a?q=an&page=2`) (`browser/test/navigate.flashedStop.test.mjs`: `api: back from a flashed page to another state entry of its page, stopped before it is shown, loads that entry`)

#### Scenario: A flash the page region read
- **WHEN** the flash is read in the page region alone and the visitor follows a link of URL state alone to `/b?tab=z`
- **THEN** the page region is replaced (`swap` `page`) and the flash is gone, under both drivers (`browser/test/navigate.flashed.test.mjs`: `history: a flash read in the page region alone is gone after the next navigation, one of URL state alone`, and `api: ...`)

#### Scenario: A document loaded with a flash
- **WHEN** the first document carries the mark and shows the flash, and `ui.Go("/a?tab=z")` runs
- **THEN** the destination is fetched and no flash shows, under both drivers (`browser/test/navigate.flashed.test.mjs`: `history: a document loaded with a flash fetches the first navigation from it, one of URL state alone`, and `api: ...`)

#### Scenario: A mark in the page's markup
- **WHEN** the layout holds a `data-templstack-flashed` on a `p` and on a script element that is not the framework's, and `ui.Go("/a?tab=z")` runs
- **THEN** it is a change of URL state alone: nothing is fetched and the swap is `none`, under both drivers (`browser/test/navigate.flashed.test.mjs`: `history: the mark in the page's own markup, not on the framework's script element, counts for nothing`, and `api: ...`)

#### Scenario: The flash of a mutation's redirect against a fresh load
- **WHEN** a visitor on `/edit` submits the form `save`, which sets the flash `Saved version 2` and redirects to `/edit?saved=1` (`saved` is a presence flag read in a block), then submits `touch` on that address, which redirects to the same address with the flash `Touched version 3`, and follows the link to `/edit`, in both navigation modes
- **THEN** after `save` and after `touch` one flash shows, the one set, and after the link, which differs from the address on screen in URL state alone, no flash shows and the region text, title, marks and field values equal those of a fresh load of `/edit` (`browser/e2e/freshload` `TestFreshLoad`: `server/edit` and `views/edit`, steps `save`, `touch, redirected to the same address`, `edit again`, and the page's `check`)

#### Scenario: Back to a flashed entry and over a flash
- **WHEN** after `edit again` the visitor on `/edit` goes back to the touched entry, follows the link to `/edit` again (URL state alone), submits `touch` once more, and goes back over that flash, in both navigation modes
- **THEN** the third `touch` shows one flash, `Touched version 4`; after going back, after the link and after the second back no flash shows, and each step equals a fresh load of its address (`browser/e2e/freshload` `TestFreshLoad`: `server/edit` and `views/edit`, steps `back to the touched entry`, `edit again, URL state alone`, `touch after the state entry`, `back over the flash`, and the page's `check`)

#### Scenario: A write of a render key on a flashed page
- **WHEN** `/a` was loaded with a flash and its render key `q` is set
- **THEN** the page is requested for `/a?q=a` and shown without the flash, under both drivers (`browser/test/urlState.renderWrite.test.mjs`: `history: a write on a page that shows a flash renders it, without the flash`, and `api: ...`)

### Requirement: Peek reads a value without following it
`Peek()` on a `Signal` and on a `Computed` SHALL read the value `Get()` reads
and say that the read is not to be followed (capability `reactive-expressions`,
requirement "Signals"). The generator SHALL count a `Peek` as no use of the
signal it is called on: of a key of URL state, it is no use that makes a render
key; of state, no read that a declaration from state or a `Derived` follows.
What the `Peek`'s receiver reads on the way is an ordinary read
(`rows[p.Get()].Peek()` reads `p`, `pick(rows, q.Peek()).Peek()` follows
nothing of `q`). `Peek` SHALL stand in a `{{ }}` statement outside every block
(a `State`'s seed, a helper's argument, the expression of a `Derived`), in a
function literal the template keeps for later (a handler, an `Effect`'s
function, a component's argument). The generator SHALL refuse it, as an error at the call, in
markup (a text, an attribute, a condition, a component's argument, an
`Effect`'s watched value), anywhere inside a block, and in a function literal
that markup or a block RUNS (one called in place, given to a helper, or a local
literal named there), with `CALL reads the value without following it, which a
{{ }} statement outside every block (a State's seed, a value computed once) and
a function literal (a handler, an Effect's function) are for; in markup and
inside a block, which the browser renders again from what they read, read it
with Get`, CALL being the call as written (`n.Peek()`); the error for a call in
a literal that markup or a block runs SHALL end with ` (it runs from USE at
FILE:LINE:COL)`, USE being the call or the name that runs it as written
(`f()`) and the place its own. A key that a page only peeks, in a `State`'s seed that an `Effect` over the key keeps
current, SHALL be no render key: a link, a back or a forward to another address
sets it without rendering the page again, and nothing shows a later change of a peeked value
unless an `Effect` or a handler writes it.

#### Scenario: Where a Peek is refused
- **WHEN** a template writes `n.Peek()` in a text, in an attribute, in the condition of an `if`, inside an `if` block in a statement, in a function literal called in place in a block's markup, in a local literal `f` that markup calls, in a component's argument and in an `Effect`'s watched value, and also in a `State`'s seed, in a handler's literal inside a block, in an `Effect`'s function and in a handler
- **THEN** generation fails with the message above at each of the first eight, the literal called in place with `(it runs from (func() int literal)() at peek.templ:25:21)` and the local literal `f` with `(it runs from f() at peek.templ:30:40)` at its own body, and the others are not reported (`internal/templgen` `TestErrors` case `peek`, `testdata/errors/peek/errors`)

### Requirement: The generator notes the render keys of a package
After each package it generated that has render keys, `templstack generate`
SHALL print one note line on standard error, after the package's warnings:
`DIR: note: N keys of URL state in M templates are render keys: a link, a GET form, a history move or a write that changes one renders the whole page again;
templstack generate -explain lists each with the use that makes it one`, DIR
being the package's directory from the working directory, N the number of its
render keys and M the number of templates that declare them (`1 key` and `is a
render key` for one, `1 template` for one). The note SHALL change neither the
exit status nor the number of warnings, and a package without a render key SHALL
get none. It SHALL be printed in the write phase, for a package the run wrote
only, so that a package a failed tree leaves unwritten gets none; `templstack
generate -mark` SHALL print it once, from the generation that follows its
marks. `templstack dev` SHALL print a package's note on the first generation of
the run and afterwards only when the package's set of render keys (its sorted
page and key pairs) changed, with the counts as they are then.

`templstack generate -explain` SHALL name each write of a render key under the
line of the key (capability `page-views`, requirement "Explain lists the render
keys"). A write is a `Set` or `SetOptimistic` of its signal, or a field bound to
it (`Bind` and the other binds): in the template that declares the key, in a
component of the package the key is given to, also through a chain of
components, and in a layout or a template of the chain that shares it through a
handle, so that a page's write of a key only its layout reads where the browser
does not follow it is listed under the layout's key. The writes of one key SHALL
be listed once each, in the order of their places. Each SHALL print `  note:
WRITE (at FILE:L:C) writes the render key "KEY": the page is rendered again,
COST, at most one a second`, WRITE as written (`q.Set`, `Bind(q)`). COST SHALL
be `one request per change: for the page, or, under ui.ServerNavigation(false),
for its data, which its view renders` for an `SSR+CSR` page, `by its view: one
data request per change` for an `ssr=false` page, `by the server: one page
request per change` for any other, and `one request per change (where its page
is shown in place, in a route tree or listed with ui.RegisterPages; elsewhere
the address alone changes)` for a component (for a key a layout reads where its frame counts it, `inLayout`, each write's COST SHALL be followed by `; with its layouts, by the server, every State starting again, when the change alters what a layout renders from the key other than through a text, an attribute or an input that follows it`). A field
bound with `Bind` to a text or a number without `Lazy` or `Debounce`, which
writes as the visitor types, SHALL add `; Bind(q, Lazy) renders on Enter or
blur`; a select, a checkbox, a radio button or a `BindGroup`, `; it renders on
change`. Before the writes, a key whose use has a way out SHALL print it as a
`note:`: for a read in the seed of a `State`, `when an Effect keeps that State
current, seed it with v.Peek(), which the browser does not follow, and a change
of the key renders nothing; or seed it with a constant and show a Derived that
chooses between the kept value and the live one`, and for a component the
generator does not read, that a component of this package that reads it in
markup is followed. A `csr=false` page, where nothing writes, SHALL get no
note.

#### Scenario: A note for a package with render keys
- **WHEN** `templstack generate a b` runs over a package `a` with a key read in a statement and a key that seeds a `State` with `Get`, in one template, and a package `b` whose key seeds a `State` with `Peek` and is followed by an `Effect`
- **THEN** the exit status is 0 and standard error holds the one line `a: note: 2 keys of URL state in 1 template are render keys: a link, a GET form, a history move or a write that changes one renders the whole page again; templstack generate -explain lists each with the use that makes it one` (`cmd/templstack` `TestRenderKeysNote`)

#### Scenario: The note in development
- **WHEN** `templstack dev` generates a package with one render key twice with no change, and then again after a second key became a render key
- **THEN** standard error holds the note for `1 key` once, and after the third generation the note for `2 keys` (`cmd/templstack` `TestDevRenderKeysNoteOnChange`)

#### Scenario: A tree left unwritten
- **WHEN** `templstack generate` runs over a route tree in which one package has a render key and another fails with `undefined: missing`
- **THEN** the exit status is 1, standard error holds the error and no note (`cmd/templstack` `TestRenderKeysNoteOnlyWritten`)

#### Scenario: Marking
- **WHEN** `templstack generate -mark` runs over a module with a page that has a render key
- **THEN** the exit status is 0 and the note is printed once, after `generating again` (`cmd/templstack` `TestMarkRenderKeysNoteOnce`)

#### Scenario: The writes through a component's parameter
- **WHEN** pages give a key to a component that reads it in a statement and writes it, by `Bind`, `BindGroup` or `Set`, also through a chain of three components, two keys to one parameter, and a component is given only `State`s
- **THEN** each write is listed under each key given to the parameter, no key is listed for the `State`s, and nothing warns (`internal/templgen` `TestRenderKeyParamWrites`, `testdata/renderkeyshapes/warns.templ`)

#### Scenario: How a field writes
- **WHEN** a page binds its keys to a select, a radio button, a checkbox, a search box, a textarea and a text field with `Lazy`
- **THEN** the select, the radio button and the checkbox are writes made once per choice, the search box and the textarea writes made as the visitor types, and the `Lazy` field neither (`internal/templgen` `TestRenderKeyFieldWrites`)

#### Scenario: A page writes a key its layout reads
- **WHEN** a layout reads a handle's key in a statement and the page under it only binds it to a field and sets it
- **THEN** the only render key is the layout's and it lists the page's `Bind(q)` and `q.Set` (`internal/templgen` `TestPageWritesLayoutKey`, `testdata/layoutread`)

#### Scenario: What a write costs
- **WHEN** the note of a write is printed for an `SSR+CSR` page, an `ssr=false` page, another page, a component and a `csr=false` page, for a `Set`, a field that writes as the visitor types and one that writes per choice
- **THEN** each says the cost above, the typed field adds `Bind(q, Lazy) renders on Enter or blur`, the chosen one `it renders on change`, the advice comes first, and the `csr=false` page gets no note (`cmd/templstack` `TestRenderKeyWriteNotes`)

#### Scenario: A key a layout's frame counts
- **WHEN** a write of a key with `inLayout` is printed for an `SSR+CSR` page
- **THEN** the cost is followed by `; with its layouts, by the server, every State starting again, when the change alters what a layout renders from the key other than through a text, an attribute or an input that follows it` (`cmd/templstack` `TestRenderKeyWriteNotes`; `TestExamplesExplainAll` pins the examples' notes)

#### Scenario: A layout's writes under its pages' keys
- **WHEN** a layout binds a handle's key to a field and an inner layout sets it, and pages under them read it where the browser does not follow it
- **THEN** each such page's key lists those writes, in one order, no layout's frame counts it and nothing warns (`internal/templgen` `TestSharedKeyLayoutWrites`, `testdata/sharedwarn`)

#### Scenario: Advice
- **WHEN** keys are read in the seed of a `State`, given to a component of another package or to a method template, and read in a plain statement
- **THEN** the first has the advice `seed it with q.Peek()`, the next two say the generator does not read that component, and the last has none (`internal/templgen` `TestRenderKeyAdvice`)

#### Scenario: No warning for a write
- **WHEN** the route tree of `testdata/renderkeys`, whose pages set render keys and bind fields to them, is generated
- **THEN** no warning names a `Set` or a `Bind` of a render key (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`)

### Requirement: The page's State is kept across a navigation that changes a render key
A navigation that changes a render key and stays on the same page, and the render after a write of a render key (requirement "A write of a render key renders the page again"), SHALL keep the value of each `State` and `LiveState` of the page
region that moves only from that `State` to ITSELF in the render it shows: a
region swap that is not a refresh (`ui.RefreshPage` SHALL be as it was) between
two addresses that are equal once every `Query` key the page binds is left out
and in which the value of some such key differs, under both drivers, rendered
by the server or by the page's view. THE INVARIANT: a value moves only from a
`State` to itself. THE PREFIX RULE: the region's list of `State` calls (member
`k` of the server's table, `$.seed` in a view) SHALL be walked from its first
position together with the list of the last render, and keeping SHALL stop at
the first position where the old and the new entry differ in identity, site,
type or keepable-ness (their keys a list or `null`), or where the old list ends:
nothing at or after that position SHALL be kept, so that two instances of one
component after a condition, which shift together, never give the first's value
to the second. Before that position the value SHALL be kept only when the entry
is keepable (its keys a list, not `null`), none of the new entry's keys changed
in the navigation, and the type is one the wire carries (not `"?"`); an unknown
entry, which agrees on both sides, starts again from its seed and the walk goes
on, and it neither gives its value to another `State` nor takes one. Whatever is
not kept SHALL start again from its seed, as a fresh load shows it. A site SHALL name the place of the call in the program, written `HASH:N`: eight
hexadecimal digits of the FNV-1a hash of the package's import path and the name
of the template the call stands in, and the order N of the call among that
template's `State` calls, the same on the server and in the view; two packages
of the same name SHALL have different sites, and no two `State` of a package
SHALL share one.

A `State` or `LiveState` call SHALL be keepable only when the generator judges
ALL of these, and unknown otherwise (the server then leaves the call as it is,
member `k` lists it with `null` keys, and a view declares it `$.seed(..., null)`):

- its call stands directly in a template's body, with the template's own `ctx`: a `State` made by a Go function, of a `.templ` or a `.go` file (one call for every caller, at any place and in any loop), and one made in a function literal, SHALL never be kept;
- it is not under an `if`, `else`, `for`, `switch` or type switch of a template, with a header or without (a tagless `switch` in any order of its clauses, a `for` without a condition, a `for` of nothing at all), nor under Go control flow of a `{{ }}` statement (an `if`, `for`, `switch`, `select` or function literal), at any depth of components, children or component values: the generated code of the server and of the view SHALL say so to the render around each such template structure that holds a `State`, a component call, the children or a component value, or whose header renders a component or gives `ctx` or a component to a Go function (`templstackref.VaryIn` and `VaryOut` on the server, `b.vary(1)` and `b.vary(-1)` in a view), and a `State` made while that runs SHALL be unknown, whatever its seed; the generator SHALL tell a structure of a template from Go written in a `{{ }}` statement by templ's source map, the brace of its body following template text on its line, so a structure is told whether its header is written in the template or not;
- what a component VALUE renders (`@c`, `c` being a value of code) is unknown, since it is not known where it is rendered which component it is: the render is told so around it, wherever the value was made, also a component value held by a package-level variable (`@plainBox`); and a component CALL is unknown territory, with the `State` it declares at any depth, whenever what it renders, or how often, is not known where it is called: a call whose callee is not a template the generator writes (a Go function that returns a component, with or without arguments, a method of any value, a function value, a component of another module, a function of the template's file) SHALL be wrapped whatever its arguments, and its children SHALL NOT take the wrapping back, since such a component may render them any number of times; a template of the package, or of another package of the module whose generated form the generator kept, SHALL be wrapped unless every argument is render-invariant or given whole. Render-invariant are only a literal, a constant, `nil`, a composite literal (of a pointer too), a conversion of such values, `templ.NopComponent` and a call of a component that does not vary: a variable (a package-level one too, which a handler may change), a parameter, a local and what a function returns (a package-level function's too) are data, and so is a `Derived` or `Computed` value, which is computed from data. Given whole, so not data, are only a writable signal declared by a call of package `rx` (`State`, `Query`, `LocalStorage` and the like), a package-level handle (a procedure, a stream, a resource, a form, a shard) and a template's parameter of either kind. A function of `ui` or of `rx/ref` that takes components (`Document`, `PageRegion`, `NotFound`, `Wrap`, `PlainChildren`), a shard's placement (`Defer`, `Lazy`) and a form's method render each component they are given once: they SHALL be wrapped only when a component they are given varies (`ui.Wrap(outer, Editor(doc))`), or an argument of theirs may render one; a call given data SHALL be wrapped as a structure is, while the children of a call of a template SHALL be judged where they are written, the render taking back, while they render, what it said around the call (`VaryOut`, then a deferred `VaryIn`);
- a `{{ }}` statement, a text, an attribute or the argument of `templ.Raw` of the template that renders a component (it calls the `Render` of a component, or gives a component, or the template's `ctx`, to a Go function that is no template and is not of package `rx`, `ui` or `rx/ref`, which may render one with it) SHALL be wrapped as a component call is, and so SHALL a structure whose header does; a statement that only makes a component, declares a `State` or calls functions of `rx` SHALL NOT be;
- WHAT HOLDS `ctx` RENDERS: in a `{{ }}` statement, a text, an attribute or a `templ.Raw` argument, a call of a function value (a local, a field, a map element, a method value, a function-typed parameter), a call of a method of a variable that may hold `ctx`, and a call given a component or such a variable, SHALL count as a render and be wrapped as a component call is (what it renders starts again), though it is given no `ctx`; and so SHALL a template given whole a signal seeded with such a value (`@Holding(sealed)`, `sealed` a `State` of a value built with `ctx`). A variable MAY hold `ctx` when its type can hold a context and it was declared, assigned, ranged over, sent on a channel or handed to a call beside `ctx` or another such variable; a method of a value whose type cannot hold a context, a call given a function that holds no `ctx`, a function literal called where it is written and a call of package `rx`, `ui` or `rx/ref` or of a template SHALL NOT count, nor SHALL the function-literal arguments of `on` calls (a handler runs on an event, not in the render);
- A STALE PACKAGE IS NO TEMPLATE: a call of a template of a package whose generated code on disk is not what this generator writes now SHALL be judged as one written in Go: wrapped whatever it is given, its children not taking the wrapping back; a package whose files are current, or that the same run writes, SHALL be judged as a template is;
- EXITS WRAP RENDERS: an `@` render written after a `return` of a `{{ }}` statement of its function SHALL be wrapped, and its children SHALL NOT take the wrapping back; the same holds in a function that holds a `goto` or a label, whose every render is conditional, a `{ children... }` render included (`TestStateAfterReturn`: `Repeated`); from a written `defer` or `go` statement of a function on, the render SHALL say so until the function returns (`VaryIn`, then a deferred `VaryOut`, before the statement itself, wrapped), so that the renders a `defer` runs when the function returns run inside it; a goroutine started by `go` is covered only while its function runs, and one that renders later is outside every rule (and a data race on the render); a `return` in a component's children SHALL end the wrapping of the children alone, not of the caller's renders after the call.
- no exit of its function stands before its call; exits are judged per function: the template's own, or the children of a component call, whose `return` ends the children alone (a `return` of a Go function's or of a function literal's own does not count): a `return` written in a `{{ }}` statement before its call, a `State` after which exists on one render and not on another, SHALL make it unknown, and so SHALL a `goto` or a label, or a written `defer` or `go`, anywhere in its function's statements, which makes the function conditional as a whole;
- every use of its variable is one the browser follows, as the generator judges the uses of a render key (requirement "Render keys"): a `State` read in a `{{ }}` statement, directly or through a `Derived` read so, a statement-level resource read or a helper's argument, a block that stops, or given to a component that reads it so or one the generator does not follow, SHALL be unknown, as the server's render read it from the seed, which would show beside the kept value;
- its seed is CONSTANT (literals, constants, package-level variables and calls of package-level functions on such values, reading no state, parameter or local), which SHALL be kept, or KEYED (it reads declared `Query` or `QueryFlag` keys with a constant key, with `Get` or `Peek`, directly or through a `Derived`, and otherwise only what a constant seed reads), which SHALL be kept unless one of its keys changed in the navigation, and then start again from the new seed; a `Peek` of a key SHALL count as a read of it here. Any other seed (a component's parameter, a local, a resource's value, a helper given `ctx`, a `State`'s `Peek`) SHALL be unknown.

The generator SHALL write a keepable call as `templstackref.SeedKeys(call, SITE,
KEYS...)` on the server and `$.seed(b.state(...), [KEYS...], SITE)` in a view,
and an unknown one as it is on the server and `$.seed(b.state(...), null)` in a
view. A render with a render key SHALL list every `State` of the page region
once in member `k` of its signal table, in render order, as `[ID, TYPE, SITE,
KEYS]`: its identity, its type, its site (`""` when the generator did not
classify it), and the keys its seed reads (`[]` for a constant seed, `null` for
an unknown one); URL state, which takes an identity too, and the `State` of the
layouts and of the shards SHALL NOT be listed, a `State` of no wire type SHALL
be listed with the type `"?"`; a render without a render key SHALL write no
member `k`. The browser SHALL read member `k` whole, and refuse the table (a
console error) for an identity twice, one not of the page region, an empty type,
a site or a key that is not a string, an entry of another length, and a member
that is not a list. A view SHALL list the same `State` in the same order with
the same types, sites and keys as the server does. In development the console
SHALL say once per page, for the first `State` that differs from the one at its
position in the last render, `templstack: the State ID of the page PATH is the
first that differs from the State at its place in the last render (a State
declared under a condition before it came or went, or another component there):
it and every State after it start again from their seeds across a navigation
that changes a render key; declare the States under a condition after the
others`, ID being the identity of that `State`.

The kept values SHALL be in place before the new region binds: a value equal to
the seed the new render wrote SHALL be left as it is, so that no effect runs
for a kept or a restarted value, and an effect, a reference and `on.Mount` SHALL
be made anew; the text of a field that is not bound and the `State` of the
shards inside the page SHALL start again. A shard placed in the new page region
SHALL ask the server once for its content only when the value of one of its
arguments, a kept `State`, DIFFERS from the one the region rendered it with; a
shard whose argument was kept at the seed's value, started again or was not
kept SHALL ask nothing, a deferred or lazy instance SHALL ask nothing on its
first run (its own load carries the values it has), and a shard rendered again
SHALL ask by its own follow-up. On a page its view rendered, an island that is
given a `State` SHALL load once, with the values it shows, kept or not. Besides
the `State`, the open dialogs and popovers, by `id`, and the focus and its
selection, by `id`, SHALL stay as they are on a refresh; on a navigation the scroll SHALL go to the top unless the link says `data-templstack-noscroll` (the render after a write keeps it). A navigation to another
page SHALL keep none of it. What changed of a render key SHALL be told from the address the
render on screen was made for, which a write that rendered nothing leaves
behind, and what changed of another key from the address the page was last
shown at or a write last wrote, which a change of URL state alone by a link or a
history move does not move.

THERE IS NO SETTING: keeping is the behaviour of every application, with no
setting, and EVERYTHING THE RULES ALLOW SHALL BE KEPT. THE RULES, as the
documentation promises them (`docs/urlstate.md`, "The page's State across a
render key"; `docs/reactivity.md` refers to it), SHALL be these twelve: (1) a
page-level `State` of a constant seed is kept; (2) a page-level `State` seeded
from a key is started again when that key changed and kept when another did;
(3) a page-level `State` of another seed (a parameter, a resource's value, a
local copy of a key) starts again; (4) the `State` of a component called with
constants or a signal given whole (`@Editor(id)`, `@Toggle(open)`) is kept; (5)
that of a component given data (`@Card(post)`, `@Row(items[i])`), or a signal
seeded by a function of `ctx` (`@Profile(me)`), starts again; (6) the
children of a call of a template are judged where they are written; (7) a
component written in Go with its children, a component value `@c` and a call
of a closure that holds `ctx` start again; (8) a `State` under an `if`, `else`,
`for`, `switch` or Go control flow of a `{{ }}` statement starts again; (9) one
after a `return` of its own function written in a `{{ }}` statement (a
`return` in a component's children ends the children alone, so what follows the
component in the caller is kept; one in the same `{{ }}` block after a one-line
`if … { return nil }` starts again), or in a template or a children block whose
statements hold a `goto`, a label, a `defer` or a `go` (conditional as a whole),
starts again; (10) one made by a Go function
or in a function literal starts again; (11) one read in a `{{ }}` statement
(`{{ n := count.Get() }}`), as a resource's argument or by a component that
reads it so starts again; (12) every one after the first place where the list
of `State` differs starts again. A navigation to another page SHALL keep
nothing, and so SHALL another address of the same route that differs in its
path.

Besides the `State` the open dialogs and popovers and the focus with its
selection SHALL be put back by an `id` that no other element of the page has
(on a navigation the scroll, the refs and the text of a field that is not bound SHALL NOT, and
no `Effect` SHALL run for a kept or a restarted value, only for the next
change).

THE DEFAULT AND ITS WARNING: any `State` seeded with a constant, on the page or
in a component given no data, keeps what was typed for record 1 under record 2
when a link changes only `?id=`, `id` being a render key: it is what the rules
say, and the documentation SHALL warn of it. THE WAYS OUT: a seed that reads
the key with `Get` or `Peek` where the key is declared, also as the argument of
a package-level function whose other arguments are constants, starts again
when that key changed and is kept when another did; giving the component its
data starts it again on every such navigation; the id in the path keeps
nothing. What does not count as reading the key, and so restarts on every such
navigation: a local copy (`{{ v := id.Get() }}` then `State(ctx,
draftFor(v))`), a key given as a parameter, a
helper given `ctx`, and a `State` that another `State`'s seed reads (`base` in
`State(ctx, base.Peek())`: a read the browser does not follow, so `base` starts
again too). A `Query` whose key is not a constant of type string is no seed: the
generator refuses it. A `State` read in a `{{ }}` statement starts again, as the
server's render read its seed there: it SHALL be read in markup, a block or a
`Derived` to be kept.

#### Scenario: The State is kept, and started again from a key that changed
- **WHEN** a page region holds a counter and an open flag of constant seeds and a draft seeded from `q`, a visitor increments the counter and opens the flag, follows a link to `?page=2` and `?page=3`, then one to `?q=e`, goes back and forward, increments again, follows a link to another page and goes back, under both drivers
- **THEN** the counter and the flag keep their values over the pager links, the draft shows `e` after `q` changed and `""` after back, as a fresh load shows, no effect runs for a kept or a restarted value and one runs for the next change, another page shows the seeds, and no console error is made (`browser/test/navigate.keepState.test.mjs`: `History: a render-key navigation keeps the region's State, and starts again a State seeded from a key it changed`, and `Navigation API: ...`)

#### Scenario: A view renders the navigation
- **WHEN** the same page is rendered by its view in the browser and the same steps are followed
- **THEN** the shown values are the same, every render is the browser's and no console error is made (`browser/test/navigate.keepState.view.test.mjs`: `a view's render-key navigation keeps the region's State, and starts again a State seeded from a key it changed`)

#### Scenario: A peeked key
- **WHEN** a `State` is seeded from `page.Peek()` through a helper, `page` being a render key, it is bumped, and a link changes `page`, then another changes only `q`
- **THEN** it starts again after the first link and keeps its value after the second, as a `State` seeded with `Get` does, on a page the server rendered and on one its view rendered (`browser/test/navigate.keepState.test.mjs`: `History: a State seeded from a peeked render key starts again when that key changes, and is kept when another does`, and `Navigation API: ...`; `browser/test/navigate.keepState.view.test.mjs`: `a view's State seeded from a peeked render key starts again when that key changes, and is kept when another does`)

#### Scenario: Nothing lands on another State
- **WHEN** a note is typed in a component under `if mode == "notes"` whose `else` declares a search `State` at the same position, a row's open `State` in a loop through a component is set, and the counter at the top level is incremented, and the visitor follows the tab link and a link to another page of rows, on a page the server rendered and one its view rendered
- **THEN** the search field shows nothing typed in the note, no row is open on the other page of rows and the counter is kept (`browser/test/navigate.keepState.places.test.mjs`: `History: nothing lands on another State: a branch's or a row's starts again, the top level's is kept`, `Navigation API: ...`, `a view: ...`)

#### Scenario: A component value that declares another State
- **WHEN** code chooses between two component values that each declare a `State`, and a navigation changes the choice
- **THEN** the `State` of the other component starts again, not the text in it, and the counter at the top level, before it, is kept; the render says that what a value renders is unknown (`VaryIn` and `VaryOut` around `@c`, `b.vary` in a view) and the console says it once in development, naming that `State` (`the State 0:3 of the page /a is the first that differs`) (`browser/test/navigate.keepState.places.test.mjs`: `History: a component value chosen by code declares its State at another site: that State starts again, the counter is kept, said once in development`, `Navigation API: ...`, `a view: ...`)

#### Scenario: States that moved
- **WHEN** a link brings a `State` under a condition that comes before the others, and a later link takes it away, then a link goes to an address with the same `State` as at first
- **THEN** after each of the first two navigations the counter, whose position held another `State`, starts again (`0`) with every `State` from the first that differs, the console says it once for both (`the State 0:N of the page /a is the first that differs`, with `a State declared under a condition`), and after the third the values are kept again (`browser/test/navigate.keepState.test.mjs`: `History: when the region's States moved every State from the first that differs starts again, said once in development`, `Navigation API: ...`; `browser/test/navigate.keepState.view.test.mjs`: `a view's region whose States moved starts every State from the first that differs again, said once in development`)

#### Scenario: A note under a condition never gives its text to a search
- **WHEN** the old list of a region's `State` is a note's (a note `State` under a condition, then a search at the top level) and the new one a list's (the search, then a `State` under a condition), and then the reverse
- **THEN** nothing is kept either way: the first position differs, the search starts again and the note's text lands nowhere (`browser/test/navigate.keepState.entries.test.mjs`: `a note under a condition before a search does not give its value to the search after a render key's change`)

#### Scenario: Each position is judged alone
- **WHEN** the old list holds, in order, a keepable `State`, an unknown one, a keepable one seeded from `q`, a keepable one and a last keepable one, and the new list is the same but for the site of the fourth (another `State` there); then the same with the `q` `State`'s key changed by the navigation; then with the first `State`'s type changed
- **THEN** each position before the first that differs is judged alone, by its keys: the first list keeps the first and the `q` `State` (the unknown one, the same on both sides, starts again and the walk goes on; the fourth, where the lists differ, and the fifth, after it, start again); the second keeps only the first (a seed that reads a changed key starts again); the third keeps nothing (the first position differs) (`browser/test/navigate.keepState.entries.test.mjs`: `before the first difference each keepable State is judged by its keys; at and after it nothing is kept`)

#### Scenario: A list of another length
- **WHEN** the old list holds a keepable `State`, an unknown one, a keepable one seeded from `q`, and two more, and the new list is the first three, then the old list is the first three and the new one all five
- **THEN** the shorter new list keeps the first and the `q` `State`; with the longer one the positions after the old list's end start again and the first and the `q` `State` are kept (same test)

#### Scenario: Two instances of one component after a condition
- **WHEN** a page declares a `State` under a condition (a pinned panel) before two instances of one component that each declare a toggle (`Details`, `History`), `Details` is opened on a pinned document, a link goes to an unpinned one, `Details` is opened, a link goes to another unpinned one and then back to a pinned one, under both drivers and in a view
- **THEN** after the first link the pinned panel is gone and neither `Details` nor `History` is open (the first position differs: nothing after it is kept); after the link between two unpinned documents `Details` stays open, the same `State` in the same order; after the link back to a pinned one nothing is kept; the console says once that the `State` `0:1` of the page `/a` is the first that differs, and every render is the browser's (`browser/test/navigate.keepState.prefix.test.mjs`: `History: two instances of one component after a condition shift together: nothing after the first difference is kept`, `Navigation API: ...`, `a view: ...`; `browser/test/navigate.keepState.entries.test.mjs`: `two instances of one component after a condition: nothing after the first difference is kept`)

#### Scenario: The note names the State whose place moved
- **WHEN** in development a list differs from the old one at its first `State`, the same navigation is judged twice, and a navigation to the same list follows
- **THEN** the console says once, for the page, `the State 0:1 of the page /doc is the first that differs` and nothing for the same list (`browser/test/navigate.keepState.entries.test.mjs`: `development says once per page which State was the first to differ`)

#### Scenario: A write, then a link
- **WHEN** a handler sets the render key `page` to 2 (the page is shown again for it) and a link then goes to `?page=1`
- **THEN** the key changed from the written 2, so the page's `State` is kept (`browser/test/navigate.keepState.test.mjs`: `History: after a write of a render key to the address, a link back to the rendered value is a render-key navigation`, and `Navigation API: ...`)

#### Scenario: Dialogs, popovers, focus and scroll
- **WHEN** a dialog is open as a modal, a popover is open and a field with a selection has the focus, the window is scrolled, and a link to the same page changes a render key, then one with `data-templstack-noscroll` does, then a link goes to another page
- **THEN** the dialog, the popover, the focus and the selection are as before after each of the first two; the scroll is at the top after the first and where it was after the second; the other page keeps none (`browser/test/navigate.keepState.carry.test.mjs`: `History: a render-key navigation keeps the open dialog and popover and the focus, not the scroll`, and `Navigation API: ...`)

#### Scenario: A shard whose argument is kept
- **WHEN** two shard instances in the region are given the counter and the draft, the counter was incremented, and links change `page`, then `q`, then go to another page
- **THEN** the first asks for its content once, for the kept counter; after the `q` link one request is made, the counter's, and the draft's shard, whose draft started again, asks nothing; after the last none is made (`browser/test/navigate.keepState.shard.test.mjs`: `History: a shard whose argument is a kept State asks once for its value`, and `Navigation API: ...`)

#### Scenario: A shard asks only for a value that differs from the one it was rendered with
- **WHEN** two shard instances in the region are given the counter and the open flag, and a visitor follows a link that changes `page`, toggles the flag twice (back to its seed's value) and follows another, increments the counter and sets the flag, follows a link and another
- **THEN** the first link asks nothing; the second asks nothing, the flag kept at its seed's value; the third makes one request for each shard, with the counter's kept value `1` and the flag `true`; the fourth makes both again, as the content shown still follows the seed (`browser/test/navigate.keepState.shardArgs.test.mjs`: `History: a shard asks once only for arguments that differ from those the server rendered it with`, and `Navigation API: ...`)

#### Scenario: An island of a view loads once
- **WHEN** a page rendered by its view holds a `Component` island given the counter and is followed to, a link changes `page` with the counter at its seed's value, the counter is incremented and another link changes `page`
- **THEN** each load makes one request with the values shown (`0`, then `0`, then the kept `1`) and every render is the browser's (`browser/test/navigate.keepState.shardArgs.test.mjs`: `a view's island loads once, with the values it shows, whether its argument was kept or not`)

#### Scenario: Every State of the list, as the generator classifies it
- **WHEN** `testdata/statekeys` declares in `Seeds` a `State` of a constant seed (`count`), one of a constant function of a constant (`shown`), one seeded from `q.Get()` (`draft`), a `LiveState` from a `Derived` of `q` and `page` (`both`), one from a local read from a key (`local`), one from `q.Peek()` (`peeked`), one from the `Peek` of another `State` (`again`); in `Helper` one from a helper given `ctx` (`hint`), one from a `Derived` that peeks `page` (`ahead`) and one under Go control flow of a statement (`flow`); in `Places` one at the top level (`top`) and one under an `if` (`inIf`); and in a component of the page one of a constant seed (`open`) and one seeded from its parameter (`n`)
- **THEN** the server writes `templstackref.SeedKeys(call, SITE, KEYS...)` for `count`, `shown`, `draft` (`"q"`), `both` (`"page","q"`), `peeked` (`"q"`), `ahead` (`"page"`), `open` and `top`, with no key for a constant seed, and leaves `hint`, `local`, `again`, `n`, `inIf` and `flow` as they are; the view's `$.seed` agrees (`null` for the unclassified, except those no view translates: `hint`, `ahead`, `flow`) with the same site, and no two `State` share a site (`internal/templgen` `TestStateSeedKeys`, `testdata/statekeys`: `Seeds`, `Helper`, `Places`, `Panel`, `Counter`)

#### Scenario: A State made by a Go function or in a function literal
- **WHEN** a template (`Made`) makes a `State` by `newOpen(ctx)`, a Go function of its file that returns `State(ctx, false)`, by `goOpen(ctx)` of a `.go` file, in a loop by the same function, and in a function literal of a statement
- **THEN** the generated code of `Made` and of `newOpen` has no `SeedKeys`: each of these `State` is unknown, the same call for every caller; no view translates a Go function, so the page has none (`internal/templgen` `TestStateMadeByGo`, `testdata/statekeys`: `Made`)

#### Scenario: The site names the package by its import path
- **WHEN** two packages of the same name, `testdata/statekeys` and `testdata/statekeystwin`, each declare a page `Seeds` whose first `State` is `count`
- **THEN** the two sites of `count` differ (`internal/templgen` `TestStateSiteByImportPath`)

#### Scenario: A State used where the browser does not follow it
- **WHEN** a template declares `State` of constant seeds and uses one by `Bind`, one in a text, one given to a component that shows it (all followed), one in a statement passed to a function, one through a `Derived` that a statement reads, one given to a component that reads it in a statement, and one in a helper's argument
- **THEN** the first three are written with `SeedKeys`, in the server's code and in the view's `$.seed`, and the other four are not, on either side (`internal/templgen` `TestStateUsesFollowed`, `testdata/statekeys/uses.templ`: `Uses`)

#### Scenario: Structures that vary
- **WHEN** a template (`Places`) holds a `State` under an `if` with a component under its `else`, and a loop over plain markup; another (`Rows`) calls a component that declares a `State` in a `for`, given the loop's data; another (`Kinds`) calls a component in a case of a type switch; another (`Valued`) renders a component value and a component; another (`Seeds`) calls a component given a read of a key; another (`Helper`) declares a `State` from a Go function given `ctx` in a `{{ }}` statement
- **THEN** the generated code of `Places`, `Kinds` and `Valued` says `templstackref.VaryIn(ctx)` before and `templstackref.VaryOut(ctx)` after the whole `if` with its `else`, the whole type switch and the component value, once each, and none around the loop of plain markup nor `Valued`'s call of a component without arguments; that of `Rows` says it twice (the `for` and the call given data), that of `Seeds` once (the call), that of `Helper` once (the statement that gives `ctx` to `fromContext`); the view says `b.vary(1)` as often as `b.vary(-1)` and at least once (`internal/templgen` `TestVaryingStructures`, `testdata/statekeys`: `Places`, `Rows`, `Kinds`, `Valued`, `Seeds`, `Helper`)

#### Scenario: Structures without a header
- **WHEN** a template (`Headless`) holds a tagless `switch` whose first clause is `default` and whose second has a condition, a `for` of three clauses without a condition, and a `for` of nothing, each with a component call in its body
- **THEN** each of the three says `templstackref.VaryIn(ctx)` before and `templstackref.VaryOut(ctx)` after it, three of each in all, as a structure with a header does; the view wraps the same (`internal/templgen` `TestVaryingStructures`, `testdata/statekeys`: `Headless`)

#### Scenario: Every form of control flow
- **WHEN** `KeepForms` is rendered at `/keepforms?page=2`: an `if`, one with a statement before its condition, an `else if`, an `else`, a `for` over a range, one of three clauses and one with a condition alone, a `switch` on a value, and a tagless `switch` with its default first, between cases, last and with none, each holding a `State`, a component that declares one, a component value and children that declare one, which the `for`s run twice; and `KeepFormsServer`, which the server alone renders, with a `for` of three clauses without a condition, a `for` of nothing, and a type switch that binds its value and one that binds nothing, each holding the same
- **THEN** member `k` lists the top level's `State` keepable and every `State` of every structure unknown: four marks for each structure, eight for each `for`; the view of `/keepforms?page=2` lists the same as the server (`TestPagesCoherence` compares it), `/keepformsserver?page=2` has no view (`internal/coherence/pages` `TestKeepFormsEntries`, the table `keepForms`, `view/keepforms.templ`, `view/keepformsserver.templ`)

#### Scenario: A component call given data
- **WHEN** a page (`Calls`) calls a component with a value read from a key (`Editor(title)`), with an expression over it (`Labeled(title + "!")`), with what a package-level function returns (`Labeled(strconv.Itoa(start))`), with that value and children that declare a `State` (`Framed(title)`), with a constant (`Labeled("notes")`), and with a `State` signal given whole (`Toggle(open)`)
- **THEN** the first four are wrapped in `templstackref.VaryIn(ctx)` and `VaryOut(ctx)`, the other two are not; the children of `Framed` take the wrapping back while they render (`VaryOut`, then a deferred `VaryIn`) so that their `State`, the caller's, keeps its `SeedKeys` form (`internal/templgen` `TestVaryingCalls`, `testdata/statekeys/calls.templ`)

#### Scenario: A component no template writes
- **WHEN** a page (`GoCalls`) renders `goFeed()` (a Go function that renders a component once for each title of a list), `goRepeat()` (one that renders its children twice, given children that declare a `State`), `inFile()` (written in Go in the template's file), `books.Item()` (a method) and `templ.Join(Labeled("joined"))`, none given an argument that varies
- **THEN** each of the five is wrapped in `VaryIn` and `VaryOut`, and the children of `goRepeat` do not take the wrapping back: there is no deferred `VaryIn`, so their `State` is unknown (`internal/templgen` `TestVaryingCalls`, `GoCalls` rows, `testdata/statekeys/calls.templ`; `internal/coherence/pages` `TestKeepServerEntries`, which lists the two `State` of `keepFeed`'s components as unknown)

#### Scenario: Data, a Derived value and what is given whole
- **WHEN** the page `GoCalls` renders `Viewer(doc)`, `doc` being a `Derived`, `Toggle(open)` with a `State`, `Follow(id)` with a `Query` key, `Renamer(rename)` with a package-level procedure, `Labeled(current)` and `Labeled(defaultLabel())` with a package-level variable and a package-level function's result, `Tagged(tag{Name: current})` with a composite literal that holds the variable, `Labeled(string(plainName))` with a conversion of a constant, `Tagged(tag{Name: "a"})`, `Labeled("plain")`, `@plainBox` (a component value of a package-level variable), `Shown(Labeled("shown"))` and `Shown(goFeed())`
- **THEN** `Viewer(doc)`, `Labeled(current)`, `Labeled(defaultLabel())`, `Tagged(tag{Name: current})`, `plainBox` and `Shown(goFeed())` are wrapped; the others are not (`internal/templgen` `TestVaryingCalls`, `GoCalls` rows)

#### Scenario: A function of ui given components
- **WHEN** the page `GoCalls` renders `ui.Wrap(Framed("outer"), Editor(docTitle(id.Get())))` and `ui.Wrap(Framed("outer"), Labeled("inner"))`
- **THEN** the first is wrapped, as the component it is given varies, and the second is not (`internal/templgen` `TestVaryingCalls`, `GoCalls` rows)

#### Scenario: A statement that renders a component
- **WHEN** a page (`Rendered`) has the statements `{{ html := toHTML(ctx, Editor("a")) }}` (a Go function given a component), `{{ _ = Editor("b").Render(ctx, discard) }}`, `{{ made := Editor("c") }}` and `{{ kept := State(ctx, 0) }}`, then renders `made`, and a `switch` of plain markup
- **THEN** the first two statements and the render of `made` are wrapped, three `VaryIn` and three `VaryOut` in all; the statement that only makes a component, the one that declares a `State` and the `switch` of plain markup are not (`internal/templgen` `TestVaryingStatements`, `testdata/statekeys/calls.templ`: `Rendered`)

#### Scenario: A statement, a text and templ.Raw that give ctx to a Go function
- **WHEN** a page (`Helped`) has `{{ note := noteOf(ctx) }}`, the text `{ noteOf(ctx) }`, `@templ.Raw(noteOf(ctx))` and a statement `{{ q := Query(ctx, "q", "") }}`, `noteOf` rendering a component with the `ctx` it is given; and a page (`Gone`) renders `ui.NotFound` of a component value
- **THEN** the first three of `Helped` are wrapped and `Query`'s statement is not, three `VaryIn` in all; `Gone` is wrapped once on the server and once in the view (`b.vary(1)` and `b.vary(-1)`) (`internal/templgen` `TestVaryingHelpers`, `testdata/statekeys/calls.templ`: `Helped`, `Gone`)

#### Scenario: A State after a return
- **WHEN** a template (`Early`) declares a `State` before a `return` written in a `{{ }}` statement, one after a function literal's own `return`, and one after the statement's `return`, and calls `Labeled` before and after the `return`, and `Framed` with children after it; `SameBlock` declares a `State` in the statement of a one-line `return`, after it
- **THEN** the first two keep their `SeedKeys` form and the third and `SameBlock`'s are unknown; `Labeled("early")` is not wrapped, `Labeled("late")` and `Framed("late")` are wrapped, and the children of `Framed` do not take the wrapping back (`internal/templgen` `TestStateAfterReturn`, `testdata/statekeys/early.templ`: `Early`, `SameBlock`)

#### Scenario: A template that calls itself after a return
- **WHEN** a template (`Crumb`) declares a `State`, returns from a `{{ }}` statement when the trail is at its end and otherwise renders itself again
- **THEN** its `State`, before the `return`, keeps its `SeedKeys` form and its call of itself is wrapped (`internal/templgen` `TestStateAfterReturn`: `Crumb`; `internal/coherence/pages` `TestKeepServerEntries`: the first crumb keepable, the two after it unknown)

#### Scenario: A return in the children of a call
- **WHEN** a component's children (`Framed("box")` in `Boxed`) hold a `return` written in a `{{ }}` statement, a `State` and a call of `Labeled` after it, and the template declares a `State` and calls `Labeled` after the call of `Framed`
- **THEN** the `State` in the children is unknown and its `Labeled` is wrapped, as the `return` ends the children alone; the template's own `State` after the call keeps its `SeedKeys` form and its `Labeled` is not wrapped (`internal/templgen` `TestStateAfterReturn`: `Boxed`)

#### Scenario: A goto, a defer and a go make a template conditional as a whole
- **WHEN** a template (`Looped`) holds a label and a `goto` in its statements, one (`Deferred`) a `defer` of a render in a loop, one (`Spawned`) a `go` of a function literal that renders, each with a `State` before them and a call of `Labeled` after, one (`Repeated`) that jumps and renders `{ children... }`, one (`Cut`) that renders its children after a `return` of its function, and one (`Whole`) with no exit that renders them
- **THEN** each `State` is unknown and each `Labeled` call and the `{ children... }` render of `Repeated` and `Cut` are wrapped, that of `Whole` is not; in `Deferred` and `Spawned` the render says `VaryIn`, then a deferred `VaryOut`, before the statement of the `defer` or the `go` (`internal/templgen` `TestStateAfterReturn`: `Looped`, `Deferred`, `Spawned`, `Repeated`, `Cut`, `Whole`; `internal/coherence/pages` `TestKeepServerEntries`: `keepLoop`'s own and its component's two `State` unknown, and the `State` of the children `keepRepeat` renders twice through a `goto` unknown each time)

#### Scenario: What holds ctx renders
- **WHEN** a page (`Carded`) renders a component through what holds `ctx` without being given it: a function literal that captured `ctx` called directly, in `templ.Raw`, from a struct's field, from a map, given to a Go function, sent on a channel and received by a call, or as a method value bound earlier; a method of a value built with `ctx` (a composite literal, what a Go function given `ctx` returns); and a template given whole a `State` seeded with such a value (`Holding(sealed)`); and calls what does not hold it: a method of a value that cannot hold a context (`rec.Upper()`), a function literal called where it is written, `strings.ToUpper(title)`, a call given a function that holds no `ctx`, `Holding(plain)`, and a handler's function literal of an `on.Click` call
- **THEN** each of the first group is wrapped in `VaryIn` and `VaryOut`, and none of the second is (`internal/templgen` `TestVaryingCalls`, `testdata/statekeys/calls.templ`: `Carded`, the `literal` button; `internal/coherence/pages` `TestKeepServerEntries`: `KeepServer`'s `card`, which renders `keepCard` for data through `templ.Raw`, its `State` unknown)

#### Scenario: A stale package is no template
- **WHEN** `testdata/keepstale/page` is generated alone, calling `kit.Box()`, whose generated files on disk are those of an older `Box`, and `fresh.Box()`, whose files are current; then `kit` and `page` are generated in one run
- **THEN** alone, the call of `kit.Box` is wrapped and that of `fresh.Box` is not; in one run, with `kit`'s files written first, neither is wrapped (`internal/templgen` `TestVaryingStaleCallee`, `testdata/keepstale`)

#### Scenario: Member k of a render
- **WHEN** a render of `/?q=e&page=2` with the render key `page` makes a `State` of constant seed, a `LiveState` seeded from `q`, one the generator did not classify, one of a map type, one of a nil interface, then, between `VaryIn` and `VaryOut`, one `State`, a nested `VaryIn` and `VaryOut` and another, and after the `VaryOut` one more; a `State` of the layouts and a `Query` of the region are also made
- **THEN** the table ends with `"k":[["0:1","i","a1b2c3d4:0",[]],["0:2","t","a1b2c3d4:1",["q"]],["0:3","b","",null],["0:4","?","",null],["0:5","?","",null],["0:6","i","a1b2c3d4:2",null],["0:7","i","a1b2c3d4:3",null],["0:8","i","a1b2c3d4:4",[]]]`, and without a render key the table holds no `"k":` (`rx/ref` `TestSeedKeysMember`)

#### Scenario: Member k is read whole
- **WHEN** a table's member `k` lists an identity twice, an entry whose identity is a number or of a shard (`1:0`), an empty type, a site that is a number, a key that is a number, an entry of three items, or is an object, and one lists `[]`, or three well-formed entries
- **THEN** the server's reader and the browser's refuse the first seven and the object, and accept the others, which the browser reads as `{ id, typeText, site, keys }` and a table without `k` as no list (`internal/render` `TestKeepMemberRead`; `browser/test/navigate.keepState.table.test.mjs`: `member k is read whole, or the table refused`)

#### Scenario: A view marks its State
- **WHEN** a view declares `$.seed(state, ["q"], "a1b2c3d4:0")` and `$.seed(state, null)`
- **THEN** the call returns the signal and the registry holds the keys and the site for the first, `null` keys and `""` for the second (`browser/test/navigate.keepState.table.test.mjs`: `$.seed marks a view's State with its seed's keys and its site and returns it`)

#### Scenario: A State of no wire type
- **WHEN** a region lists a `State` with the type `"?"` and one with `i`, and a navigation changes `page`
- **THEN** only the second is kept (`browser/test/navigate.keepState.table.test.mjs`: `a State listed with the type "?" (no wire type, or nil) is never kept; the others are`)

#### Scenario: The view's list is the server's
- **WHEN** the page `KeepSites`, with a render key, a `State` at the top level, one seeded from the key, one under an `if`, a component under that `if`, one in the children of a component and a component at the top level, is rendered by the server and by its view at `/keepsites?page=2`
- **THEN** member `k` of the server's table and the view's list are equal (`internal/coherence/pages` `TestPagesCoherence`, `/keepsites?page=2`, `view/keepsites.templ`)

#### Scenario: Which States of KeepSites are keepable
- **WHEN** `KeepSites` is rendered at `/keepsites?page=2` in development: two `State` at the top level; under an `if`, an `else if`, an `else`, a `for` (two rows) and a `switch` case a `State` of its own, a component's, a component value's and the children's; then the top level's children, a component value and a component; then a component given data (`keepCard(n)`) with children that declare a `State`, one given a `State` signal whole and one given a constant
- **THEN** member `k` lists the first two keepable, each `State` made under a condition unknown, the top level's children keepable, its component value's unknown and its component keepable, the component given data unknown, its children's `State` keepable, and the other two components' keepable (`kk`, then unknown ones, `k-k`, then `-kkk`) (`internal/coherence/pages` `TestKeepSitesEntries`)

#### Scenario: Which States of KeepServer are keepable
- **WHEN** `KeepServer`, which the server alone renders, is rendered at `/keepserver?page=2`: a `State` at the top level, two made by Go functions (of the `.templ` file and of a `.go` file), a component's in a case of a type switch, two rows' `State`, a component's rendered for data by a function literal that captured `ctx` (`card`, in `templ.Raw`), the two a component written in Go (`keepFeed`) renders, a shard's own `State`, a component's at the top level, three crumbs (`keepCrumb`, which returns from a statement and renders itself again) `keepLoop`, which loops through a `goto`, with its own `State` and its component's, rendered twice, and `keepRepeat`, which renders its children, that declare a `State`, twice through a `goto`
- **THEN** member `k` lists the top level's keepable, the two Go-made ones unknown, the type switch case's unknown, the rows' unknown, the one `card` renders unknown, the two of `keepFeed` unknown though it is given no argument, none of the shard's, the component's at the top level keepable, the first crumb's keepable and the two after its `return` unknown, `keepLoop`'s own and its component's two unknown, and the children's `State` of `keepRepeat` unknown on each pass (the marks in order: `k`, `--`, `-`, `--`, `-`, `--`, `k`, `k--`, `---`, `--`) (`internal/coherence/pages` `TestKeepServerEntries`)

#### Scenario: A fresh load of a list page's State
- **WHEN** a visitor at `/list` adds to the counter, types a note in a bound field, opens a panel of a component in another file, expands a row, follows the pager, goes back and forward, searches `e`, follows the pager of the search and goes back, and then loads `/list?page=1` as a document, in both navigation modes
- **THEN** after each navigation that changes `page` or `q` the counter, the note and the panel are as they were, the draft, seeded from `q`, and the one seeded from `q.Peek()` show `e` after the search and nothing before; a row opened on page 1 is not open on page 2; a `State` seeded from the page's parameter shows what a fresh load shows; after the document load all start from their seeds (`browser/e2e/freshload` `TestFreshLoad`, page `list`: its `check`)

#### Scenario: A note before a search, in a clicked-through page
- **WHEN** a visitor at `/docs` (`id` read in a statement; a note, odd `id`, declares its note `State` under an `if` before the search `State` at the top level, a list, even `id`, declares its pick `State` under an `if` after it) types a note, follows the link to the list, types a search, follows the link to a note, types a search and a note, and follows the link to another note, in both navigation modes
- **THEN** the note's text never lands in the search: after the link to the list the search is empty (its place moved) and no pick shows a text, after the link back to the note the note and the search are empty, and between two notes the search keeps its text and the note starts again (`browser/e2e/freshload` `TestFreshLoad`, page `docs`: its `check`, the steps `type a note`, `to the list`, `type a search`, `to the note`, `type a search and a note`, `to another note`)

#### Scenario: Rows whose State a Go function makes
- **WHEN** a visitor at `/shelf` (rows listed by `page`, each row binding a note `State` made by a Go function, the page kept on the server) types in row 2, follows the pager to 2 and back to 1
- **THEN** the text shows in row 2 after typing, and no row carries a note after either link, as a fresh load shows (`browser/e2e/freshload` `TestFreshLoad`, page `shelf`: its `check`, the steps `type in row 2`, `pager 2`, `pager 1`)

#### Scenario: A detail page: keeping stops at a pinned panel
- **WHEN** a visitor arrives by clicks at `/detail` (`id` read in a statement; a pinned document, odd `id`, shows a `Collapsible` panel, `Pin`, under an `if` before two other instances of it, `Details` and `History`, each with its own open `State`, and an editor given the document, with a draft), opens `Details`, types a draft, follows the link to document 2 (unpinned), opens `Details` and types a draft again, and follows the link to document 4, in both navigation modes
- **THEN** after the link to document 2 nothing is open and the draft is empty (keeping stops at the pinned panel, the first `State` that differs); after the link to document 4 `Details` is still open, `History` is closed and the draft is empty, the `Editor`, given the document, starting its draft again (`browser/e2e/freshload` `TestFreshLoad`, page `detail`: its `check`, the steps `open Details`, `type a draft`, `to document 2`, `open Details again`, `type a draft again`, `to document 4`)

#### Scenario: A seed that reads a key directly is keyed
- **WHEN** a page seeds a `State` with `id.Get()`, one with `id.Peek()` and one with `QueryFlag` key `open`'s `Get`
- **THEN** each is written with `SeedKeys` listing its key (`id`, `id`, `open`), on the server and in the view's `$.seed` (`internal/templgen` `TestStateSeedRules`, `testdata/seedrules/rules.templ`: rule 1, `getID`, `peekID`, `flag`)

#### Scenario: A seed that reads a key through a package-level function is keyed
- **WHEN** a page seeds a `State` with `draftFor(id.Peek())`, one with `clamp(page.Get(), 1, 10)` and one with a function of another package of the module given `page`
- **THEN** each lists its key (`id`, `page`, `page`) (`internal/templgen` `TestStateSeedRules`, `testdata/seedrules/rules.templ`: rule 2, `viaFunc`, `viaClamp`, `viaOtherPackage`)

#### Scenario: A seed that reads a key through a Derived is keyed
- **WHEN** a page seeds a `State` from a `Derived` of `id`, from one of a function of `id`, from a `Derived` of a `Derived` of `id`, and from a `Derived` of two keys
- **THEN** the keys are `id`, `id`, `id` and `id,page` (`internal/templgen` `TestStateSeedRules`, `testdata/seedrules/rules.templ`: rule 3, `viaDerived`, `viaDerivedFunc`, `viaDerivedOfDerived`, `viaDerivedTwo`)

#### Scenario: A seed that reads two keys lists both
- **WHEN** a page seeds a `State` with `id.Get()+page.Peek()`, one with a function given `id` and `q`, a `LiveState` with a function given `page` and `q`, and one with `id.Get()+id.Peek()`
- **THEN** the keys are `id,page`, `id,q`, `page,q` (sorted) and `id` (listed once) (`internal/templgen` `TestStateSeedRules`, `testdata/seedrules/rules.templ`: rule 4, `twoKeys`, `twoKeysInFunc`, `twoKeysLive`, `sameKeyTwice`)

#### Scenario: What does not count as reading a key is unknown
- **WHEN** a page seeds a `State` with a local copy of a key (`v := id.Get()`), with a helper given `ctx`, with the `Peek` and the `Get` of another `State`, with a key and the `Peek` of a `State`, and with a key given as a template parameter (`Get` and `Peek`)
- **THEN** each is left as it is on the server and `$.seed(…, null)` in a view (no view for the helper), and the `State` that another seed reads (`base`) is unknown too (`internal/templgen` `TestStateSeedRules`, `testdata/seedrules/rules.templ`: rule 5, `localCopy`, `withCtx`, `peekOfState`, `getOfState`, `mixed`, `param`, `paramPeek`, `base`)

#### Scenario: Constant seeds are keyed by nothing
- **WHEN** a page seeds a `State` with a literal, a string literal, a constant, an expression of constants, a composite literal, a struct literal with field keys, a package-level function on constants (of this package, of another package of the module, of the standard library), a package variable, a field of it and a method of it
- **THEN** each is written with `SeedKeys` and no key, so it is kept on every render-key navigation; the pages of the composite literals, the package variable, its field and its method, and the helper have no view (`internal/templgen` `TestStateSeedRules`, `testdata/seedrules/rules.templ`: rule 6, `literal` to `pkgMethod`)

### Requirement: Query pairs are compared by key
When the runtime decides whether two addresses of one page differ only in URL
state (a link, a GET form, `ui.Go`, `ui.Replace`, back and forward), or name
the same page, it SHALL compare the pairs of the query that no `Query` of the
page declares as the server reads them: each pair decoded by the rule of "Text
forms of URL state" (`+` is a space, percent escapes in either case), the pairs
ordered by key, and the values of one key kept in their order. Another order
between keys SHALL be the same state, with nothing fetched; `?tag=a&tag=b`
SHALL differ from `?tag=b&tag=a`; `+` SHALL equal `%20` and `%2f` equal `%2F`;
`?a=` SHALL differ from no pair, and `?a` SHALL equal `?a=`; a pair that cannot
be decoded (a malformed escape, invalid UTF-8, a `;`) SHALL be compared as its
text. An undeclared pair that changed, and a render key that changed, SHALL
still be fetched. On a page that declares no key every destination SHALL still
be fetched. The address writer SHALL be unchanged.

An entry SHALL be its address's text, whatever two addresses name, under both
drivers. A link or a GET form followed in place to the address of the current
entry, as written (the URL asked for equals `location.href` as serialised:
`href=""` on a page without a fragment is that address, `href="?"` is another
text; on a page with a fragment `href=""` is the address without it, which the
browser loads as a document and the runtime leaves alone), SHALL re-mark and
replace that entry, as a normal load does, whether the runtime or the
application made it (its own `history.pushState` or `replaceState` while the
page is on screen), under both drivers. The replacement SHALL write the
runtime's mark alone: the entry's state, the application's members included, is
gone, as after a load (`data-templstack-replace` and `ui.Replace` do the
same). While a back or forward is under way, until the page of the entry it
reached is on screen, the current entry is another page's, and a link to its
address adds an entry, under both drivers (the Navigation API driver, whose
browser commits a traversal at once, decides it itself: capability
`client-navigation`, requirement "A link during a pending back or forward adds
its entry"). A
replaced entry SHALL keep its place: one the application pushed sits after the
runtime's entry of the page (index + 1), one it made in place keeps the entry's
index. The History driver's note of an address SHALL stay "not pushed" once one
of the page's entries at that address was not pushed, so the index can be wrong
only low: `ui.BackOr` then shows its destination instead of going back, and it
never leaves the site from the first entry. A link or GET form to any other
text SHALL add an entry: also when only the order of its pairs, a URL-state
key, or a URL-state key and a fragment differ. The address the link asked for
SHALL decide, not a redirect's: a link to `/r` that redirects to the address on
screen adds an entry, as an HTTP redirect in a normal load does. `ui.Go` and a
mutation's redirect SHALL push. A link to a fragment of the address on screen
is the browser's. What decides the notes the History driver keeps for an
application entry SHALL be the same text: the address as written, without
fragment, with every pair as text and in its order, not by key and not without
the pairs of the page's followed keys, so two application entries whose pairs
differ only in order keep their own notes. The same STATE, which compares the
pairs by key, SHALL decide only what is FETCHED: a link to the same pairs in
another order adds an entry and, on a page with followed keys, fetches nothing,
on a page that declares no key it is fetched, as any destination of such a
page; a link that changes a followed key and adds a fragment is fetched and
adds an entry; back and forward between such entries SHALL fetch nothing under
both drivers; and the History driver SHALL keep the scroll position of each
entry by the entry, two entries whose pairs differ only in order keeping their
own.

#### Scenario: Another order, other escapes
- **WHEN** the shared table holds a move from `?tag=go&sort=new` to `?sort=new&tag=go`, from `?tag=go` to `?tag=%67o`, from `?u=a+b` to `?u=a%20b&page=2`, from `?u=%2f` to `?u=%2F&page=2`, and from `?tag=a&x=1&tag=b` to `?x=1&tag=a&page=2&tag=b`, with `page` declared
- **THEN** each is a change of URL state alone (`browser/test/urlState.test.mjs`: `navigations that change only URL state follow the shared table`; `browser/testdata/urlstate.json`, the cases "other pairs in another order: the same pairs, nothing else changes", "other pairs compared decoded", "a space as + or as an escape", "escapes in either case", "the values of one key in their order, other keys between them")

#### Scenario: Values of one key in another order
- **WHEN** the table holds a move from `?tag=a&tag=b` to `?tag=b&tag=a&page=2`
- **THEN** it is not a change of URL state alone (`browser/test/urlState.test.mjs`: `navigations that change only URL state follow the shared table`; the case "the values of one key in another order")

#### Scenario: An empty value and a key without a value
- **WHEN** the table holds a move from `?u=` to `?page=2`, and from `?u` to `?u=&page=2`
- **THEN** the first is not a change of URL state alone, an empty value being no absent pair, and the second is one (`browser/test/urlState.test.mjs`: `navigations that change only URL state follow the shared table`; the cases "an empty value is not an absent pair", "a key without = has an empty value")

#### Scenario: A page without URL state
- **WHEN** the table holds a move from `?tag=go&sort=new` to `?sort=new&tag=go` on a page that declares no key
- **THEN** it is not a change of URL state alone (`browser/test/urlState.test.mjs`: `navigations that change only URL state follow the shared table`; the case "the same pairs on a page without URL state")

#### Scenario: Back and forward between the same pairs
- **WHEN** a link, back and forward move between `/a?a=1&utm=x&b=2` and `/a?b=2&utm=x&f=1&a=1`, and, after the address was written by a field, back moves to the entry whose pairs a link gave in another order, under both drivers
- **THEN** nothing is fetched, each entry keeps its own address, and the signals are those of the entry (`browser/test/navigate.pairOrder.test.mjs`: `history: a link and back and forward between the same pairs in another order fetch nothing`, `history: back to the same pairs in the order a link gave them, from the order a write gave them, fetches nothing`, and `api: ...`)

#### Scenario: A pair that changed is fetched
- **WHEN** a link changes the value of a render key while the pairs are in another order, or changes the value of a pair no key declares
- **THEN** the destination is fetched (`browser/test/navigate.pairOrder.test.mjs`: `history: a render key that changed in another order is fetched`, `history: a pair no key declares that changed is fetched`, and `api: ...`)

#### Scenario: An entry is its address's text, on a page with followed keys
- **WHEN** a page on `/a?x=1&y=2` with the followed keys `f` and `g` follows a link to `/a?y=2&x=1`, then goes back, under both drivers
- **THEN** the address is `/a?y=2&x=1` with two entries and nothing fetched, and after back it is `/a?x=1&y=2`, two entries and nothing fetched (`browser/test/navigate.pairOrder.test.mjs`: `history: with followed keys, a link to the same pairs in another order adds an entry and fetches nothing; back neither`, and `api: ...`)

#### Scenario: An entry is its address's text, on a page without a key
- **WHEN** a page on `/a?x=1&y=2` that declares no key follows a link to `/a?y=2&x=1`, then goes back and forward, under both drivers
- **THEN** the link is fetched once and adds an entry, and back and forward fetch nothing, the addresses being `/a?x=1&y=2` and `/a?y=2&x=1` (`browser/test/navigate.pairOrder.test.mjs`: `history: without keys, a link to the same pairs in another order is fetched and adds an entry; back and forward fetch nothing`, and `api: ...`)

#### Scenario: A link to the address on screen
- **WHEN** a page without keys on `/a?x=1&y=2` follows a link to `/a?x=1&y=2`, under the History driver
- **THEN** the link is fetched and the entry is replaced: one entry, the same address (`browser/test/navigate.pairOrder.test.mjs`: `history: a link to the address on screen as written is fetched and replaces the entry`)

#### Scenario: A link to the address on screen, under both drivers
- **WHEN** a page with followed keys `j` and `k` on `/a?j=0&k=1` follows a link to `/a?j=0&k=1`, under both drivers
- **THEN** the link is taken over and fetched, the address is the same and there is one entry (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to the address on screen as written replaces the entry`, and `api: ...`)

#### Scenario: Another text adds an entry
- **WHEN** the same page follows a link to `/a?k=1&j=0` (the same pairs in another order), to `/a?j=0&k=2` (a followed key changed), or to `/a?j=0&k=2#sec` (a followed key changed and a fragment added), under both drivers
- **THEN** each is taken over and adds an entry, the first two fetch nothing and the third fetches `/a?j=0&k=2` once, and the addresses are the ones written (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to the same pairs in another order adds an entry`, `history: a link to a changed followed key adds an entry`, `history: a link to a changed followed key and a fragment adds an entry`, and `api: ...`)

#### Scenario: Back from a followed key and a fragment
- **WHEN** after the link to `/a?j=0&k=2#sec` the visitor goes back, under both drivers
- **THEN** the address is `/a?j=0&k=1`, two entries remain and nothing more is fetched (`browser/test/navigate.sameEntry.test.mjs`: `history: back from the entry a changed followed key and a fragment added fetches nothing`, and `api: ...`)

#### Scenario: A fragment alone is the browser's
- **WHEN** the same page follows a link to `/a?j=0&k=1#sec`, under both drivers
- **THEN** the runtime does not take it over, nothing is fetched and no entry is added by it (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to a fragment alone is the browser's`, and `api: ...`)

#### Scenario: The address the link asked for decides
- **WHEN** the same page follows a link to `/r`, which answers a redirect to `/a?j=0&k=1`, the address on screen, under both drivers
- **THEN** `/r` and `/a?j=0&k=1` are fetched, the address is `/a?j=0&k=1` and a second entry was added (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to an address a redirect brings back to the one on screen adds an entry`, and `api: ...`)

#### Scenario: A link that changes a followed key and adds a fragment, in Chrome
- **WHEN** a page on `/search` follows a link to `/search?page=2#sec`, with `page` followed, then goes back, under the Navigation API driver and under the History driver
- **THEN** the link is fetched and adds one entry, `page 2` is shown at `?page=2#sec`, and back shows `/search` again without a fetch; `/search` was requested twice in all, the document load and the link (`browser/e2e` `TestSameEntryInTheBrowser`, the subtests `api` and `history`)

#### Scenario: Notes of two application entries
- **WHEN** a page `/a` that follows `x` and `y` is on screen under the History driver, the application pushes `/a?x=1&y=2`, a link to `/b` is followed, the application pushes `/a?y=2&x=1` on `/b`, and the visitor goes back two entries
- **THEN** the address is `/a?x=1&y=2`, the page of `/a` is shown in place and no document is loaded (`browser/test/navigate.notes.test.mjs`: `history: two application entries whose pairs differ only in order keep their own notes`)

#### Scenario: Scroll positions are per entry
- **WHEN** a page on `/a?x=1&y=2`, with followed keys or without, is scrolled to 100, follows a link to `/a?y=2&x=1`, is scrolled to 300, goes back and forward, under the History driver
- **THEN** back restores 100 and forward restores 300 (`browser/test/navigate.pairOrder.test.mjs`: `history: two entries whose pairs differ only in order keep their own scroll positions (followed keys)` and `(no key)`)

#### Scenario: A link with an empty href
- **WHEN** the page with followed keys `j` and `k` on `/a?j=0&k=1` follows a link with `href=""`, under both drivers
- **THEN** it is taken over and fetched, the address is the same and the entry is replaced: one entry (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to an empty href (the address on screen) replaces the entry`, and `api: ...`)

#### Scenario: A link with an empty href on an address with a fragment
- **WHEN** the same page on `/a?j=0&k=1#x` follows a link with `href=""`, under both drivers
- **THEN** the runtime does not take it over, nothing is fetched and no entry is added by it (`browser/test/navigate.sameEntry.test.mjs`: `history: at an address with a fragment, a link with an empty href is the browser's`, and `api: ...`)

#### Scenario: A link with an href of a question mark
- **WHEN** the same page on `/a?j=0&k=1` follows a link with `href="?"`, which is `/a?`, another text than `/a`, under both drivers
- **THEN** it is taken over and adds an entry, the address is `/a?` and nothing is fetched, the same state being on screen (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to an href of ? (an empty query, another text) adds an entry`, and `api: ...`)

#### Scenario: A GET form to the address on screen
- **WHEN** the same page submits a GET form whose action is `/a` with the fields `j=0` and `k=1`, which make the address on screen, under both drivers
- **THEN** the submit is taken over and fetched, the address is `/a?j=0&k=1` and the entry is replaced: one entry (`browser/test/navigate.sameEntry.test.mjs`: `history: a GET form whose action makes the address on screen replaces the entry`, and `api: ...`)

#### Scenario: ui.Go to the address on screen
- **WHEN** the same page follows `ui.Go` to `/a?j=0&k=1`, under both drivers
- **THEN** the address is fetched once and an entry is added: two entries (`browser/test/navigate.sameEntry.test.mjs`: `history: ui.Go to the address on screen adds an entry`, and `api: ...`)

#### Scenario: Known difference: a link to the address of the application's own current entry
- **WHEN** the application calls `history.pushState` to `/a?app=1` on the page on `/a?j=0&k=1` and a link to exactly `/a?app=1` is followed, under both drivers
- **THEN** there is no difference between the drivers any more: the link is taken over and fetched once, the address is `/a?app=1` and the entry the application pushed is replaced, two entries under both (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to the address of the application's own current entry replaces it`, and `api: ...`)

#### Scenario: A replaced entry keeps no state and keeps its place
- **WHEN** a link to exactly the address of the current entry is followed under the History driver, the entry being one the application pushed with an object state or with a string state, one the runtime made that the application gave members, or one the application made in place with its state cleared
- **THEN** the entry's state is the runtime's mark alone and the number of entries is the same; the index in the mark is 1 for an entry the application pushed (after the runtime's entry of the page at index 0) and 0 for the others (`browser/test/navigate.sameEntry.test.mjs`: `history: the entry the application pushed with an object state, replaced by a link, keeps none of its state and its place`, `...the application pushed with a string state...`, `...the runtime's, with the application's members...`, `...the application made in place, its state cleared...`)

#### Scenario: Going back from a replaced application entry
- **WHEN** the application pushed `/a?app=1`, a link to exactly it replaced that entry, and the page calls `ui.BackOr("/list")`, under the History driver with view transitions
- **THEN** the browser goes back one entry to `/a?j=0&k=1`, the transition typed `back` after the link's `forward` (`browser/test/navigate.sameEntry.test.mjs`: `history: backOr from a replaced application entry goes back, typed back`)

#### Scenario: A pending back
- **WHEN** a visitor on `/b` follows a link to `/a`, goes back so that `/b` is requested and still pending while `/a` is shown, and a link to the address of the entry reached, `/b`, is followed; or the same with an entry the application made on `/b` before the link to `/a`, under the History driver
- **THEN** the link adds an entry, as a navigation to another address does: the entries are `/b`, `/b` for the runtime's entry and `/b`, `/b`, `/b` for the application's (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to the address of the runtime's entry of another page during a pending back to it adds an entry`, `history: a link to the address of the application's entry of another page during a pending back to it adds an entry`)

#### Scenario: Entries of one address share a note
- **WHEN** the first entry of the page was made the application's in place (its state cleared with `replaceState(null, "")`, or an unmarked entry with the state `"home"` at load), the application then pushed an entry at the same address (at a fragment of it in one of the tests), the visitor went back to the first entry, followed a link to its address and the page calls `ui.BackOr("/list")`, under the History driver
- **THEN** the replaced entry's index is 0 and `ui.BackOr` does not go back (`browser/test/navigate.sameEntry.test.mjs`: `history: the first entry cleared in place, then pushed at its address: a link to its address keeps index 0 and backOr does not go back`, `...cleared in place, then pushed at a fragment of its address...`, `...unmarked at load, then pushed at its address...`)

#### Scenario: A replace of URL state keeps the place of a pushed entry
- **WHEN** the application pushed an entry at the address on screen and `ui.Replace` then changes URL state only, under the History driver
- **THEN** the entries are two and `ui.BackOr("/list")` goes back one entry (`browser/test/navigate.sameEntry.test.mjs`: `history: ui.Replace of URL state on a pushed application entry keeps its place`)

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

### Requirement: A write of a render key renders the page again
A write of a render key, a `Set` of its signal or a field bound to it, SHALL
show the page on screen again for the address with the new value, in place and in
the same history entry, prepared as a navigation to that address prepares it,
and `templstack:navigate` SHALL fire with `refresh: true`. A write of a key the
browser follows SHALL be written to the address and render nothing. What wrote
the key SHALL decide the rest: typed text writes the address and is rendered
behind its field (requirement "Typed text is rendered behind the field it was
typed into"), and any other write is a move (requirement "A move is a navigation
to the address with the written keys").

By default each render SHALL be one page request. Under
`ui.ServerNavigation(false)` a page with a view, and always a page with
`ssr=false`, SHALL ask for its data alone, one request, and its view renders it.
Where the view fails to render, the server's render of the page SHALL show it
instead, in place.
A field bound with `Lazy` SHALL render when it makes its write.

A page the runtime does not show in place, having no page list, SHALL write the
address alone, which development mode says once per page: `templstack: the page
PATH cannot be rendered again in place: a write of its render key changes the
address only (KEYS): serve it from a route tree, or list it with
ui.RegisterPages`.

The address as written SHALL be tracked apart from the address the page was
shown for: back and forward between entries that differ only in keys the browser
follows SHALL fetch nothing, under both drivers, also after a write rendered the
page, one that showed a flash included; and a link that changes a followed key
alone SHALL leave what a later navigation that changes a render key compares a
`State`'s seed with.

#### Scenario: A Set renders the page
- **WHEN** a counter of the page was incremented and a handler sets the render key `page` to 2
- **THEN** 300 ms later the address is `/a?page=2`, one request was made for it, history holds no new entry, the counter is kept, a `State` seeded from `page` starts again, `templstack:navigate` fired once with `swap` `page`, `render` `server` and `refresh` true, and nothing more is rendered, under both drivers (`browser/test/urlState.renderWrite.test.mjs`: `history: a write of a render key renders the page again for the written address, its States kept, no entry added`, and `api: ...`)

#### Scenario: A followed key
- **WHEN** a handler sets a key the browser follows on a page that has render keys
- **THEN** the address is written, no request is made and no event fires (`browser/test/urlState.renderWrite.test.mjs`: `history: a write of a key the browser follows renders nothing`, and `api: ...`)

#### Scenario: A write back before the render
- **WHEN** a render key is set and set back to the value the page was rendered for, before anything is asked
- **THEN** no request is made (`browser/test/urlState.renderWrite.test.mjs`: `history: a write back to the rendered value before the render asks for none`, and `api: ...`)

#### Scenario: Several writes within a second
- **WHEN** `q` is set to `a` and rendered, then to `ab`, `abc` and `abcd` within a second
- **THEN** one more request is made, for `abcd` (`browser/test/urlState.renderWrite.test.mjs`: `history: several writes inside a second give one render, for the last value`, and `api: ...`)

#### Scenario: A view renders it
- **WHEN** the navigations of a page are rendered by its view, a counter was incremented and the render key `page` is set
- **THEN** one data request and no page request is made, the browser renders and the counter is kept (`browser/test/urlState.renderWriteView.test.mjs`: `a write renders the page again by its view: one data request, no page, its States kept`)

#### Scenario: Typing into a box of the page
- **WHEN** a visitor types into a box of the page bound to its own render key, with pauses that write and a server that answers after more keys were typed, under both drivers, rendered by the server and by the view
- **THEN** the page region alone is replaced, the box keeps the whole text, the caret and the focus, also when typed in the middle of the text, the counter is kept, no document is loaded and Back leaves the page (`examples/page_modes` `TestTypingRendersTheReportAgain`, build tag `e2e`, the box `#own`)

#### Scenario: A Lazy box
- **WHEN** the visitor types into a box bound with `Lazy` and then another render key is written and rendered, and then the box changes
- **THEN** nothing is written while typing, the other key's render leaves the box's text, and the change writes and renders the box's key (`browser/test/urlState.renderWriteLive.test.mjs`: `history: a Lazy box renders the page on change alone`, and `api: ...`)

#### Scenario: A page not shown in place
- **WHEN** the runtime has no page list and a render key is written twice, in development
- **THEN** the address changes, no request and no document load is made, and the console says once that the page cannot be rendered again in place (`browser/test/urlState.renderWrite.test.mjs`: `history: a page not shown in place writes the address alone, said once in development`, and `api: ...`)

#### Scenario: The rendered page against a fresh one
- **WHEN** the differential test sets the report page's render key, rendered by the server and by the view
- **THEN** the two pages look the same (`examples/page_modes` `TestDifferPageModes`, build tag `e2e`)

#### Scenario: Back over a followed key after a flashed page was rendered
- **WHEN** a page at `/a?side=y` shows a flash, `q` is written and rendered, a link changes the followed key `side` alone, and the visitor goes back
- **THEN** the address is `/a?side=y&q=a`, `side` is `y` and no further request is made (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: after a flashed page was rendered back over a followed key fetches nothing`, and `api: ...`)

#### Scenario: A State after a link of a followed key
- **WHEN** a page's `State` is seeded from the followed key `tab`, a link changes `tab` alone, and a link then changes `page` and keeps that `tab`
- **THEN** the first fetches nothing and keeps the `State`, and the second starts it again (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: after a link that changed a followed key alone, a State seeded from it starts again at the next render`, and `api: ...`)

#### Scenario: A write after a link of a followed key
- **WHEN** a link changes `tab` alone and then `page` is set
- **THEN** the page is requested for the address with both (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a write after such a link renders the address with both`, and `api: ...`)

#### Scenario: A view that fails
- **WHEN** the view of the page throws as it renders the write of its render key
- **THEN** one data request and then one page request are made, the server's render is shown in place and no document is loaded (`browser/test/urlState.renderWriteView.test.mjs`: `a view that fails leaves a write's render to the server`)

### Requirement: Typed text is rendered behind the field it was typed into
Typed text SHALL be a write made by a field text is typed into: a textarea,
editable content, or an input of type `text`, `search`, `url`, `tel`, `email`,
`password` or none, by its binding, or in the handler of the visitor's `input`
or `change` event on it, delayed or not, with what the effects of that update
write. The key, the address and the field SHALL keep the typed value, the
address written as for any key, and the page SHALL then be rendered for it. What
is typed while that render is under way SHALL stay, with the caret, and be
written and rendered next, in a page that takes what was entered (requirement
"What a render after a write keeps"; another visitor's page does not).

The render SHALL be held back while it would lose something entered in the part
of the page it replaces, the page region or the body: a `ConfirmLeave` of that
part is true (the guard is not asked); a file is chosen; a field shows what its
type does not take, a date half filled included; a field without a binding is
edited, holding something else than the element as written holds; editable text
was changed; a choice is still being made; a text field has the focus and cannot
be found again; or a bound field or a snapshot holds a changed value that would
not be kept (requirement "What a render after a write keeps"). A held render
SHALL be looked at again after each update of the page, each `input`, `change`,
`focusout` and `reset` event, each click and the end of a call or a submission,
and SHALL be made once nothing would be lost. What the render does not replace or
gives back, an element kept with `Keep`, a field of a stored value or of a
layout's `State`, SHALL hold back nothing. While a render is held back, a later
navigation SHALL compare a `State`'s seed with the address the page on screen was
rendered for, not with the written one. In development mode the console
SHALL say once per page what held it: `templstack: a write of "KEY" changed the
address of PATH alone: to render the page again would lose something of the
visitor's: WHAT`, with the element.

Once the answer is a page that does not take what was entered, what would be lost
is judged as before a page of another address: everything entered that no address
or storage holds, also a field of a `State` that would else be kept and what an
element kept with `Keep` holds, an edited snapshot included. A field of URL state
or of a stored value holds nothing back, also where its write still waits, which
is then not made. The field that wrote the key holds nothing back where it has no
binding.

#### Scenario: The handler of a visitor's input
- **WHEN** the `on.input` handler of a field without a binding sets a render key, at once and with `Debounce(300)`
- **THEN** the page is written and rendered with no leave guard asked and the draft beside it stays (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: what the handler of a visitor's input sets is a field's write`, `history: what the handler of a visitor's input, delayed sets is a field's write`, and `api: ...`)

#### Scenario: A script's input event
- **WHEN** a script dispatches the `input` event whose handler sets the key, beside a draft
- **THEN** it is no typed text: the move is dropped, the address unchanged and no guard asked (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: what the handler of a script's input event sets is no field's write`, and `api: ...`)

#### Scenario: A click right after typing
- **WHEN** a `Lazy` field bound to `q` holds typed text and a button whose handler sets `page` is clicked, and the guard is declined
- **THEN** the field's write is made first and `q` keeps it, and `page` stays (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a click right after typing in a Lazy field writes as a click`, and `api: ...`)

#### Scenario: Typed text and a click's move at once
- **WHEN** a field writes `q`, a click sets `page` and the guard is declined
- **THEN** `q` stays in its signal and the address, and `page` is unchanged (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a write of a field and one of a click at once: declined, the field's stays`, and `api: ...`)

#### Scenario: Nothing is asked
- **WHEN** a draft is unsaved under a true guard and the visitor types into the box of a render key
- **THEN** no question and no `templstack:leave`, the address and the signal hold the text and the page stays (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a field's write asks nothing, fires no leave and keeps its value`, and `api: ...`)

#### Scenario: Characters typed across renders
- **WHEN** characters are typed into a box bound to `q` while the render for an earlier text is under way, the box in the layout, in the region with an id, without one, and under a layout that each render replaces
- **THEN** the page shows the render for the written address, the box holds the whole text with the caret and focus, the rest is written and rendered next, one history entry exists and nothing more is rendered (`browser/test/urlState.renderWriteLive.test.mjs`: `history, box id: characters typed across renders are neither lost nor moved`, and the boxes `layout`, `bare` and `frame`, under both drivers)

#### Scenario: A caret in the middle
- **WHEN** a character is typed in the middle of the text while a render is under way
- **THEN** the caret stays after it (`browser/test/urlState.renderWriteLive.test.mjs`: `history, box id: a caret in the middle of the text stays there`, and the other boxes, under both drivers)

#### Scenario: A followed key changed meanwhile
- **WHEN** a key the browser follows is set while the render is under way
- **THEN** it keeps its value and is written, and nothing is rendered for it (`browser/test/urlState.renderWriteLive.test.mjs`: `history: a followed key changed during the render keeps its value and is written`, and `api: ...`)

#### Scenario: A view's render
- **WHEN** `q` goes on to `abc` while the view's render of `q=a` is under way
- **THEN** the signal keeps `abc`, the page shows `a`, and `abc` is written and rendered next (`browser/test/urlState.renderWriteView.test.mjs`: `what ran ahead of a view's render stays and is rendered next`)

#### Scenario: Something that would be lost
- **WHEN** the part holds a changed field of a `State` that is not kept, one whose id repeats, a changed field the server renders with another value, one of a `State` seeded from the written key, edited editable text, a moved range, a typed textarea, a ticked checkbox or another choice in a field without a binding, a chosen file, or a true leave guard, and text is typed twice
- **THEN** the address changes, the page stays, nothing is asked and no document is loaded, the console says it once, and for the guard no page is requested (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a chosen file holds the render of a field's write back: the address alone changes, nothing is asked`, and the other cases and `api`)

#### Scenario: Entered while the page was asked for
- **WHEN** one of those is entered while the answer is on its way
- **THEN** the answer is dropped and the page stays under the written address (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a chosen file, entered while the page was asked for, drops the answer`, and the other cases and `api`)

#### Scenario: Fields nobody touched
- **WHEN** the part holds an untouched range, color field, sized and empty selects, a checkbox written checked and a hidden input
- **THEN** the page is rendered (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: fields nobody touched hold nothing back`, and `api: ...`)

#### Scenario: A field that cannot be told from another
- **WHEN** two boxes bound alike have no id and the visitor types into one
- **THEN** no page is requested, the box keeps the text and focus and the console says to give it an id (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a typed field nothing tells from another holds the render back`, and `api: ...`)

#### Scenario: Once nothing would be lost
- **WHEN** a chosen file held the render back, it is taken away, and then more is typed, the field loses the focus, its form is reset, a call ends, the page is clicked or the page is updated
- **THEN** the page is rendered for the written address (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: once nothing would be lost the next write the page is rendered`, `history: once nothing would be lost and the field loses the focus the page is rendered`, `history: once nothing would be lost and its form is reset the page is rendered`, `history: once nothing would be lost and a call ends the page is rendered`, `history: once nothing would be lost and the page is clicked the page is rendered`, `history: once nothing would be lost and the page is updated the page is rendered`, and `api: ...`)

#### Scenario: A guard that turns false
- **WHEN** the state a `ConfirmLeave` watches turns false with no event and no call
- **THEN** the page is rendered (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: once the leave guard is false the page is rendered`, and `api: ...`)

#### Scenario: Not asked again while the reason stands
- **WHEN** the answer showed that a changed field would be lost and the page is updated five times
- **THEN** no further request is made until the field is as it was (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a render held back by its answer is not asked for again while the reason stands`, and `api: ...`)

#### Scenario: A date in the making
- **WHEN** the focused date field of the part is half filled when the answer arrives
- **THEN** the page is not swapped until the date is whole, and then keeps the date and the focus (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a date in the making holds the render back until it is whole`, and `api: ...`)

#### Scenario: A date typed in Chrome
- **WHEN** a date is typed with real keys while a render is wanted
- **THEN** nothing is swapped while it is filled, and once whole the page is rendered with the focus and the date (`internal/browsercases` `TestDateTypedAcrossARender`, build tag `e2e`)

#### Scenario: A file in Chrome
- **WHEN** a file is chosen in the page and a letter typed into the box of the render key
- **THEN** the address changes, no page is requested, and the file and the focus stay (`internal/browsercases` `TestFileHoldsTheRenderBack`, build tag `e2e`)

#### Scenario: Editable content
- **WHEN** the `input` handler of editable content sets a render key beside a draft
- **THEN** the key and the address take the value, the draft stays, nothing is asked or requested, and development says that the address alone changed (`browser/test/urlState.renderWriteControls.test.mjs`: `history: what the input handler of editable content sets is typed text: held beside a draft, never asked`, and `api: ...`)

#### Scenario: What the render keeps or leaves
- **WHEN** a value is entered into a field inside an element kept with `Keep`, a field of a stored value or a field of the layout's `State`, and a render key is written
- **THEN** the page is rendered and the field holds the value (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: an element kept with Keep keeps what was entered and holds nothing back`, `history: a field of a stored value keeps what was entered and holds nothing back`, `history: a field of the layout's State keeps what was entered and holds nothing back`, and `api: ...`)

#### Scenario: A link while a render is held back
- **WHEN** a draft seeded from `q` holds the render of the typed `q=a` back, and a link to `/a?page=2`, or to `/a?page=2&q=a`, is followed
- **THEN** after the first the draft keeps its text, and after the second it starts again (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: after a render held back a link to /a?page=2 keeps a State of the text`, `history: after a render held back a link to /a?page=2&q=a starts a State of the text again`, and `api: ...`)

#### Scenario: Another visitor's page would lose it
- **WHEN** typed text renders the page, and while it is asked for a snapshot is edited, or a focused field without a binding is typed into, and the answer is another visitor's page
- **THEN** the page on screen stays with what was entered and no document is loaded (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: an edited snapshot, typed text: the page stays where another visitor's would lose it`, `history: the focused field without a binding, typed text: the page stays where another visitor's would lose it`, and `api: ...`)

#### Scenario: The same visitor's page keeps it
- **WHEN** the same is done and the answer is the same visitor's page
- **THEN** the page is rendered and the field holds what was entered (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: an edited snapshot, typed text: the same visitor's page is shown and keeps it`, `history: the focused field without a binding, typed text: the same visitor's page is shown and keeps it`, and `api: ...`)

### Requirement: A move is a navigation to the address with the written keys
Every write of a render key that is not typed text SHALL be a move: a navigation
to the address with the written keys, in the same history entry, without
scrolling. Until the next page is shown the key, the address, the entry's
snapshot record, what the page shows, its requests, leave guards, leave handlers
and other handlers SHALL keep the page's value, and the next page SHALL start
with its own. The code of the handler that wrote alone SHALL read the value it
set, until it returns or awaits. The keys one handler sets SHALL make one move,
and what it sets after an await SHALL join its own visitor's move while that
waits or is in flight, the page asked for again where it was asked for already. A
later move SHALL take the place of one under way, within the same leave. A write
SHALL make no move where the key has the value the page was rendered for, which
ends a move under way for that key, or where the move under way already goes to
that address.

A fragment link, another entry of the page, a link or history move that changes
followed URL state alone, and a navigation that replaces the page SHALL end a
move under way; a move written on a page being replaced is dropped with it, and
so is one written while a navigation is under way. In development mode the
console SHALL say once per page and reason that such a write of the visitor's was
dropped: `templstack: a write of "KEY" that an event of the visitor's made was
dropped: WHY`.

#### Scenario: The page until the next is shown
- **WHEN** a click sets `page`, a Save is clicked and the leave handlers run while the next page is asked for
- **THEN** they read the old value, the page shows it, and no effect of the page sees the new one (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: until the next page is shown the leave handlers, a Save and the page read the old value`, and `api: ...`)

#### Scenario: The handler's own read
- **WHEN** a handler sets two keys and reads them
- **THEN** it reads what it set, one request carries both keys, and the signals hold the page's values until it is shown (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a handler reads what it set, and the keys it sets make one move`, and `api: ...`)

#### Scenario: Another handler
- **WHEN** a handler sets the key and dispatches an event whose handler saves
- **THEN** the Save names the record on screen (`browser/test/urlState.renderWriteTried.test.mjs`: `history: another handler, run by an event the first dispatches, saves the record on screen`, and `api: ...`)

#### Scenario: Guards and leave handlers
- **WHEN** a handler sets the key and goes to another page, before or after `ui.Go`
- **THEN** the leave guard and the leave handler see the page's value, as does the next page (`browser/test/urlState.renderWriteTried.test.mjs`: `history: the guard and the leave handler of a record do not see a key its handler sets then goes elsewhere`, `history: the guard and the leave handler of a record do not see a key its handler sets after it went elsewhere`, and `api: ...`)

#### Scenario: The entry's record
- **WHEN** a handler sets the key and goes elsewhere with text typed and not yet written, and the visitor goes back
- **THEN** the entry's record and address are the first record's, and its snapshot shows (`browser/test/urlState.renderWriteTried.test.mjs`: `history: a handler that sets a key and goes elsewhere leaves its entry and record the first record's`, and `api: ...`)

#### Scenario: One handler after its call
- **WHEN** a handler sets `page`, calls a procedure and then sets `q`
- **THEN** one question, one `templstack:leave` and one page for both keys (`browser/test/urlState.renderWriteScript.test.mjs`: `history: what a handler sets after its call goes on with its move: one question, one leave, one page`, and `api: ...`)

#### Scenario: Asked for already
- **WHEN** the handler sets `q` after its await while the page is asked for
- **THEN** the request is aborted and the page asked for with both keys, with no second question (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a page asked for already is asked for again with what the handler sets then`, and `api: ...`)

#### Scenario: A later move
- **WHEN** a move is under way and the same write and then another are made
- **THEN** the same one asks nothing more, the other aborts the first, with one question and one leave (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a move takes the place of the one under way: one question, one leave`, and `api: ...`)

#### Scenario: Back to the page on screen
- **WHEN** the key is set back while its move is under way
- **THEN** the request is aborted, the page stays and no pending mark is left (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a move back to the page on screen ends the one under way`, and `api: ...`)

#### Scenario: The rendered value
- **WHEN** the key is set to the value the page was rendered for
- **THEN** nothing is asked or requested (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a write of the value the page was rendered for is nothing`, and `api: ...`)

#### Scenario: A navigation meanwhile
- **WHEN** a link to another page is followed while a move's request is open
- **THEN** the link's page is shown at its address and nothing more is requested (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a navigation meanwhile ends a click's write`, and `api: ...`)

#### Scenario: A write as a navigation starts
- **WHEN** a key is set and a link is followed at once
- **THEN** only the link's page is requested (`browser/test/urlState.renderWrite.test.mjs`: `history: a write made as a navigation starts asks for no render`, and `api: ...`)

#### Scenario: Another entry during a move
- **WHEN** a fragment link is followed, or the application pushes an entry, while a move is under way
- **THEN** the request is aborted, the new entry keeps its address and the page stays with no pending mark (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a fragment link during a move ends it: the new entry keeps its address`, `history: an entry of the application during a move ends it: the new entry keeps its address`, and `api: ...`); in Chrome for a fragment link (`internal/browsercases` `TestFragmentLinkDuringAMove`, build tag `e2e`)

#### Scenario: Typed while a move is under way
- **WHEN** text is typed into the box of another render key while a move is under way
- **THEN** the address waits, the move's page keeps the text, and it is written and rendered next (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: what is typed while a move is under way stays, and is rendered next`, and `api: ...`)

#### Scenario: A write that a navigation drops
- **WHEN** a click sets the key twice while a navigation to another page is under way, or right before that page is shown
- **THEN** no move is made, the other page is shown at its address, and the console says once `templstack: a write of "page" that an event of the visitor's made was dropped:` with `a navigation is under way` or `another page was shown before` (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a write made while a navigation is under way makes no move and says so once`, `history: a write made right before the next page is shown makes no move and says so once`, and `api: ...`)

#### Scenario: A link of a followed key during a move
- **WHEN** a link that changes the followed key `tab` alone is followed while a move's request is open
- **THEN** the request is aborted, the link's address shows with the page's record, the draft stays, one history entry is added and no pending mark is left (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a link that changes a followed key alone ends the move under way`, and `api: ...`)

### Requirement: A move is the visitor's or a script's
A move SHALL be the visitor's when it is written while a handler of a visitor's
act runs: a trusted click, double, auxiliary or context click, key, pointer,
mouse or touch press or release, `beforeinput`, `input`, `change` or drop; for
`submit`, `reset`, `toggle`, `beforetoggle` and the clipboard events only with
user activation or inside the handler of another such event. The visitor's move
SHALL ask the leave guard as a link does, the layouts' guards once the answer
shows that the layouts are replaced, run `templstack:leave` and the leave
handlers once, and discard what a link discards. Declined, or with no answer,
the key, the address and the controls SHALL be unchanged; a plain `State` the
handler set stays set.

Any other move SHALL be a script's: a timer's, an effect's, a delayed handler's
(but of a control's `input` or `change`), code after an await outside the rule
for one handler's writes, an event a script dispatched, a focus, a blur or a scroll. It
SHALL never ask and never discard: it is made only where nothing entered would
be lost, the page's leave handlers running before it is shown, else dropped.
Where its page is another visitor's (requirement "What a render after a write
keeps"), what no address or storage holds counts as lost, what a link to the
same page would have kept included. It
SHALL be dropped too while a visitor's move is under way, and SHALL never join
the visitor's move or a choice being made. In development mode the console SHALL
say once per page, key and reason: `templstack: a write of "KEY" that no event of
the visitor's made was dropped: WHY`.

#### Scenario: Accepted
- **WHEN** a draft is unsaved under a true leave guard, a click's handler sets `page` and the question is accepted
- **THEN** the guard was asked once, the page of `page=2` shows with an empty draft under the same id, history holds no new entry and `templstack:leave` fired with that address (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a click's write asks the leave guard; accepted, the next record is shown without the draft`, and `api: ...`)

#### Scenario: Declined
- **WHEN** the question is declined
- **THEN** the address, the signal and the page are those of before, the draft stays, nothing is requested, and the next click asks again (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: declined, a click's write leaves the key, the address and the page as they are`, and `api: ...`)

#### Scenario: No guard
- **WHEN** no guard is true and a click sets `page`
- **THEN** the next record is shown and the draft goes (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: without a guard a click's write renders as a link does: the draft goes, no other record shows it`, and `api: ...`)

#### Scenario: A layout's guard
- **WHEN** a move's answer replaces the layouts, a layout's guard is true and the question is declined
- **THEN** the address and the signal are unchanged and the page stays (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: the layouts' guard is asked once the answer replaces them; declined, the page stays`, and `api: ...`)

#### Scenario: Saving the record on screen
- **WHEN** a record page with an unsaved draft has a Next button that sets the record's key, the question is accepted, declined, or not asked for want of a guard, and Save is clicked meanwhile and after
- **THEN** until the next page is shown Save and the leave handler write the record on screen, no history entry is added, and after it Save writes the record the page shows (`internal/browsercases` `TestNextRecordWithADraft`, build tag `e2e`)

#### Scenario: A button that sets the text typed
- **WHEN** typed text is written and held back under a true guard and a button sets the same value
- **THEN** the guard is asked: accepted, the page of that text is shown without the draft; declined, everything stays (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a button that sets the text typed and not rendered asks and renders it`, `history: a button that sets the text typed and not rendered asks; declined, all stays`, and `api: ...`); in Chrome (`internal/browsercases` `TestGoToTheTextTyped`, build tag `e2e`)

#### Scenario: A timer under a guard
- **WHEN** a timer sets the key every second while a guard is true
- **THEN** nothing is asked, requested or left, the console says once that the write was dropped, and then the brake stops it (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a timer that writes a key under a true guard never asks: dropped, said once, then stopped by the brake`, and `api: ...`)

#### Scenario: A timer beside a draft
- **WHEN** a timer sets the key while a draft is unsaved, without a guard, and again after the draft is emptied
- **THEN** the first is dropped, the second is made and runs the leave handlers (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a timer's write is dropped for a draft without a guard, and made once it is gone`, and `api: ...`); in Chrome with and without a guard (`internal/browsercases` `TestTimerBesideADraft`, build tag `e2e`)

#### Scenario: Leave work before the fetch
- **WHEN** a script's move is made on a page with leave work before the fetch
- **THEN** the work runs and the page is asked for again after it (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a timer's move runs the leave work before the page it shows is fetched`, and `api: ...`)

#### Scenario: An effect of the key
- **WHEN** an effect sets the key it reads, on a page where the move is dropped
- **THEN** it runs once, asks nothing and logs no error (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: an effect that writes the key it reads asks nothing and does not loop on a dropped move`, and `api: ...`)

#### Scenario: Delayed and awaited
- **WHEN** a debounced click handler sets the key, or a handler sets it after an await with no move before
- **THEN** no guard is asked and the write is a script's (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: what a delayed handler of a click writes is no visitor's`, `history: what a handler writes after an await is no visitor's`, and `api: ...`)

#### Scenario: A script's write during the visitor's move
- **WHEN** a key is set by no event while a click's move is under way
- **THEN** it is dropped and said, and the click's page is shown (`browser/test/urlState.renderWriteScript.test.mjs`: `history: another write during the visitor's move is dropped and says so`, and `api: ...`)

#### Scenario: A timer in a click's task
- **WHEN** a key is set by no event right after a click, before its move starts
- **THEN** the click's move asks and is made alone (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a timer's write in the task of a click is not the click's`, and `api: ...`)

#### Scenario: Events a script can fire
- **WHEN** the handler of `submit`, `reset`, `toggle` or `beforetoggle` sets the key with no user activation, with one, and inside another visitor event's handler
- **THEN** the first is a script's, the others the visitor's, asked (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a submit without an act of the visitor's is a script's`, `history: a submit after one, or while the handler of one runs, is the visitor's`, and `api: ...`), and the same for the other events

#### Scenario: Clipboard events
- **WHEN** the handler of `copy`, `cut` or `paste` sets the key with no user activation, with one, and inside another visitor event's handler
- **THEN** the first is a script's, the others the visitor's, asked (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a copy without an act of the visitor's is a script's`, `history: a copy after one, or while the handler of one runs, is the visitor's`, the same for `cut` and `paste`, and `api: ...`)

#### Scenario: A focus, a blur or a scroll
- **WHEN** the handler of `focus`, `blur` or `scroll` sets the key while the user activation is active
- **THEN** it is a script's: no guard is asked, and beside the draft the write is dropped and said once in development (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a focus is a script's, also after an act of the visitor's`, `history: a blur is a script's, also after an act of the visitor's`, `history: a scroll is a script's, also after an act of the visitor's`, and `api: ...`)

#### Scenario: A script's move answered with another visitor's page
- **WHEN** a script's move is under way, a focused field without a binding is typed into and the answer is another visitor's page
- **THEN** the page on screen stays with the text and no document is loaded (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: the focused field without a binding, a script's move: the page stays where another visitor's would lose it`, and `api: ...`)

#### Scenario: A script's move answered with the same visitor's page
- **WHEN** the same is done and the answer is the same visitor's page
- **THEN** the page is shown and the field holds the text (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: the focused field without a binding, a script's move: the same visitor's page is shown and keeps it`, and `api: ...`)

### Requirement: A control that is picked from moves when its choice is made
A select, a checkbox, a radio button, a range, a color, a date or time field
(`date`, `time`, `datetime-local`, `month`, `week`) and a number box SHALL write
a render key as that control's move, made once, at its `change`: a range or a
color not on each `input`; a number box at its blur, Enter or a spinner step; a
date or time typed with keys on Enter or when the focus moves within the page,
not when the window loses it; a picked one at once. A value the field's type
does not take (`validity.badInput`) SHALL move nowhere, the control keeping it,
and so SHALL an emptied number box. What a handler of the control's `input` or
`change` sets, delayed or not, SHALL be that control's move, the visitor's, with
the last value set, made at that change and never before. A handler of its
`input` that still waits (`Debounce`, `Throttle`) SHALL run as the choice is made
(at the control's `change`; for a date or a time typed with keys on Enter or when
it is left), so the move is made then with the value the handler sets, never
later, and what the visitor enters next is not discarded by a late move. A
select, a checkbox, a radio button and a step of a number box's arrows fire
`change` with each `input`, so a `Debounce` on their `on.Input` delays nothing. A
delayed handler of the control's `change` begins to wait only as that `change`
is told: it SHALL run once that event is over, not after its delay, so its move
too is made as the choice is made. As the move starts, the control SHALL show
the page's choice again, and the new one with the new page, so a declined or
dropped move leaves it put back.

Until the choice is made no key, address, effect or Save SHALL know it; a
script's write meanwhile is judged alone, and the choice being made holds back
the render of typed text and drops a script's move. A field bound to a key the
browser follows, or to a `State`, writes as it did.

#### Scenario: A select beside a draft
- **WHEN** a select, bound or with a handler, is chosen from beside an unsaved draft and the question is declined, twice
- **THEN** the guard is asked each time and the key, the page and the select are as before (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a select bound beside a draft asks the guard; declined, it shows the page's value again`, `history: a select with a handler beside a draft asks the guard; declined, it shows the page's value again`, and `api: ...`)

#### Scenario: A select accepted
- **WHEN** the question is accepted
- **THEN** the page of the choice is shown with a draft of its own (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a select bound renders the page of its choice`, `history: a select with a handler renders the page of its choice`, and `api: ...`)

#### Scenario: A select in Chrome
- **WHEN** a select bound to a render key gets another choice by the keyboard, beside a draft declined and accepted, and on a page without one
- **THEN** declined nothing is requested and the select shows the page's value; accepted the page of the choice is shown with the select in focus (`internal/browsercases` `TestSelectBesideADraft`, `TestSelectWritesARenderKey`, build tag `e2e`)

#### Scenario: Other controls declined
- **WHEN** the `change` handler of a checkbox, radio button, range, color, date, time or week field sets the key and the question is declined
- **THEN** the control shows what it showed and the page stays (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a checkbox whose handler sets a key moves, and goes back when declined`, and `api: ...`), and the other types

#### Scenario: A range dragged
- **WHEN** a range is dragged over several values and let go
- **THEN** nothing is asked while dragged and one move carries the last value (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a range being dragged moves once, as it is let go`, and `api: ...`)

#### Scenario: A number box typed
- **WHEN** a record's number is typed into a bound number box, or one with an `on.Input` handler (debounced or throttled too), beside a draft
- **THEN** while typed no key, request, question or autosave names it and Save keeps the record; at `change` one move of the visitor's; declined the box shows the page's number; emptied it moves nowhere (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a number box bound beside a draft writes nothing while it is typed in: Save and the autosave keep their record`, `history: a number box bound moves once, at its change, as the visitor's`, `history: declined, a number box bound shows the page's number again`, `history: a number box bound, emptied again, moves nowhere`, and `api: ...`), and the other kinds of box

#### Scenario: A number box in Chrome
- **WHEN** a number is typed with real keys and ended with Enter or Tab, or Save is clicked right after the digits
- **THEN** nothing happens before the end, the move is asked once, and Save after a declined one writes the record on screen (`internal/browsercases` `TestNumberOfARecordTyped`, `TestSaveAfterANumberTyped`, build tag `e2e`)

#### Scenario: Left before a delayed handler
- **WHEN** a number box whose `on.Input` handler is debounced or throttled by 2 s gets its `change` before the handler ran, and text is then typed into the draft
- **THEN** one move of the visitor's is made at the `change` with the last number, and 5 s later nothing more was asked or requested and the draft holds the text (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a number box left before its debounced handler ran moves once, at its change, with the last number; what is typed next stays`, `history: a number box left before its throttled handler ran moves once, at its change, with the last number; what is typed next stays`, and `api: ...`)

#### Scenario: A delayed handler of the change itself
- **WHEN** a number box whose `on.Change` handler is debounced by 2 s is left, and text is then typed into the draft
- **THEN** the handler runs once the event is over: one move of the visitor's is made then with the number, and 5 s later nothing more was asked or requested and the draft holds the text (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a number box whose debounced on.Change handler sets the key moves as it is left; what is typed next stays`, and under `api`)

#### Scenario: A date's delayed handler
- **WHEN** a date whose `on.Input` handler is debounced is typed with keys, `change` firing at each digit of the year, and then left
- **THEN** the handler has not run while the date had the focus, and runs once as it is left, with the whole date, in one move of the visitor's (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a date typed with keys runs its debounced handler once, as it is left`, and `api: ...`)

#### Scenario: A followed key
- **WHEN** a number box is bound to a key the browser follows
- **THEN** it writes at each digit (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a number box bound to a key the browser follows writes at each digit`, and `api: ...`)

#### Scenario: Typed text waits for the number
- **WHEN** text of another render key is typed and then digits into a number box
- **THEN** the text's address is written and nothing requested until the number's `change`, which renders both (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a render of typed text waits for the number being typed`, and `api: ...`)

#### Scenario: A date typed with keys
- **WHEN** a date is typed part by part, `change` firing at each digit of the year, and ended by leaving the field or with Enter, accepted or declined
- **THEN** one move is made at the end, and declined the field shows the page's date (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a date bound typed with keys moves once, when it is left`, `history: a date bound typed with keys moves once, with Enter`, `history: a date bound typed with keys, declined, shows the page's date again`, and `api: ...`), and with a handler; in Chrome (`internal/browsercases` `TestDateOfARecordTyped`, build tag `e2e`)

#### Scenario: A date that is not whole
- **WHEN** the window loses the focus while a date is half typed, or a part is deleted and the field left
- **THEN** nothing moves, and the field keeps what it shows (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a date bound half typed as the window loses the focus moves nowhere until it is left`, `history: a date bound with a part deleted moves nowhere: it is no date`, and `api: ...`), and with a handler; in Chrome (`internal/browsercases` `TestDateNotWhole`, build tag `e2e`)

#### Scenario: A date picked
- **WHEN** a date is picked from the popup
- **THEN** it moves at once (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a date bound picked from the popup moves at once`, and `api: ...`), and with a handler

#### Scenario: A script during a choice
- **WHEN** a timer sets a key while a range is dragged, and after a drag that returned to its start
- **THEN** it neither ends the drag nor asks, and is judged as a script's (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a timer's write while a range is dragged neither ends the drag nor asks`, `history: after a drag that returned to its start a timer's write is a script's`, and `api: ...`)

#### Scenario: Two quick steps of a select
- **WHEN** ArrowDown is pressed twice on a closed select before the first page is shown
- **THEN** one page is asked for, for the first step (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: two quick steps of a closed select are one`, and `api: ...`)

#### Scenario: The other fields of a date or a time
- **WHEN** a `datetime-local`, `month`, `week` or `time` field bound to a render key is typed with keys and ended by leaving it within the page or with Enter, or is picked from the popup
- **THEN** typed, nothing is asked until the end, also when the window loses the focus, and one move is made then; picked, it moves at once (`browser/test/urlState.renderWriteControls.test.mjs`: `history: a datetime-local typed with keys moves once, when the focus leaves it within the page`, `history: a datetime-local typed with keys moves once, with Enter`, `history: a datetime-local picked from the popup moves at once`, the same for `month`, `week` and `time`, and `api: ...`)

#### Scenario: A number box's arrows
- **WHEN** the arrows of a bound number box are stepped twice
- **THEN** each step is one move of the visitor's, asked and shown (`browser/test/urlState.renderWriteControls.test.mjs`: `history: each step of a number box's arrows is one move`, and `api: ...`)

#### Scenario: A checkbox or a radio button bound
- **WHEN** a checkbox or a radio button bound to a render key is pressed, the browser telling `click`, `input` and `change`, and the question is accepted, or declined twice
- **THEN** accepted, one move is made and the page of the choice is shown; declined, the key, the address and the page stay, the control shows the page's choice again and the next press asks again (`browser/test/urlState.renderWriteControls.test.mjs`: `history: a checkbox bound to a render key moves once, at its change`, `history: declined, a checkbox bound to a render key shows the page's choice again`, `history: a radio button bound to a render key moves once, at its change`, `history: declined, a radio button bound to a render key shows the page's choice again`, and `api: ...`)

### Requirement: What a render after a write keeps
A render after a write SHALL keep, in a page that takes what was entered (last
paragraph), what a link that changes the key keeps: URL
state, what was typed into it since included, stored values, the `State`s that
navigation keeps with the fields bound to them, and the open dialogs and
popovers; it SHALL keep the scroll. No field value SHALL be carried by `id`. A focused field bound with `Lazy` or
`Debounce` that the render replaces SHALL make its waiting write first.

The focused field SHALL be found again by its `id`; else by what it is bound to,
a key of URL state or a signal of one identity; else by its `name` in its form;
else by the handlers its template gives it; each only where it is the one field
of its kind (tag, type, a radio button's value) that answers, before and after.
It SHALL keep its selection, and a bound number field the text it showed while
its signal has the value it had; a number or email field, which tells no caret,
gets it at its end. After typed text, and after a script's move, a field without
a binding that has the focus and was edited, or that wrote the key, SHALL keep
its text.

A move SHALL restore no snapshot: the next page starts from what it renders, and
the entry's record becomes that page's. After typed text a snapshot SHALL be
kept only where the next page renders it with the value this page was rendered
with; otherwise one that was not edited takes the new value, and an edited one
SHALL hold the render back unless the next page renders it with exactly the value
entered. A refresh of the page (`cx.RefreshPage`, `ui.RefreshPage`) SHALL keep
its own rules: it carries fields by `id`, finds the focus by `id` alone and waits
for nothing that the render after a write waits for.

A page takes what was entered on the page it replaces by the rule of a refresh
(capability `client-navigation`, "What a refresh keeps"): the arriving page of
the visitor tag the page replaced is of by now, or the page replaced still no
one's; `?` is a visitor of its
own, and a page whose tag cannot be read takes nothing. From a page that holds
another visitor's content (capability `browser-runtime`, "A page with another
visitor's content sends no act") no page takes anything: it counts as another
visitor's. Everything above is for
such a page. A render into any other page, another visitor's, SHALL keep the
address, which holds the written key, and the scroll position alone, and SHALL
show what the server renders for the address, with stored values as the storage
holds them. It SHALL NOT keep what was typed since the write, a value of URL
state that the address does not hold, the text of a field that is not bound, an
edited snapshot, an open dialog or popover, or the focus; no waiting write of a
field is made for it, and a move written on the page left and not yet started is
dropped with that page. Where such a page would lose something entered that no
address or storage holds (requirement "Typed text is rendered behind the field it
was typed into"), a render of typed text and a script's move SHALL leave the page
on screen; a visitor's move SHALL show the page and discard it.

#### Scenario: A number typed across a render
- **WHEN** the visitor types `1.0`, `1.00`, nothing or `007` into a number field while a render is under way, and in Chrome also `1.` and `-`
- **THEN** the field shows that text after the render, with the focus, and the next key goes at its end (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a float typed as "1.0" during a render shows that text after it` and the other texts of both types and drivers; `internal/browsercases` `TestNumberTypedAcrossARender`, build tag `e2e`)

#### Scenario: The caret of a new number field
- **WHEN** a focused number field is replaced by a new one and the next key is typed
- **THEN** the character lands at the end (`examples/page_modes` `TestCaretOfAReplacedNumberField`, build tag `e2e`)

#### Scenario: The focus without an id
- **WHEN** the focused field has no id and is bound to a signal, or has a name that is the only one in its form
- **THEN** the new field has the focus (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a field without an id gets the focus back by what it is bound to`, `history: a field without an id gets the focus back by its name in its form`, and `api: ...`)

#### Scenario: A kept State's field
- **WHEN** the visitor typed into a field without an id of a `State` that is kept, while the render was under way
- **THEN** the render is made and the field holds the text (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a kept State's field without an id keeps its value and holds nothing back`, and `api: ...`)

#### Scenario: A search box found by its handlers
- **WHEN** a box without a binding, an id or a name, whose handler sets the key, is typed into while its render is under way, beside a kept draft
- **THEN** the new box holds the whole text with the focus and caret, the draft stays, and the rest is rendered next (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a search box whose on.Input handler sets the key renders the page and keeps its text`, and `api: ...`)

#### Scenario: A refresh is as it was
- **WHEN** a field without an id has the focus and a composition is under way, and `ui.RefreshPage()` runs
- **THEN** the refresh does not wait and the focus does not move to the new field (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a refresh waits for no composition and finds the focus by id alone`, and `api: ...`)

#### Scenario: A search box in Chrome
- **WHEN** a visitor types into a box without a binding, an id or a name, whose `on.Input` handler sets the key, beside another edited field
- **THEN** the page is rendered as they type, the box keeps its text, focus and caret, and the other field its text (`internal/browsercases` `TestSearchBoxWithAHandler`, build tag `e2e`)

#### Scenario: A move and a snapshot
- **WHEN** a move of the visitor's or a script's changes the record of a page whose snapshot is seeded from it
- **THEN** the next record's body shows, and Save writes it (`browser/test/urlState.renderWriteSnapshot.test.mjs`: `history: the visitor's move shows the next record's body, which Save then writes`, `history: a script's move shows the next record's body, which Save then writes`, and `api: ...`)

#### Scenario: An edited snapshot and a move
- **WHEN** the body was edited and a click sets the key, accepted or declined
- **THEN** accepted, the edit is discarded as by a link; declined, it stays with its record (`browser/test/urlState.renderWriteSnapshot.test.mjs`: `history: the visitor's move discards an edited body, as a link; asked where a guard is true`, `history: declined, the edited body stays with its record`, and `api: ...`)

#### Scenario: An edited snapshot and a script
- **WHEN** the body is edited before a timer sets the key, or while its page is asked for
- **THEN** the move is dropped, said in development, and the edit stays (`browser/test/urlState.renderWriteSnapshot.test.mjs`: `history: a script's move is dropped for an edited body, and says so`, `history: a body edited while a script's move is on its way drops the move`, and `api: ...`)

#### Scenario: The entry's record after a move
- **WHEN** a record is edited, left and come back to, then moved, left and come back to, and moved back
- **THEN** the record is that of the page shown, never of the one the entry had (`browser/test/urlState.renderWriteSnapshot.test.mjs`: `history: after a move the entry's record is the next page's, also back over it and over an older one`, and `api: ...`)

#### Scenario: Typed text and a snapshot
- **WHEN** typed text renders a page that renders the snapshot with the same value, and with another one, unedited, edited, and edited as the next page has it
- **THEN** the first keeps the edit; unedited takes the new value; edited holds the render back until it is as it was; an edit the next page renders holds nothing back (`browser/test/urlState.renderWriteSnapshot.test.mjs`: `history: typed text keeps an edited body of the same record`, `history: typed text that names another body shows that body where it was not edited`, `history: typed text that names another body is held back by an edited one`, `history: an edited body the next page renders, saved meanwhile, holds nothing back`, and `api: ...`)

#### Scenario: A view's snapshot
- **WHEN** typed text renders a page by its view, whose snapshot is seeded with another value or the same one
- **THEN** the same rules hold (`browser/test/urlState.renderWriteView.test.mjs`: `a snapshot of a view rendered with another value, takes it when not edited`, `a snapshot of a view rendered with another value, holds the render back when edited`, `a snapshot of a view rendered with the same value, stays when edited`)

#### Scenario: A snapshot field kept
- **WHEN** a field bound to a snapshot the next page renders alike holds typed text and another key is typed
- **THEN** the new field holds it (`browser/test/urlState.renderWriteLive.test.mjs`: `history: a snapshot of the page keeps its value`, and `api: ...`)

#### Scenario: Snapshots in Chrome
- **WHEN** a page with a snapshot seeded per record is moved by a button, edited or not, typed into, and ticked by a timer
- **THEN** Next shows the next body, typed text keeps the edited one, and the timer is dropped (`internal/browsercases` `TestSnapshotOfEachRecord`, build tag `e2e`)

#### Scenario: Digits waiting in a Lazy box
- **WHEN** digits are typed into a `Lazy` number box while the next record is on its way, or before a refresh
- **THEN** the next record's box shows its own number and no key gets the digits (`browser/test/urlState.renderWriteTried.test.mjs`: `history: a number typed into a Lazy box while the next record is on its way is not that record's`, `history: a refresh while digits wait in a Lazy box carries them into no key`, and `api: ...`)

#### Scenario: A Lazy box of the layout
- **WHEN** a move is under way and digits are typed into a `Lazy` number box of the layout
- **THEN** the box stays with them and its `change` is a move of its own (`browser/test/urlState.renderWriteTried.test.mjs`: `history: a Lazy number box of the layout stays, with what is typed, whose change is a move of its own`, and `api: ...`)

#### Scenario: A focused Lazy field
- **WHEN** a focused `Lazy` field bound to `q` holds typed text and the render of another key replaces it
- **THEN** it writes first: `q` has the text, the new field holds it with the focus, and `q` is written and rendered next (`browser/test/urlState.renderWriteControls.test.mjs`: `history: a focused Lazy field makes its write before another key's render takes it away`, and `api: ...`)

#### Scenario: Dialogs, popovers and the scroll
- **WHEN** a dialog is open, a popover shown and the page scrolled, and typed text or a move renders the page
- **THEN** the new dialog is modal, the popover shown and the scroll as it was (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: an open dialog, a shown popover and the scroll are kept over the render of typed text`, `history: an open dialog, a shown popover and the scroll are kept over the render of a move`, and `api: ...`)

#### Scenario: The same visitor's page
- **WHEN** typed text renders the page, more is typed, another URL key is set, a dialog and a popover are opened while it is asked for, and the answer is of the same visitor tag, of no tag on both sides, or of a visitor where the page replaced named none
- **THEN** both keys keep their newer values, the dialog and the popover are open, the box has the focus and the scroll is kept (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: typed text, from a page of alice to one of alice: what ran ahead, is open and focused stays`, `history: typed text, from a page of null to one of null: what ran ahead, is open and focused stays`, `history: typed text, from a page of null to one of alice: what ran ahead, is open and focused stays`, and `api: ...`)

#### Scenario: Another visitor's page
- **WHEN** the same is done and the answer is of another visitor's tag, or names no visitor after one that did
- **THEN** the page shows the written address, the box holds the written text, the other key its rendered value, no dialog or popover is open, the box has no focus, the scroll is kept and nothing typed since is written later (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: typed text, from a page of alice to one of bob: what ran ahead, is open and focused goes`, `history: typed text, from a page of alice to one of null: what ran ahead, is open and focused goes`, and `api: ...`)

#### Scenario: A field without a binding that wrote the key
- **WHEN** a search box without a binding, whose handler sets the key, is typed into again while its render is under way and the answer is another visitor's page
- **THEN** the new box holds what the server renders, without the focus (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: a search box without a binding shows what another visitor's page renders`, and `api: ...`)

#### Scenario: A Lazy box and another visitor's page
- **WHEN** a move is under way, text is typed into a `Lazy` box of another render key and the answer is another visitor's page
- **THEN** the box and its key show what the server renders and no address gets the text (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: what a Lazy box holds back is written into no address of another visitor's page`, and `api: ...`)

#### Scenario: A visitor's move shown as another visitor's page
- **WHEN** a visitor's move is under way, a dialog and a popover are opened and text is typed, and the answer is another visitor's page
- **THEN** the page is shown with none of it, the scroll kept, and nothing more is requested (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: a visitor's move shown as another visitor's page takes nothing along`, and `api: ...`)

#### Scenario: A move written as the page is shown
- **WHEN** a key is set as the answer of typed text is parsed, the answer being of the same visitor, or of another
- **THEN** for the same visitor the move is made, and for another it is dropped with the page it was written on (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: a move written as a page of alice is shown is made`, `history: a move written as a page of bob is shown is dropped`, and `api: ...`)

#### Scenario: The visitor the page is of by now
- **WHEN** typed text renders a page that took a tag from an answer: one of no one, now alice's, into alice's or bob's page, or alice's with a renewed session into hers
- **THEN** only a page of the tag it sends by then takes it (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: typed text, from a page of null, by now of alice, to one of alice: what ran ahead, is open and focused stays`, `history: typed text, from a page of null, by now of alice, to one of bob: what ran ahead, is open and focused goes`, `history: typed text, from a page of alice, by now of alice2, to one of alice2: what ran ahead, is open and focused stays`, and `api: ...`)

### Requirement: A render waits for what is under way in the part it replaces
A render after a write SHALL wait, without a limit of its own, while the part of
the page it replaces has a procedure call or a form's submission under way, and
while in that part an input method composes text (until 2 s without an event of
it), a primary pointer is held down, or the focused number field shows
what is not whole, one its type does not take or ending in a decimal point (until
the next input, the loss of the focus, or 2 s without input). A pointer is held from the
`pointerdown` of a primary pointer with the main button, without Ctrl, until
that press ends: at its pointer's `pointerup` (for a finger or a pen at the
click after it, not one a script dispatches, or 350 ms later without one) or
`pointercancel`, at a
`contextmenu`, as the window loses the focus, at an `input` or `change` of the
pressed element itself, as a key other than a modifier alone (Shift, Control,
Alt, AltGraph, Meta) goes down anywhere in the document, a key's repeats not
counted, as its pointer moves with no button down, or at the next primary `pointerdown`; the `input` or
`change` of another element SHALL NOT end it, and a key or a move SHALL NOT end
the wait for the click of a finger or a pen. Here a press holds the render only
when the replaced part contains the pressed element. A press SHALL hold nothing 10 s
after it began, nor once its pressed element has left the page. After a release
the render SHALL come after the handlers the click runs, and a call they make
SHALL be waited for in its turn. What is under way
outside that part SHALL hold back nothing. An answer that arrives meanwhile SHALL
be kept and shown when the work ends, unless the address it was asked for is no
longer the one wanted. In development mode the console SHALL name once per page
a call or submission waited for longer than 2 s.

#### Scenario: A call of the page
- **WHEN** a button of the page calls a procedure while the page is asked for
- **THEN** the call is not aborted, the page is not swapped under it, and the answer is shown when it ends, with no second request (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a call made while the page is asked for is not aborted: the answer is kept and shown after it`, and `api: ...`)

#### Scenario: A newer write while an answer waits
- **WHEN** the key is written again while the answer waits for the call
- **THEN** the kept answer is dropped and the newest address is asked for once, after the call (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a newer write drops an answer that waits for a call, and is asked for once after it`, and `api: ...`)

#### Scenario: A page that polls
- **WHEN** a call each second meets every answer, over seven writes
- **THEN** each write is rendered once and no brake stops the page (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a page that polls is rendered, once per write, and trips no brake`, and `api: ...`)

#### Scenario: A long call
- **WHEN** in development a render waits longer than 2 s for a call
- **THEN** the console names it (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: development mode names a call the render waits for long`, and `api: ...`)

#### Scenario: A call of the layout
- **WHEN** a button of the layout calls a procedure while the page is asked for
- **THEN** the page is rendered and the call goes on (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a call of the layout holds back no render of the page`, and `api: ...`)

#### Scenario: Save while the render is on its way
- **WHEN** Save is clicked while the render of a typed filter is under way
- **THEN** it saves once, its answer is shown with no error, and then the filter's page (`internal/browsercases` `TestCallDuringARender`, build tag `e2e`)

#### Scenario: A composition
- **WHEN** a composition starts in the page before the answer, ends or stays 2 s without an event, and one starts in the layout
- **THEN** the render waits for the first two and not for the layout's (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a composition in the page is waited for, for two seconds without an event; one in the layout is not`, and `api: ...`)

#### Scenario: A pointer held
- **WHEN** a pointer is held on a button of the page when the answer arrives
- **THEN** the page is swapped only once it is let go (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a pointer held on the page is waited for, so its click is not lost`, and `api: ...`)

#### Scenario: Another field's change while a pointer is held
- **WHEN** a pointer is held on a button of the page and another field tells its `change`
- **THEN** the page is swapped only once the pointer is let go (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: another field's change does not end the wait for a pointer`, and `api: ...`)

#### Scenario: The click of the release
- **WHEN** the pointer is let go and its click, in the same task, calls a procedure
- **THEN** the page is not swapped before the click, the call is not aborted and the page is swapped after it ends (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: the answer comes after the click of the release, not in a microtask of it`, and `api: ...`)

#### Scenario: A number not yet one
- **WHEN** a focused number field ends in a decimal point, typed or uncovered by a deletion, or holds text its type does not take
- **THEN** the render waits for the next input (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a decimal point typed is waited for until the next input`, `history: a decimal point uncovered by a deletion is waited for until the next input`, `history: text a number field does not take yet is waited for until the next input`, and `api: ...`)

#### Scenario: A pointer never let go
- **WHEN** a pointer is pressed on a button of the page and its release is never told
- **THEN** the answer is shown after 10 s and not before, with no second request (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a pointer never let go is waited for ten seconds`, and `api: ...`)

#### Scenario: A form in submission
- **WHEN** a render key is written while a form of the page is being submitted, or the form is submitted while the page is asked for
- **THEN** the submission is not aborted and the page is not swapped under it; when it ends the page is asked for, or the answer already there is shown (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a render waits for a form's submission, then asks for the page`, `history: a form submitted while the page is asked for is not aborted: the answer is shown after it`, and `api: ...`)

#### Scenario: A key or a move without a button ends the press
- **WHEN** a key that is no modifier goes down, or the pressed pointer moves with no button down, while a press is held
- **THEN** the press is over and holds nothing more (`browser` `press.test.mjs`, "the key Tab ends a press, after the timers its handlers set", "a move of the pressed pointer without a button ends the press at once: its release was not told")

### Requirement: A render shows only the written address
A render SHALL never show an answer for another address than the last one
written or moved to. A render of typed text SHALL be aborted when the written
address changes, and a move SHALL be aborted by a later one; a navigation and a
load of a document SHALL supersede either. A refresh of the page
(`ui.RefreshPage`) SHALL supersede the render of typed text; during a visitor's
move it does nothing, the move's page being fresh. A write made while a
navigation is under way, or as one starts, SHALL ask for no render of its own; a
page that stays when the navigation ends SHALL then be rendered for typed text.

A redirect answer to another address of the same page (the same origin and path)
SHALL be rendered in its place, what was typed meanwhile kept, with no history
entry. A redirect answer to another page, and one more redirect in a row than a
navigation follows, SHALL be a navigation that replaces the entry, within the
same leave and with no further question, followed by the rule for an answer that
cannot be shown in place (requirement "A render after a write that fails").

#### Scenario: A newer write
- **WHEN** a render for `q=a` is under way and `q` is set to `ab`
- **THEN** the first request is aborted, the page shows `ab`, one event fires and no document is loaded at the limit (`browser/test/urlState.renderWrite.test.mjs`: `history: a newer write stops the render under way and asks for its own`, and `api: ...`)

#### Scenario: Every order of writes and answers
- **WHEN** the writes `a`, `""` and the writes `a`, `ab`, `a` are answered in every order
- **THEN** every page shown is that of the address at that moment, the page ends rendered for the last written address and no pending mark stays (`browser/test/urlState.renderWrite.test.mjs`: `history: the writes ["a",""] and the answers in the order ... end at the written address`, and the others of both lists and drivers)

#### Scenario: In Chrome, under a slow server
- **WHEN** a letter is typed and taken back, then `a`, `b` and Backspace, while the server takes 1.5 s
- **THEN** the page shows the written address's render and no other (`internal/browsercases` `TestSupersededRenderIsNeverShown`, build tag `e2e`)

#### Scenario: A navigation wins
- **WHEN** a link is followed while a render is under way
- **THEN** the render's request is aborted, the link's page is shown and nothing is rendered after it (`browser/test/urlState.renderWrite.test.mjs`: `history: a navigation started meanwhile wins`, and `api: ...`)

#### Scenario: A navigation that leaves the page there
- **WHEN** a render is wanted and a navigation ends with the page still shown
- **THEN** the page is rendered for the written address (`browser/test/urlState.renderWrite.test.mjs`: `history: a navigation that ends with the page still there lets the render go on`, and `api: ...`)

#### Scenario: A refresh takes the render's place
- **WHEN** `ui.RefreshPage()` runs while a render is under way
- **THEN** the render's request is aborted and the refresh shows the page (`browser/test/urlState.renderWrite.test.mjs`: `history: a refresh asked for meanwhile takes the render's place`, and `api: ...`)

#### Scenario: A refresh during a move
- **WHEN** `ui.RefreshPage()` runs while a click's move is under way
- **THEN** nothing more is requested and the move's page is shown (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a refresh asked for meanwhile is the move's: its page is fresh`, and `api: ...`)

#### Scenario: A document load
- **WHEN** a link that loads a document, or a back to an entry that loads as a document, happens while a render is under way
- **THEN** the render's request is aborted and its answer is not shown (`browser/test/urlState.renderWrite.test.mjs`: `history: a load of the document stops the render under way`, `history: back to an entry that loads as a document stops the render under way`, and `api: ...`)

#### Scenario: Back to what a write rendered
- **WHEN** a write rendered `page=3`, a link leaves the page and the visitor goes back
- **THEN** that entry's page is shown in place (`browser/test/urlState.renderWrite.test.mjs`: `history: back over an entry a write rendered shows that entry's page`, and `api: ...`)

#### Scenario: A redirect within the page
- **WHEN** the render for `q=a+` is redirected to `?q=a`, also with more typed before and after the redirect answer
- **THEN** `?q=a` is asked for once and written with no new entry, the box keeps the typed text and focus, and the typed text is written and rendered next (`browser/test/urlState.renderWrite.test.mjs`: `history: a redirect to another address of the page is asked for once, written and rendered in its place`, `history: what was typed while a render was redirected stays`, and `api: ...`)

#### Scenario: A redirect to another page
- **WHEN** the render is redirected to `/login`
- **THEN** `/login` replaces the entry, fetched once, and shows its flash (`browser/test/urlState.renderWrite.test.mjs`: `history: a redirect answer to a render replaces the entry with its destination`, `history: a redirect to another page fetches its destination once, so its flash shows`, and `api: ...`)

#### Scenario: Redirects in a circle
- **WHEN** two addresses of the page redirect to each other
- **THEN** the requests stop after the redirects a navigation follows (`browser/test/urlState.renderWrite.test.mjs`: `history: redirects that go in a circle end as a navigation to the last`, and `api: ...`)

### Requirement: A render after a write that fails
When no answer comes, the network failing before or while it is read, the page
SHALL stay, said in the console once until a page is shown: typed text keeps its
value and is rendered again with the next write or when a call or a submission
ends, and a move leaves everything as it was.

An answer that cannot be shown in place, or none within the time a navigation's
preparation may take (30 s), SHALL load the address as a document, without asking
the leave guard, and a redirect to another page SHALL be followed: for a
visitor's move always, and for typed text and a script's move only where nothing
entered anywhere on the page would be lost (a true `ConfirmLeave`, a chosen file,
text in a field without a binding other than one that wrote the key, editable
text, a changed bound field that neither the address nor a storage holds, an
edited snapshot). Else the page SHALL stay as it is, and the console SHALL say
so. A failure once the swap began SHALL load the document.

#### Scenario: A move and no answer
- **WHEN** the requests of two moves get no answer and a third is answered
- **THEN** the first two leave the page and the key with no document load, said once, and the third is shown (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a click's write no answer comes for leaves the page as it is, said once, and works again`, and `api: ...`)

#### Scenario: A field's write and no answer
- **WHEN** the requests for two typed values get no answer and then one is answered
- **THEN** the page, the address and the box keep the value with no document load, said once, and the next write renders (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a field's write no answer comes for keeps the page, said once; the next write tries again`, and `api: ...`)

#### Scenario: An answer that cannot be shown
- **WHEN** a move, or typed text, is answered with no page of this build, or with 500
- **THEN** the written address is loaded as a document, with what was typed meanwhile (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a click's write whose answer is no page of this build loads the document`, and `api: ...`); (`browser/test/urlState.renderWrite.test.mjs`: `history: a render that fails loads the address as a document`, `history: a failed render's document holds what was typed meanwhile`, and `api: ...`); in Chrome (`examples/page_modes` `TestFailedRenderLoadsTheAddress`, build tag `e2e`)

#### Scenario: A render that hangs
- **WHEN** no answer comes within the limit
- **THEN** the document loads at 30 s and not before (`browser/test/urlState.renderWrite.test.mjs`: `history: a render that hangs loads the document at navigation's limit`, and `api: ...`)

#### Scenario: Typed text that fails where something was entered
- **WHEN** the render of typed text is answered 500 on a page with a true leave guard, or with a changed field of a `State`
- **THEN** nothing is asked, no document loads, the page and the entry stay and one request was made (`browser/test/urlState.renderWrite.test.mjs`: `history: a failed render of a field's write with a true leave guard keeps the page and asks nothing`, and `api: ...`); (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a render that fails keeps a page that holds something entered`, and `api: ...`)

#### Scenario: Typed text redirected to another page
- **WHEN** typed text is redirected to `/login` on a page holding a draft, and, the draft emptied, more typed text is redirected there
- **THEN** the first keeps the page under the written address, saying where it redirects, and the second goes to `/login` (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a field's write redirected to another page keeps a page that holds a draft`, and `api: ...`)

#### Scenario: A move redirected to another page
- **WHEN** a move under a true guard is accepted and redirected to `/login`
- **THEN** the guard was asked once, the page left once, and `/login` is shown (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a click's write redirected to another page asked the guard before, once`, and `api: ...`)

### Requirement: A page that keeps writing its render key is rendered no more
After 5 writes in a row, typed text or moves, each made within 1.1 s of the end
of the render before it, or of a move declined or dropped, with no act of the
visitor between them (a trusted key, pointer, input, change or paste), a further
write SHALL render nothing: typed text is still written to the address, and a
move is not made. A render tried again for a write already counted SHALL not
count. The console SHALL say it once per page with a `console.error`:
`templstack: the page PATH writes its render key "KEY" again after each render (a
mount or an effect that never settles): it is rendered no more for a write until
the visitor acts on it`. The next act of the visitor, which renders the page for
a written address, and a navigation SHALL start the count again.

#### Scenario: A loop
- **WHEN** a render key is written after each render, nine times, and then a script's key event and a trusted one arrive
- **THEN** five requests are made, the address holds the last value, one error is logged, the script's event changes nothing and the trusted one renders the written address (`browser/test/urlState.renderWrite.test.mjs`: `history: a page that writes its render key after each render is rendered five times, then no more, said once`, and `api: ...`)

#### Scenario: A visitor who goes on
- **WHEN** a key event comes before each write, or the writes are 3 s apart
- **THEN** every write renders (`browser/test/urlState.renderWrite.test.mjs`: `history: a visitor who goes on typing never trips the brake, nor do writes far apart`, and `api: ...`)

#### Scenario: A navigation
- **WHEN** the renders stopped and a link is followed
- **THEN** a later write renders (`browser/test/urlState.renderWrite.test.mjs`: `history: a navigation starts the brake's count again`, and `api: ...`)

#### Scenario: A slide show
- **WHEN** a page sets its render key to the next slide about every three seconds, eight times
- **THEN** every slide is shown (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a page that shows the next slide every three seconds is never stopped`, and `api: ...`)

#### Scenario: Tried again
- **WHEN** a held write is tried again nine times by the reset of a form
- **THEN** no error is logged and, the reason gone, the page is rendered (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: only a new write counts for the brake, not one tried again`, and `api: ...`)

#### Scenario: A mount that writes each time
- **WHEN** a page's mount handler writes its render key after every render
- **THEN** the page is requested five times and the console says once that it is rendered no more (`internal/browsercases` `TestRenderLoopStops`, build tag `e2e`)

#### Scenario: A timer that is dropped each time
- **WHEN** a timer of a second writes a key whose move is dropped each time
- **THEN** the writes count and the brake stops them, said once (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a timer that writes a key under a true guard never asks: dropped, said once, then stopped by the brake`, and `api: ...`)

#### Scenario: An effect of each page
- **WHEN** each page shown runs an effect that writes its key
- **THEN** five pages are asked for and one error is logged (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: an effect of each page that writes its key is stopped after five renders`, and `api: ...`)

### Requirement: The note of a key a layout's frame counts
`templstack generate -explain` SHALL say that a write of a render key renders
the layouts too, and its JSON member `inLayout` SHALL be true, only where a
layout of the page uses the key where its frame counts it: a Go read, a
block's header or a use inside a block that is no marker, an argument of a
shard or of a resource, the binding of a `select` or a `textarea`, a `class`
or conditional attribute, a spread a Go function makes, or a component the
generator does not read; itself, through a value derived from it or through a
component it gives the signal to. A key a layout shows through markers the
browser follows alone SHALL get no such note. The note of the write SHALL be
conditional: `with its layouts, by the server, every State starting again,
when the change alters what a layout renders from the key other than through
a text, an attribute or an input that follows it`. Generation tells nothing
of a `Set` on the server, of a form's outcome, or of a layout's component
that calls `Use` itself.

#### Scenario: Followed and counted uses
- **WHEN** a layout uses one key in each of these ways: a text, an attribute, a class toggle, a bound text box, a bound checkbox, a derived value shown as text, a handler, a component that follows it and a reactive text inside a block; a statement, a component's argument, a resource's argument, a shard, an `if` header over the key and over a derived value, an `else if`, a block opted out with `templstack:static`, a read and an argument inside a block, a bound `select` and `textarea`, a `select` and a block in a component, a `class`, a conditional attribute, a spread of a Go function and a component written in Go
- **THEN** `inLayout` is false for the keys of the first nine and true for the others (`internal/templgen` `TestLayoutFrameCountsAKey`)

#### Scenario: A shared handle
- **WHEN** a page and its layouts share a key through a handle that the layouts only follow, and in another tree one that the layout reads
- **THEN** `inLayout` is false for the first and true for the second (`internal/templgen` `TestSharedKeyLayoutWrites`, `TestPageWritesLayoutKey`)

#### Scenario: The note of a write
- **WHEN** `-explain` notes a write of a key with `inLayout` true and of one without
- **THEN** the first ends its cost with the conditional words about the layouts and the second says nothing of them (`cmd/templstack` `TestRenderKeyWriteNotes`)

#### Scenario: A layout's box that only shows the key
- **WHEN** `-explain=all` reads `examples/page_modes`, whose layout shows the report's key through its bound box alone
- **THEN** the note of that write says nothing of the layouts (`cmd/templstack` `TestExamplesExplainAll`)

### Requirement: No template sets URL state while it renders
`templstack generate` SHALL refuse each call of `Set` or `SetOptimistic` of a
signal of URL state (`Query`, `QueryFlag`, a handle's `Use`) that a template
runs while it renders, whatever the template is: a universal page, a page
marked `//templstack:server`, a layout, an error page, a shard or a component.
The address does not follow such a write, so a document load would show the
value written and a navigation in place to the same address the address's
value. A call runs while the template renders when it stands in the template's
own code (a statement, a block, a loop, the children of a component) or in a
function literal that the render calls, written in the call or held in a local
variable. Every Go function of a package that holds templates SHALL be judged
as such code, whatever it returns and whether or not a template calls it; a
function literal that nothing followed calls, one that the function returns
included, SHALL NOT be, as it may be a handler. A call in a function literal the browser runs (a handler, an
`Effect`'s function) SHALL NOT be refused, nor, by this requirement, a `Set` of a signal
that is not URL state (requirements "No template sets stored state while it
renders" and "No template sets an optimistic value while it renders"). The signal SHALL be followed through the variables of the package's
templates, aliases included, and through the parameters of the
components and the shards of the package it is given to, at any depth, through
a Go function of the package that sets the parameter it is given to, itself or
through another, a component included, whatever the function returns, and
through a field of a struct held in a variable, when the
same function gives the field the signal in the struct's literal or by an
assignment. A `Set` SHALL be refused where it is written, by every value its
signal may be given in the package, whatever condition decides at run time that
it runs. The signal SHALL also be followed into the components and the Go
functions of other packages that a run generates (requirement "A run follows a signal parameter into the other packages it
generates").

The error SHALL stand at the call and read `NAME writes URL state, the key
"KEY"PLACE, while the template renders: the address would not follow, and a
navigation in place to it would show another page than a load of it; LOCAL, or
redirect to the corrected address: @ui.Redirect(to) in a page marked
//templstack:server, a layout, an error page or a shard, cx.Redirect(to) in a
resource`, LOCAL being `clamp into a local, as {{ n := min(p.Get(), last) }},
and render from n` for a signal of a number and `compute a local from its value
and render from that` for any other, NAME being the method as written (`p.Set`,
`QueryFlag(ctx, "alone").Set`) and PLACE ` (declared at FILE:LINE:COL)` when
the key is declared outside the template or function of the call, else nothing. The error
for a call in a literal that the render calls SHALL end with ` (it runs from
USE at FILE:LINE:COL)`, USE being the call that runs it. The error for a Go
function that sets its parameter SHALL stand at the call, NAME
being the call as written, and hold ` (it sets PARAM at FILE:LINE:COL)` at its
end, the first in the order of the source, the same on every run. The `FILE` of
a `Set` named so is the file's name when the file is in the directory of the
package of the call, else its path from its module's root. Each function
SHALL be read once, however many calls lead to it.

The signal SHALL NOT be followed into a component or a Go function of a package
without templates, or of another module that the run has not generated when the
call is read, into a method called through an interface, through a struct
changed through a pointer, a struct passed on to another function, a method value (`f := p.Set`), a function
literal given to a helper, which may keep it as a handler, or a shard whose
declaration the generator cannot read: a `Set` made there is not refused, and
the server panics.

#### Scenario: A Go function that returns no component
- **WHEN** a Go function of `app` that returns `[]templ.Component` declares URL state with `QueryFlag`, `Query` or a handle's `Use` and gives it to `lib.Sections`, which gives it on to the setter `kit.Tell`, or to a function of its own package that does, and a Go function that returns an `int` gives a `QueryFlag` to `kit.Reset`, which sets it
- **THEN** generation fails at each such call, as `app/rows.go:11:85: lib.Sections(q) writes URL state` and `app/rows.go:11:39: kit.Reset(QueryFlag(ctx, "q")) writes URL state`; a `State` given so, and a function that only returns a literal calling `kit.Reset` with a `QueryFlag`, are not refused and warn of nothing (`cmd/templstack` `TestSetInAGoFunction`)

#### Scenario: Every kind of template
- **WHEN** a page marked `//templstack:server` sets `p`, `Query(ctx, "page", 1)`, in a statement, in an `if` block and in the children of a layout call, and a key declared in a `for` body there; a universal page sets the `QueryFlag` `open`, sets `QueryFlag(ctx, "alone")` without a local, and calls `SetOptimistic` on an alias of `open`; and an error page and a layout, both marked `//templstack:server`, each set the signal of a shared handle's `Use`
- **THEN** generation fails with the message above once at each of these calls, as `page.templ:17:3: p.Set writes URL state, the key "page", while the template renders: …` and `page.templ:40:5: alias.SetOptimistic writes URL state, the key "open", while the template renders: …` (`internal/templgen` `TestErrors` case `urlstateset`, `testdata/errors/urlstateset/errors`)

#### Scenario: A literal the render calls
- **WHEN** a template declares `{{ reset := func() { p.Set(1) } }}` and calls `{{ reset() }}`, calls `{{ func() { p.Set(3) }() }}` in place, and gives a literal `later` that sets `p` to `on.Click` alone
- **THEN** the first two are refused, their errors ending with `(it runs from reset() at page.templ:56:5)` and `(it runs from (func() literal)() at page.templ:57:5)`, and `later` is not (`TestErrors` case `urlstateset`: `Runs`)

#### Scenario: A component's parameter, two templates away
- **WHEN** a page gives `Query(ctx, "given", 1)` in an `if` block to `Middle`, which passes it to `Inner`, which calls `n.Set(1)` in a statement
- **THEN** generation fails with `page.templ:75:5: n.Set writes URL state, the key "given" (declared at page.templ:64:10), while the template renders: …` (`TestErrors` case `urlstateset`: `Given`)

#### Scenario: A Go function that sets its parameter
- **WHEN** a page gives `Query(ctx, "called", 1)` to the Go functions `clampPage(p, last)`, which sets it through a local, and `clamped(last, p)`, which gives it to `clampPage`, and the components written in Go `GoPager(p)` and `writer(p)` set their parameter in the function and in the `templ.ComponentFunc` they return; it also gives a `State` to `clampPage` and the key to `reads`, which only reads it
- **THEN** the two calls are refused in the template, ending with ` (it sets p at handles.go:LINE:COL)`, the two components at their `Set` in the Go file, and the calls with a `State` and of `reads` are not (`TestErrors` case `urlstateset`: `Calls`)

#### Scenario: Functions that call one another many times over
- **WHEN** a template calls a chain of 24 functions that each call the next twice, with a key and without one, gives the key to `first`, which reaches a `Set` through two more functions, the last given it twice, to one of a pair of functions that call each other, and to a generic function, and also calls a function that returns a handler setting it and the method `Set` of a struct's field that is no signal
- **THEN** generation ends within two seconds, refuses `first(p)`, `even(p, 4)` and both calls of the generic function, with the same words on 20 more runs, and nothing else (`internal/templgen` `TestRenderSetReadsAFunctionOnce`, `TestErrors` case `urlstatesetdeep`)

#### Scenario: A struct's field
- **WHEN** a template holds a key in a field of a local struct, given by name, by position or by an assignment, and calls `named.Page.Set(1)`, and another component that is given the struct sets the same field
- **THEN** each `Set` in the first template is refused, one of a field that holds a `State` is not, nor the one in the other component (`TestErrors` case `urlstateset`: `Fields`, `taken`)

#### Scenario: A shard's argument
- **WHEN** a page gives `Query(ctx, "shard", 1)` to a shard of the package whose component calls `page.Set(1)` in a statement, and another component that no signal is given to does the same with its parameter
- **THEN** generation fails with `shard.templ:16:5: page.Set writes URL state, the key "shard" (declared at shard.templ:10:10), while the template renders: …`, and the other component is not reported (`TestErrors` case `urlstateset`, `testdata/errors/urlstateset/shard.templ`)

#### Scenario: Handlers, an Effect and a State
- **WHEN** a template sets URL state in `on.Click` handlers, one in the children of a layout call, one with `SetOptimistic`, and in an `Effect`'s function, and sets a `State` while it renders, also through a component's parameter
- **THEN** none of these calls is reported (`TestErrors` case `urlstateset`: `Allowed`, `plainly`)

### Requirement: The generator warns of an exported component that sets its parameter
`templstack generate` SHALL warn at each `Set` or `SetOptimistic` that runs
while a component renders and whose signal may be a parameter of an exported
component, or of an exported Go function that returns a `templ.Component`, of a
package other than `main`, unless the call is refused, or other packages of the
run call that component and each of those calls is checked: a caller that is not
known may give URL state, stored state, a leader signal or an argument of a
shard, and that render panics. A
call is checked when each signal it gives to a parameter that is set is followed
to where a function of package `rx` makes it, one that declares neither
URL state nor stored state (`LocalStorage`, `SessionStorage`, `Memory`,
`Broadcast`, `Leader`, a handle's `Use`), through variables, the fields of a struct made where it is read and the
parameters of the calling package's components and Go functions, or to a
parameter of an exported component or of a shard's component, whose own calls
are judged. Through an exported Go function that returns no component it is
checked only when that function has calls and they are checked too. These SHALL
NOT count as checked: an element; a variable of a loop; what a helper or a
function value returns; a field of a struct that is a parameter or a receiver,
or that is also given a value other than a struct literal; a call of a setter,
or of a component or function that gives its parameter to one, that is also
used as a value (not one only written in parentheses), whose calls through the
value are not seen; URL state or stored state given in a function literal that
nothing followed calls; and a call read before the run generated its callee's package. Where one `Set` is reached through several
exported components, there SHALL be one warning at it, left out only when the
calls of each are so checked, naming the first of them whose calls are not. A call of a
component or a Go function of another package that sets its parameter, given
such a parameter, warns as a `Set` does, at the call.
The signal is followed as an error's is, so the warning stands where the `Set`
is written, also in an unexported component the exported one gives its
parameter to. The warning SHALL read `NAME runs while the template renders, on a
parameter of COMPONENT, which other packages may call: a caller that gives URL
state, stored state, a leader signal or an argument of a shard fails the render
(a panic); ` with the two ways
out of the error and `, or unexport the component if only this package uses it; not
said when other packages generated in the same run call it and each of their
calls is checked`.
A component that no exported one gives its parameter to SHALL
NOT warn. A run SHALL print these warnings once every package is generated, a
caller being possibly in any of them, and SHALL print none of them when a
package failed, which may hold a caller. It SHALL warn only of the packages it
was given, and count only the calls in them. A package generated alone has no caller in another package: its
exported components warn. A call of a method
through an interface, one in a package without templates, one of another
module's package that the run does not generate and a struct changed through a
pointer are not seen: they do not by themselves keep a warning, and the
render's panic is what is left.

#### Scenario: A kit's pager
- **WHEN** a package with no URL state exports `Pager(p Signal[int], last int)`, which calls `p.Set(last)` in a statement and `p.Set(1)` in a handler, `GoPager`, the same written in Go, and `Outer`, which gives its parameter to the unexported `inner` and to the Go function `closeIt`, both of which set it
- **THEN** generation succeeds with one warning at each of these four render-time calls and none at the handler's; an unexported component that sets a `State` it is given has none, nor has an exported component of a package `main` (`internal/templgen` `TestRenderSetWarnings`, `testdata/renderset`)

#### Scenario: A package generated alone
- **WHEN** a run generates only `models`, whose exported `Dialogs(open Signal[bool])` calls `open.Set` while it renders
- **THEN** generation succeeds with the one warning at `models/models.templ:12:5`, naming `Dialogs` (`cmd/templstack` `TestSetCallersUnknown`, `testdata/setcallers`)

#### Scenario: A component that no other package calls
- **WHEN** a run generates `models` and `unused`, in either order, also with `app`, `machines` and `passes`, `unused` exporting `Alone`, which sets its parameter and that no package calls, and `Wrap`, which gives its parameter to `models.Dialogs` and that only its own package calls
- **THEN** generation succeeds with a warning at `unused/unused.templ:10:5`, naming `Alone`, and one at `unused/unused.templ:16:3`, reading `models.Dialogs(open) runs while the template renders, on a parameter of Wrap, …` and ending with the place of the `Set`, ` (it sets open at cmd/templstack/testdata/setcallers/models/models.templ:12:5)`, and none at the `Set` of `Dialogs`, which `Wrap` calls (`cmd/templstack` `TestSetCallersUnknown`)

#### Scenario: Calls that are checked
- **WHEN** a run generates `app` and `kit`, `app` giving `kit.Tell` a `State` (case `a State`), a `State` through a variable (`a State through a variable`), a `Snapshot` (`a Snapshot`) or a field of a struct that the template makes (`a field of a struct made here`), and giving the method `kit.Theme{}.Tell` a `State`
- **THEN** generation succeeds with no warning (`cmd/templstack` `TestSetJudgedCalls`)

#### Scenario: A call that cannot be followed
- **WHEN** the page of that run gives `kit.Tell` a field of a struct it was passed (`a field of a struct passed on`), an element of a slice (`an element`), the variable of a loop (`a variable of a loop`), what a helper returns (`what a helper returns`, `one of two results`), what a function literal called there returns (`what a function value returns`), or a `State` in one call and an element in another (`one followed and one not`)
- **THEN** generation succeeds with the warning at `kit/kit.templ:6:5`, of `Tell`, alone (`cmd/templstack` `TestSetJudgedCalls`)

#### Scenario: A signal passed on to the call
- **WHEN** the signal reaches `kit.Tell` through an unexported component or an unexported Go function that returns components, given a `State` (cases `through a component`, `through a function`) or an element (`not followed through a component`, `not followed through a function`), or through such a function that nothing calls (`a function nobody calls`)
- **THEN** the two with a `State` warn of nothing and the other three warn of `Tell` at `kit/kit.templ:6:5` (`cmd/templstack` `TestSetJudgedCalls`)

#### Scenario: Packages of several modules
- **WHEN** a run is given `kit` and packages of other modules that call `kit.Tell`, one in the directory `another`, read before `kit`, one in `later`, read after it, giving it a `State` or a `QueryFlag`
- **THEN** a `State` given in `another` leaves the warnings at `Tell` and at the method `Theme.Tell` of `kit`, and in `later` the method's alone; a `QueryFlag` in `another` leaves both warnings and the run succeeds, and in `later` it fails with `later/app.templ:14:3: kit.Tell(q) writes URL state`; with the `QueryFlag` in `another` and a `State` in `later` both warnings stand (`cmd/templstack` `TestSetCallersTwoModules`)

#### Scenario: URL state given where nothing is judged
- **WHEN** a function literal held in a map of the package, which nothing followed calls, gives `lib.Sections`, which gives it on to `kit.Tell`, a signal of `Query`, `QueryFlag` or a handle's `Use`, of `LocalStorage`, `SessionStorage`, `Memory`, `Broadcast`, `Leader` or a stored handle's `Use`, or a `State` or a `Snapshot`
- **THEN** generation succeeds, with the warning at `Tell` for each of the three of URL state and the six of stored state and none for the `State` and the `Snapshot` (`cmd/templstack` `TestSetURLStateNotJudged`)

#### Scenario: A setter held as a value
- **WHEN** beside a checked call, `kit.Tell` is held in a local or a package variable or given as an argument, or an unexported component or a Go function that gives its parameter to `kit.Tell` is held in a local, and the value is called with URL state, or `kit` itself holds `Tell` in an exported variable that `app` calls
- **THEN** generation succeeds with the warning at `Tell`; a component only called in parentheses is not held, and nothing is warned of `Tell` (`cmd/templstack` `TestSetHeldAsAValue`)

#### Scenario: A field of a struct given another value
- **WHEN** `kit.Tell` is given a field of a struct that is also assigned another struct, before or after its literal, one of two results, or the variable of a loop, a field of a struct parameter, also one assigned a literal, or the variable of a loop over signals
- **THEN** generation succeeds with the warning at `Tell`; a struct assigned a second literal warns of nothing (`cmd/templstack` `TestSetFieldOfAReassignedStruct`)

#### Scenario: Calls of a package the run was not given
- **WHEN** only `lib`, a package of the module, calls `kit.Tell`, with a `State`, and a run is given `kit` and `app`, which imports `lib`, or `lib` too
- **THEN** the first run warns at `Tell` and the second does not (`cmd/templstack` `TestSetCallersAsideDoNotCount`)

#### Scenario: An exported component that passes its parameter on
- **WHEN** the exported `lib.Wrap` gives its parameter to `kit.Tell`, and `app` calls `Wrap` with an element of a slice, or with a `State`
- **THEN** with the element the one warning stands at `lib/lib.templ:9:3`, `kit.Tell(p) runs while the template renders, …`, and none at `Tell`, and with the `State` there is none (`cmd/templstack` `TestSetExportedPasserKeepsItsWarning`)

#### Scenario: One Set reached through several exported components
- **WHEN** the exported `One` and `Two` of a package give their parameter to an unexported component that sets it, and `app` calls neither, `One` alone with a `State`, both with a `State` in `One` and an element in `Two`, both with a `State`, or both with a `QueryFlag`
- **THEN** the first three runs each give one warning, at the `Set` (`several/several.templ:14:5`), naming `One` when neither is called and `Two` in the other two; the fourth gives none; and the fifth fails at each of the two calls, `app/app.templ:14:3` and `app/app.templ:15:3` (`cmd/templstack` `TestSetThroughSeveralComponents`)

#### Scenario: A run with a failed package
- **WHEN** a run generates a package whose exported component sets its parameter and another that fails
- **THEN** the run fails with the error alone and prints no warning (`cmd/templstack` `TestSetCallersFailedRun`)

### Requirement: A shard does not set its arguments while it renders
A signal that a shard received as an argument, whatever its kind, SHALL NOT be
set while the shard renders: a request for the shard alone cannot change the
page's signal, so the shard would show one value and the page another, and the
page shown would depend on how it was reached. `templstack generate` SHALL
refuse a `Set` or `SetOptimistic` of a shard's own signal parameter that runs
while it renders, followed as URL state is, into other packages too
(requirement "A run follows a signal parameter into the other packages it
generates"), with `NAME sets an argument of the
shard SHARD while the shard renders: a request for the shard alone cannot change
the page's signal, and the two would show different values; LOCAL, or set the
signal in an event handler, or in the page before it places the shard`; when the
signal may be URL state too, the error of URL state stands alone, and for a
`Set` of a signal that may be stored state, that of stored state (requirement
"No template sets stored state while it renders"). A
`NewShard0` to `NewShard3` of a component of another package, one that is
followed, that sets a signal parameter while it renders, an instance of a generic component
included, SHALL be refused at the component,
`NAME` and `SHARD` both being the component as written, with
` (it sets PARAM at FILE:LINE:COL)` at the end. On the server
`Set` and `SetOptimistic` of such a signal SHALL panic with `rx.Signal.METHOD: an
argument of the shard "NAME", set while the shard renders: ` and the same text,
while the shard's content renders: placed in a page, and in a shard request,
which rebuilds the signal and is the only render of a shard placed with `Defer`
or `Lazy`. A `State` the shard declares SHALL still be set, and so SHALL the
page's signal outside the shard's content.

#### Scenario: The generator refuses it
- **WHEN** a shard whose arguments no key is given to sets them in statements, with `SetOptimistic`, through a Go function and through a component of the package, a second shard made of a function literal sets its argument, and the first also sets its own `State` and, in a handler, its arguments
- **THEN** each of the former is refused at its call and none of the latter (`internal/templgen` `TestErrors` case `urlstateset`, `testdata/errors/urlstateset/shard.templ`: `Counter`, `inside`; `handles.go`: `inline`)

#### Scenario: The server panics, in a page and in the shard's request
- **WHEN** a shard sets its argument in its function, in its render, or through a shard inside it, the argument being URL state or a `State`, and the shard is placed, placed with `Defer` or `Lazy`, and requested
- **THEN** the page that places it answers 500, the page that defers it 200 with the fallback, and the request 500, the log naming the shard (`ui` `TestShardSetsItsArgument`; `rx` `TestShardArgumentSetWhileRenderingPanics`)

#### Scenario: The page after a shard's panic
- **WHEN** a component around the shard recovers that panic and then sets the signal, a `State` of the page
- **THEN** the signal holds the value written (`ui` `TestShardArgumentReleasedAfterAPanic`)

#### Scenario: A shard that clamps into a local
- **WHEN** a page at `?p=99` places a shard that renders `min(p.Get(), 9)`, and the shard is requested with the value 99
- **THEN** both show the same content, and so for `?p=3` (`ui` `TestShardReadsItsURLState`)

#### Scenario: A shard of an instance of a generic component
- **WHEN** `ui.NewShard1` makes a shard of `gen.Dialogs[int]`, of another package, and one of `own[int]`, of its own, each component setting its argument while it renders
- **THEN** generation fails at `app/app.templ:9:39`, `gen.Dialogs[int] sets an argument of the shard …`, and at the `Set` of `own`, `app/app.templ:13:5` (`cmd/templstack` `TestSetShardOfAnInstance`)

#### Scenario: A component of another package
- **WHEN** the component `Results` of a shard gives its argument to `models.Dialogs`, which sets it while it renders, and `ui.NewShard1` makes a shard of `models.Dialogs` itself
- **THEN** generation fails at `refused/refused.templ:31:3` with `models.Dialogs(open) sets an argument of the shard Results while the shard renders: …` and at `refused/shards.go:10:47` with `models.Dialogs sets an argument of the shard models.Dialogs while the shard renders: …`, both ending with ` (it sets open at cmd/templstack/testdata/setcallers/models/models.templ:12:5)` (`cmd/templstack` `TestSetCallersRefused`, `testdata/setcallers/refused`)

### Requirement: A Set of URL state on the server panics
`Set` and `SetOptimistic` on a signal of URL state (`Query`, `QueryFlag`, a handle's `Use`) on the
server SHALL panic with `rx.Signal.METHOD: URL state "KEY": a render cannot write
the address, and a navigation in place to it would show another page than a
load of it; ` and the two ways out of the generator's error, and the signal
SHALL keep the value of the address. It is what stops, in a page render, a `Set` that the
generator could not follow. A `State` and a `Snapshot` SHALL still be set while
rendering. A shard request rebuilds an argument's signal without its key, so
there the panic is that of an argument (requirement "A shard does not set its
arguments while it renders").

#### Scenario: However the key is declared
- **WHEN** the address is `/?q=99` and `Set` is called on the server on the signal of `Query`, of `QueryFlag`, of a `QueryState` handle's `Use` and of a `QueryFlagState` handle's `Use`, on a `Query` signal with the value it holds, and `SetOptimistic` on a `Query` signal
- **THEN** each panics with the message above naming `"q"` and its method, a number's telling to clamp and a text's or a flag's to compute a local, and the signal of `Query` still reads 99 (`rx` `TestQuerySetWhileRenderingPanics`)

#### Scenario: Other signals
- **WHEN** a render calls `Set` on a `State` and on a `Snapshot`
- **THEN** each holds the value written (`rx` `TestStateSetWhileRendering`)

### Requirement: A run follows a signal parameter into the other packages it generates
A run of `templstack generate` SHALL judge each call that a package it
generates makes of a component, a method of a type that is one included, or of
a Go function of another package that sets a signal parameter while it renders,
directly or through what it calls, as it judges such a call inside one package,
when that package holds templates and is of the caller's module, or the run
generated it before the call is read: a signal of
URL state given there, or an argument of a shard, SHALL be refused at the call,
and a `State` given SHALL NOT be. A package of the module that the run was not
given SHALL be generated in memory where a call needs to know what it sets; it
SHALL NOT warn, and the calls it holds SHALL count for no warning. The error SHALL be that of requirement "No
template sets URL state while it renders" or "A shard does not set its
arguments while it renders", `NAME` being the call as written, followed by
` (it sets PARAM at FILE:LINE:COL)`, `PARAM` being the parameter of the callee
and the place that of a `Set` it reaches, from its module's root. Where the
callee reaches more than one `Set`, one SHALL be named, the same on every run.

A component or a Go function that gives a parameter of its own on to one that
sets it SHALL be one that sets it too, whatever it returns, judged in turn at
its own calls, also through unexported components and through any number of
packages. The output SHALL NOT depend on the order in which the
packages are given: a run reads them in the order of their directories' names,
but for a package after those it imports in its own module. What a function sets SHALL be found once, so that functions
that call one another many times over, across packages, do not multiply the
work. A callee of a package without templates, a callee of another module that the
run does not generate and a method called through an interface SHALL NOT be
followed, nor SHALL a signal in a struct changed through a pointer. An import
of another module does not order a run: a call read before the run generated
its callee's package, of another module, SHALL NOT be judged, also one that
gives URL state, and SHALL count as not checked (requirement "The generator
warns of an exported component that sets its parameter"). Where generation does
not judge a call, the server panics when it sets URL state or a shard's
argument while it renders (requirements "A Set of URL state on the server panics" and "A shard
does not set its arguments while it renders").

A component may so tell the ones rendered after it: the page, or the component
that places them, declares a `State` and gives it to them, and one sets it
while it renders. What is rendered after the `Set` reads the value set; what
was rendered before it shows the earlier value, and the browser starts from the
value the render first wrote (`page-rendering`, "The table holds the value the
render first wrote"). As a `{{ }}` statement uses such a `State`, a navigation
that changes a render key starts it again from its seed (requirement "The
page's State is kept across a navigation that changes a render key"), and the
render sets it again.

#### Scenario: Callers that give a State
- **WHEN** the page of `app` declares two `State` and gives them to `models.Dialogs`, to `machines.DialogsAfter`, which reads one and sets the other, and to `passes.Section`, which gives its parameter to an unexported component that calls `models.Dialogs` and to the Go function `models.Reset`, and the four packages are given in three orders
- **THEN** each run succeeds and prints nothing (`cmd/templstack` `TestSetCallersGiveState`, `testdata/setcallers`)

#### Scenario: Callers that give URL state
- **WHEN** a page of another package gives a `QueryFlag` to `models.Dialogs`, to `passes.Section`, to `machines.DialogsAfter`, whose other parameter it sets and is given a `State`, and to a component of its own that gives it to `models.Dialogs`, and gives a `Query` to the Go function `models.Reset`, the packages given in two orders
- **THEN** each run fails with the same text: one error at each call that gives URL state to a parameter that is set, `DialogsAfter` only reading it, as `refused/refused.templ:18:3: passes.Section("far", open) writes URL state, the key "open", while the template renders: … (it sets open at cmd/templstack/testdata/setcallers/models/reset.go:6:43)`; the error at the call in the page's own component, whose key the page declares, holds ` (declared at refused.templ:14:13)` (`cmd/templstack` `TestSetCallersRefused`)

#### Scenario: A method that is a component
- **WHEN** a page of `app` calls `k.Tell(q)`, `Tell` being a component that is a method of the type `kit.Theme` and sets its parameter, `q` a `QueryFlag`, and calls `kit.Tell(s)`, `s` a `State`
- **THEN** generation fails at `app/app.templ:15:3` alone, `k.Tell(q) writes URL state`, naming the `Set` at `kit/kit.templ:12:5`; `kit` generated alone warns at `kit.Tell` and at the method (`cmd/templstack` `TestSetMethodComponent`)

#### Scenario: A function that passes its parameter on
- **WHEN** the exported `lib.Sections`, which returns a `[]templ.Component`, gives its parameter to `kit.Tell` and to a component of `lib` that sets it, the function `both` of `app`, which returns a component and an error, gives its own to such a component, and `app` calls both functions
- **THEN** given a `State` the run succeeds and says nothing of a set, and given a `QueryFlag` it fails with `app/app.templ:16:20: lib.Sections(q) writes URL state` and `app/app.templ:19:13: both(q) writes URL state` (`cmd/templstack` `TestSetThroughAFunction`)

#### Scenario: A run not given the callee's package
- **WHEN** a run is given only `app`, which gives a `State` to `kit.Tell`, or only `reset` or `app`, which give a `QueryFlag` to `kit.Reset` and `kit.Tell`, `kit` being a package of the module whose generated files are on disk
- **THEN** the run with the `State` succeeds with no warning, also none of the components of `kit`, and each run with the `QueryFlag` fails at each of its calls, as `reset/reset.templ:14:5: kit.Reset(q) writes URL state` (`cmd/templstack` `TestSetCallersPartialRun`)

#### Scenario: A chain of packages
- **WHEN** four packages each hold 24 Go functions that call the next twice, the last of each those of the next package and the last of all `p.Set(1)`, and a template gives `Query(ctx, "q", 1)` to the first
- **THEN** generation ends, within a minute, refusing that call at `top/top.templ:10:5` and naming the `Set` of the last package (`cmd/templstack` `TestSetCallersReadOnce`)

### Requirement: No template sets stored state while it renders
`templstack generate` SHALL refuse each call of `Set` of a signal of stored
state (`LocalStorage`, `SessionStorage`, `Memory`, `Broadcast`, a handle's
`Use`) that runs
while a template renders: the server has no store, so the render would panic.
What runs while a template renders, and how the signal is followed, SHALL be as
for URL state (requirement "No template sets URL state while it renders"):
every template and every Go function of a package that holds templates,
through a function or a component that sets the parameter it is given, and
into the other packages of the run (requirement "A run follows a signal
parameter into the other packages it generates"). Conditions SHALL NOT be
weighed: a `Set` in a branch that is never taken is refused.

The error SHALL stand where that of URL state would and read `NAME writes stored
state, WHICHPLACE, while the template renders: the server has no store, so the
render fails (a panic); set it in an event handler or an Effect, which run in
the browser, or set a State instead`, WHICH being `the key "KEY"`, or `a key not
known at generation` for a computed key or a handle whose declaration the
generator does not read, and `NAME`, `PLACE` and the endings for a call in a
literal that the render calls and for a call of a Go function that sets its
parameter being those of that requirement. It SHALL stand in place of the error
of a shard's argument when the signal is one too.

A call in a handler, in an `Effect`'s function or in a function literal that no
render calls, one that handlers share included, SHALL NOT be refused, nor a
`Set` that a Go function makes of its parameter when only such a literal gives
it stored state. A `State` and a `Snapshot` SHALL still be set while rendering.

A leader signal (`Leader`) is stored state that no code may set: each `Set` of
one, in a handler too, SHALL be refused with the words of `storage-signals`, "A
leader signal is read-only", which stand in place of the error above.

The signal SHALL NOT be followed where that of URL state is not, nor out of what
a function returns (`made(ctx).Set(true)`): there the server panics
(`storage-signals`, "The server does not write storage").

#### Scenario: Each kind of stored state
- **WHEN** a page marked `//templstack:server` sets, while it renders, a `LocalStorage` signal keyed by a constant, a `SessionStorage` signal in an `if` block, a `Memory` signal through an alias and without a local, a signal of a computed key, the signals of three handles' `Use`, one of them a handle whose declaration the generator does not read, and one in a literal that the render calls, and a universal page sets a `Memory` signal
- **THEN** generation fails at each call, as `page.templ:17:5: l.Set writes stored state, the key "theme", while the template renders: …` and `page.templ:25:5: sent.Set writes stored state, a key not known at generation, while the template renders: …`, the call in the literal ending with ` (it runs from reset() at page.templ:31:5)` (`internal/templgen` `TestErrors` case `storedset`: `Kinds`, `Tool`)

#### Scenario: A Go function's own Set
- **WHEN** a Go function of the package declares a `Memory` signal and sets it
- **THEN** generation fails with `handles.go:35:2: open.Set writes stored state, the key "opened", while the template renders: …` (`TestErrors` case `storedset`: `opened`)

#### Scenario: Given to what sets it
- **WHEN** a template gives a stored signal to the Go functions `clear`, which sets it, and `through`, which gives it to `clear`, and to a component that gives it on to one that sets it, sets one held in a struct's field, and gives one to a shard that sets its argument
- **THEN** the two calls are refused, ending with ` (it sets s at handles.go:25:35)`, the other `Set` calls are refused where they are written, `s.Set` of the component naming where the key is declared, and the shard's `n.Set` with the error of stored state, not that of an argument (`TestErrors` case `storedset`: `Given`, `inner`, `Results`)

#### Scenario: A condition that never holds
- **WHEN** a component sets its parameter in an `if` on a second parameter, and its one call gives it a `Memory` signal and `false`
- **THEN** generation fails with `page.templ:108:6: o.Set writes stored state, the key "unweighed" (declared at page.templ:102:10), while the template renders: …` (`TestErrors` case `storedset`: `Unweighed`)

#### Scenario: Into another package
- **WHEN** a page of `app` gives `kit.Tell`, which sets its parameter, a `LocalStorage` signal, a `SessionStorage` signal or what a stored handle's `Use` returns, or a `Memory` signal of a computed key, gives a `Memory` signal to the Go function `kit.Reset`, or gives one to `kit.Tell` through a component or a function of its own package
- **THEN** generation fails at the call that passes the signal to another package or to the function of its own, as `app/app.templ:15:3: kit.Tell(l) writes stored state` and `app/app.templ:16:13: both(m) writes stored state`, and through the component at its `kit.Tell(o)` (`cmd/templstack` `TestSetStoredStateAbroad`)

#### Scenario: From a Go function that returns no component
- **WHEN** a Go function of `app` that returns `[]templ.Component` gives a `LocalStorage` signal to `lib.Sections`, which gives it on to a setter, and one that returns an `int` sets a stored handle's signal
- **THEN** generation fails with `app/rows.go:11:95: lib.Sections(l) writes stored state` and `app/rows.go:11:40: stored.Use(ctx).Set writes stored state`; a `Set` that a Go function makes of its parameter, given a `Memory` signal by a returned literal alone, is not refused (`cmd/templstack` `TestSetInAGoFunction`)

#### Scenario: Handlers, an Effect, a State and a Snapshot
- **WHEN** a template sets stored signals in `on.Click` handlers, one through a literal held in a local, and in an `Effect`'s function, sets a `State` and a `Snapshot` while it renders, and calls a Go function that only returns a literal that sets a stored signal
- **THEN** none of these calls is refused (`TestErrors` case `storedset`: `Allowed`, `later`; `cmd/templstack` `TestSetStoredStateAbroad`, case `a handler and an Effect`)

#### Scenario: A signal a function returns
- **WHEN** a template calls `made(ctx).Set(true)`, `made` returning a `Memory` signal
- **THEN** generation succeeds, and the server panics when it renders (`cmd/templstack` `TestSetStoredStateAbroad`, case `what a function returns`; `rx` `TestMemoryDeclarations`, case `set on the server`)

#### Scenario: A broadcast and a leader signal given to another package
- **WHEN** a page of `app` gives `kit.Tell`, which sets its parameter, a `Broadcast` or a `Leader` signal, a `Leader` signal through a component of its own, or a Go function of `app` that returns `[]templ.Component` gives either to `lib.Sections`
- **THEN** generation fails at the call, as `kit.Tell(b) writes stored state` and `kit.Tell(l) writes a leader signal` (`cmd/templstack` `TestSetStoredStateAbroad`, cases `Broadcast`, `Leader`, `Leader through a component`; `TestSetInAGoFunction`, cases `a broadcast signal`, `a leader signal`)

### Requirement: No template sets an optimistic value while it renders
`templstack generate` SHALL refuse each call of `SetOptimistic`, of any signal,
that runs while a template renders, as "No template sets URL state while it
renders" says what runs: only the browser shows an optimistic value, so the
render would panic. The error SHALL stand where the call is written, whatever
the callers of its component or function give, a parameter of an exported
component included, and read `NAME sets an optimistic value while the template
renders: only the browser shows one, so the render fails (a panic); call it in
an event handler's or an Effect's own function`, with the ending for a call in a
literal that the render calls. When the signal is URL state, the error of URL
state SHALL stand instead, when it is a leader signal, that of the leader
(`storage-signals`, "A leader signal is read-only"), and when it is an argument
of a shard, that of the argument. A handler, an `Effect`'s function and a function literal that no
render calls SHALL NOT be refused.

#### Scenario: Any signal
- **WHEN** a template calls `SetOptimistic` while it renders on a `State`, a `Snapshot`, a `Memory` signal, a parameter of its exported component, in a literal that the render calls, and through a Go function `guess`, which calls it on its parameter
- **THEN** generation fails at each call where it is written, as `page.templ:75:5: s.SetOptimistic sets an optimistic value while the template renders: …` and `handles.go:45:32: s.SetOptimistic sets an optimistic value while the template renders: …`, and nothing is said at the call of `guess`, which is given a `State` (`internal/templgen` `TestErrors` case `storedset`: `Guesses`, `guess`)

#### Scenario: A component of another package
- **WHEN** `kit.Tell` calls `SetOptimistic` on its parameter and `app` gives it a `State`
- **THEN** generation fails with the error at `kit/kit.templ:6:5` alone (`cmd/templstack` `TestSetStoredStateAbroad`, case `an optimistic value`)

#### Scenario: URL state and a shard's argument
- **WHEN** a template calls `SetOptimistic` on a `QueryFlag`, and a shard calls it on its argument
- **THEN** the first is refused with the error of URL state and the second with that of the shard's argument (`TestErrors` case `urlstateset`: `page.templ:40`, `shard.templ:28`)

#### Scenario: In a handler
- **WHEN** a template calls `SetOptimistic` in an `on.Click` handler, or in a literal held in a local that two handlers call
- **THEN** nothing is refused (`TestErrors` case `storedset`: `Allowed`, `later`; `cmd/templstack` `TestSetStoredStateAbroad`, case `an optimistic value of a literal that handlers share`)
