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
`Lazy`) of a field SHALL be held by the focused field alone (a field that
lost the focus got `change`, which made it). On a back or forward (a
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
- **WHEN** a page declares `c8` and `c9`, a local literal `h8` that sets `c8` from `c8.Get()` and one `h9` that does so for `c9`, gives each to `on.Click` by name inside an `if` whose block stops (it holds a `<script>`), and calls `h9()` in a statement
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
`Set`, from a handler or a bound field, SHALL write the address as for any key
and SHALL render nothing and fetch nothing, add no history entry, so a search
field keeps its focus while the visitor types. The address so written SHALL be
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
- **WHEN** the signal of the render key `page` is set to 3 on `/a`, as a handler or a bound field does
- **THEN** 300 ms later the address is `/a?page=3`, no request was made and history holds no new entry, under both drivers (`browser/test/navigate.renderKeys.test.mjs`: `history: a change of a render key's signal writes the address and fetches nothing`, and `api: ...`)

#### Scenario: Back to an entry a field wrote
- **WHEN** a field wrote `page=3`, a render key, to the address of `/a`, the visitor followed a link to `/b` and went back
- **THEN** the address is `/a?page=3`, the page is shown in place with no document load, and the body is the one of `/a?page=3` (`browser/test/navigate.renderKeys.test.mjs`: `history: back to an entry whose render key a field wrote shows its page in place`, and `api: ...`)

#### Scenario: A change of URL state after a field's write
- **WHEN** a field wrote `page=3` to the address, a link to `/b` is followed and its request is still open, and the visitor follows a link to `/a?page=3&add=` where `add` is a followed flag
- **THEN** the request for `/b` is aborted, the address is `/a?page=3&add=` and `add` is set (`browser/test/navigate.renderKeys.test.mjs`: `history: after a field wrote a render key, a change of URL state alone ends a navigation under way`, and `api: ...`)

### Requirement: The generator warns of a Set of a render key
The generator SHALL warn, at each call of `Set` or `SetOptimistic` of the
signal of a render key in the template that writes it, and at each such call
of a signal PARAMETER of a component, once for each render key of the package
that is given to the parameter, directly or through any chain of components
that pass it on, in the order of the templates' names and then their source
(the warning is then that key's, READ being that key's own first use, as `step
in inlineSteps`, and it SHALL say where that key was given, `URL state "KEY"
(given at FILE:LINE:COL)`, FILE being the base name of the template file and
LINE:COL the position of the `Query` call that gives the key to the parameter,
for a chain of components the call that gives it to the first of the chain, so
that two keys given to one parameter, which warn at the same `Set`, are told
apart; a warning at a call that is no parameter SHALL carry no such mention, nor
a parameter given only `State`s any warning), `NAME.Set changes URL
state "KEY", which this page reads where the browser does not follow it (READ):
the address changes but the page is not rendered again; link to the address
instead (a link, a GET form or ui.Go render the page for it), or read NAME
where the browser follows it`, READ being the first use of the key the browser
does not follow (a read as `page.Get()`, a helper call, a block that stops, the
component the signal is given to). When that use is a signal given to a
component the generator does not read (a component of another package or
module, a method or a component value), the warning SHALL instead read
`NAME.Set changes URL state "KEY", which counts as read where the browser does
not follow it, NAME being given to COMPONENT, which the generator does not read
(a component of another package or module, a method or a component value): the
address changes but the page is not rendered again; give that component the
values it shows, read from NAME in this page, instead of the signal, or link to
the address (a link, a GET form or ui.Go render the page for it)`, COMPONENT
being the component as written. When that use is a read in the seed of a
`State` (directly, through a `Derived` or a helper, or in a component), READ
SHALL be that read (`v.Get()`, followed by `in COMPONENT` for a read in a component) and `, the seed of a State`, and the warning SHALL
end instead with `when an Effect keeps that State current, seed it with PEEK,
which the browser does not follow; or seed it with a constant and show a
Derived that chooses between the kept value and the live one`, PEEK being that
read written with `Peek` (`v.Peek()`). Generation SHALL still succeed. A `Set` of a
key whose every use is followed, a `Peek` being none, SHALL NOT warn.

#### Scenario: A handler sets a render key
- **WHEN** a page reads `page.Get()` in a statement and a text and a handler calls `page.Set(2)`
- **THEN** the warning at the call is `app.templ:52:30: page.Set changes URL state "page", which this page reads where the browser does not follow it (page.Get()): the address changes but the page is not rendered again; link to the address instead (a link, a GET form or ui.Go render the page for it), or read page where the browser follows it`, and the handler of a page that reads its key only where the browser follows it, `page.Set(page.Get() + 1)` in `Markup`, has none (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`)

#### Scenario: A key given to a component the generator does not read
- **WHEN** a page declares `sq` as `Query(ctx, "sq", "")`, gives it to `kit.SearchBox` (a component of another package) and a handler calls `sq.Set("")`
- **THEN** the key is a render key and the warning at the call is `uses.templ:135:30: sq.Set changes URL state "sq", which counts as read where the browser does not follow it, sq being given to kit.SearchBox, which the generator does not read (a component of another package or module, a method or a component value): the address changes but the page is not rendered again; give that component the values it shows, read from sq in this page, instead of the signal, or link to the address (a link, a GET form or ui.Go render the page for it)` (`internal/templgen` `TestRenderKeys`, `TestRenderKeyUses`, `testdata/renderkeys/renderkeys.golden`, `testdata/renderkeys/kit/kit.templ`)

#### Scenario: A Set of a parameter
- **WHEN** a page gives `Query(ctx, "step", 1)` to `inlineSteps`, which reads it in a statement and calls `step.Set(2)` in a handler
- **THEN** the warning at the call is `inline.templ:39:30: step.Set changes URL state "step" (given at inline.templ:22:15), which this page reads where the browser does not follow it (step in inlineSteps): the address changes but the page is not rendered again; link to the address instead (a link, a GET form or ui.Go render the page for it), or read step where the browser follows it` (`internal/templgen` `TestRenderKeys`, `TestRenderKeyInline`, `testdata/renderkeys/renderkeys.golden`)

#### Scenario: Two keys given to one parameter, and a chain
- **WHEN** a page gives `Query(ctx, "twoKeysA", "")` and `Query(ctx, "twoKeysB", "")` to `setsParam`, which reads its parameter in a statement and calls `s.Set("x")` in a handler, and another page gives `Query(ctx, "setChain", "")` to `setChain1`, which passes it to `setChain2`, which passes it to `setChain3`, which reads it in a statement and calls `s.Set("x")`
- **THEN** the `Set` of `setsParam` warns twice, `warns.templ:41:30: s.Set changes URL state "twoKeysA" (given at warns.templ:35:13), which this page reads where the browser does not follow it (s.Get() in setsParam)` and the same for `"twoKeysB"` `(given at warns.templ:36:13)`, and the `Set` of `setChain3` once, `warns.templ:59:30: s.Set changes URL state "setChain" (given at warns.templ:46:13), which this page reads where the browser does not follow it (s.Get() in setChain3 in setChain2 in setChain1)` (`internal/templgen` `TestRenderKeyParamWarnings`, `testdata/renderkeyshapes/warns.templ`)

#### Scenario: A parameter given only States
- **WHEN** a component `setsStates` reads a signal parameter in a statement, binds it with `Bind` and calls `Set` on it, and its two calls give it `State`s
- **THEN** no warning is written for it (`internal/templgen` `TestRenderKeyParamWarnings`, `testdata/renderkeyshapes/warns.templ`: `StatesOnly`, `setsStates`, no warning of that file at its lines)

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
goes on and shows the entry, or fails and loads it. Two limits stand: a write of URL state without a navigation, by a
field bound to a `Query` signal or by `Set`, leaves the flash on screen, and so
does a click on a link to a fragment of the page, which moves within it.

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

### Requirement: The generator warns of a field bound to a render key
The generator SHALL warn, at each call of `Bind`, `BindAt`, `BindField` or
`BindGroup` whose signal is directly the signal of a render key (a bind of
another expression does not warn), or a signal parameter of a component, once
for each render key given to the parameter, directly or through any chain of
components that pass it on (as for `Set`, requirement "The generator warns of a
Set of a render key", the warning at a parameter saying where the key was given:
`URL state "KEY" (given at FILE:LINE:COL)`), `NAME is bound to a field, and URL state
"KEY" is read where the browser does not follow it (READ): typing changes the
address but the page is not rendered again, so that read keeps the old value;
read NAME where the browser follows it, or submit the field in a GET form
(name="KEY"), which renders the page again`, READ being the first use of the
key the browser does not follow. When that use is a signal given to a component
the generator does not read, the warning SHALL instead read `NAME is bound to a
field, and URL state "KEY" counts as read where the browser does not follow it,
NAME being given to COMPONENT, which the generator does not read (a component
of another package or module, a method or a component value): typing changes
the address but the page is not rendered again; give that component the values
it shows, read from NAME in this page, instead of the signal, or submit the
field in a GET form (name="KEY"), which renders the page again`. When that use
is a read in the seed of a `State` (directly, through a `Derived` or a helper,
or in a component), READ SHALL be that read (`v.Get()`, followed by `in COMPONENT` for a read in a
component) and `, the seed of a State`, and the warning SHALL end instead with `when an Effect keeps that State
current, seed it with PEEK, which the browser does not follow; or seed it with
a constant and show a Derived that chooses between the kept value and the live
one`, PEEK being that read written with `Peek` (`v.Peek()`). Generation SHALL still succeed. A field
bound to a key whose every use is followed, a `Peek` being none, SHALL NOT
warn.

#### Scenario: A field bound to a key read in a statement
- **WHEN** a page binds a field with `<input { Bind(q)... }/>` and reads `{{ term := q.Get() }}`, `q` being `Query(ctx, "bq", "")`
- **THEN** the warning at the `Bind` is `uses.templ:107:11: q is bound to a field, and URL state "bq" is read where the browser does not follow it (q.Get()): typing changes the address but the page is not rendered again, so that read keeps the old value; read q where the browser follows it, or submit the field in a GET form (name="bq"), which renders the page again` (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`)

#### Scenario: A field bound to a key that seeds a State
- **WHEN** a page binds a field to `q`, `Query(ctx, "search", "")`, whose `Derived` `v` seeds the `State` of `Results` with `v.Get()`
- **THEN** the warning at the `Bind` is `peek.templ:61:11: q is bound to a field, and URL state "search" is read where the browser does not follow it (v.Get() in Results, the seed of a State): typing changes the address but the page is not rendered again, so that read keeps the old value; when an Effect keeps that State current, seed it with v.Peek(), which the browser does not follow; or seed it with a constant and show a Derived that chooses between the kept value and the live one` (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`, `testdata/renderkeys/peek.templ`: `Search`)

#### Scenario: A field bound to a key given to a component the generator does not read
- **WHEN** a page binds a field to `tq`, `Query(ctx, "tq", "")`, and gives `tq` to `kit.SearchBox`, a component of another package
- **THEN** the warning at the `Bind` is `once.templ:29:11: tq is bound to a field, and URL state "tq" counts as read where the browser does not follow it, tq being given to kit.SearchBox, which the generator does not read (a component of another package or module, a method or a component value): typing changes the address but the page is not rendered again; give that component the values it shows, read from tq in this page, instead of the signal, or submit the field in a GET form (name="tq"), which renders the page again` (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`, `testdata/renderkeys/once.templ`: `Typed`)

#### Scenario: A Bind or a BindGroup of a parameter
- **WHEN** a page gives `Query(ctx, "bindParam", "")` to `bindsParam`, which reads its parameter in a statement and writes `<input { Bind(s)... }/>`, and `Query(ctx, "bindGroupParam", "")` to `groupsParam`, which writes `<input type="radio" { BindGroup(s, "a")... }/>`
- **THEN** each warns once at the call, `warns.templ:18:11: s is bound to a field, and URL state "bindParam" (given at warns.templ:13:14) is read where the browser does not follow it (s.Get() in bindsParam)` and `warns.templ:29:24: s is bound to a field, and URL state "bindGroupParam" (given at warns.templ:24:15) is read where the browser does not follow it (s.Get() in groupsParam)`, as far as the `):` that ends the use (`internal/templgen` `TestRenderKeyParamWarnings`, `testdata/renderkeyshapes/warns.templ`)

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
`DIR: note: N keys of URL state in M templates are render keys: a link, a GET
form or a history move that changes one renders the whole page again;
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

#### Scenario: A note for a package with render keys
- **WHEN** `templstack generate a b` runs over a package `a` with a key read in a statement and a key that seeds a `State` with `Get`, in one template, and a package `b` whose key seeds a `State` with `Peek` and is followed by an `Effect`
- **THEN** the exit status is 0 and standard error holds the one line `a: note: 2 keys of URL state in 1 template are render keys: a link, a GET form or a history move that changes one renders the whole page again; templstack generate -explain lists each with the use that makes it one` (`cmd/templstack` `TestRenderKeysNote`)

#### Scenario: The note in development
- **WHEN** `templstack dev` generates a package with one render key twice with no change, and then again after a second key became a render key
- **THEN** standard error holds the note for `1 key` once, and after the third generation the note for `2 keys` (`cmd/templstack` `TestDevRenderKeysNoteOnChange`)

#### Scenario: A tree left unwritten
- **WHEN** `templstack generate` runs over a route tree in which one package has a render key and another fails with `undefined: missing`
- **THEN** the exit status is 1, standard error holds the error and no note (`cmd/templstack` `TestRenderKeysNoteOnlyWritten`)

#### Scenario: Marking
- **WHEN** `templstack generate -mark` runs over a module with a page that has a render key
- **THEN** the exit status is 0 and the note is printed once, after `generating again` (`cmd/templstack` `TestMarkRenderKeysNoteOnce`)

### Requirement: The page's State is kept across a navigation that changes a render key
A navigation that changes a render key and stays on the
same page SHALL keep the value of each `State` and `LiveState` of the page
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
selection, by `id`, SHALL stay as they are on a refresh; the scroll SHALL go to
the top unless the link says `data-templstack-noscroll`. A navigation to another
page SHALL keep none of it. After a write of URL state (`page.Set(2)` writes the
address and renders nothing) the address the navigation changes SHALL be
compared with the address as written.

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
(the scroll, the refs and the text of a field that is not bound SHALL NOT, and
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
- **WHEN** a handler sets the render key `page` to 2 (the address is written, nothing is rendered) and a link then goes to `?page=1`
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
