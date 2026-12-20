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
key.

#### Scenario: Reserved form
- **WHEN** a template declares `Query(ctx, "_form", "")`
- **THEN** generation fails and names the key rule

#### Scenario: Key declared twice
- **WHEN** a layout and its page both declare `Query(ctx, "q", "")`
- **THEN** the render fails with a message naming `q`

#### Scenario: A flag and a value on one key
- **WHEN** a page declares `Query(ctx, "add", "")` and `QueryFlag(ctx, "add")`
- **THEN** the render fails with a message naming `add`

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
type. It SHALL refuse a second signal bound to the same key and an entry
that binds a known signal differently; an entry without a binding SHALL
reuse the signal as it is.

#### Scenario: Forged binding
- **WHEN** content placed as data carries a marker or a signal table without the token that binds a signal to `q`
- **THEN** the address bar never follows that signal

#### Scenario: Shard content
- **WHEN** a shard rendered again writes the entry of its argument `q` without a binding
- **THEN** `q` stays bound to the URL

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
keys, none of them a render key (requirement "Render keys"), SHALL add a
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
`QueryFlag` call with a constant key, declared by a `{{ }}` statement (`{{ page
:= Query(...) }}` or `{{ var page = Query(...) }}` alike), is a render key
unless EVERY use of its signal is one the browser follows. The browser follows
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
given to a component that does not follow every use of its parameter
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
such a value, which is one more use of it. The generator SHALL write a render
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
navigation in place, so it resets what a fresh load resets: the page's
`State`, an open dialog, a half-typed field that is not bound and the focus;
a change of a key whose every use is followed keeps them. These limits stand: a
signal given to a component of another package is conservatively a render key;
`Set` or `Bind` of the signal inside a component that received it does not
warn; a statement of a layout read with a reused frame is not rendered again;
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
whether the server renders the navigation (the default) or the page's view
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
- **WHEN** a visitor arrives by clicks at `/list` (`page` and `q` read in a statement), follows the pager to 2 and to 3, goes back and forward, searches with a GET form, follows the pager of the search and goes back, loads `/list?page=1` as a document, follows the pager to 2 and writes the order select (a `Query` key read in markup) to `za`; at `/wizard` (`step` read in a statement) follows steps 2, 3, goes back, forward and follows step 1; and at `/mixed` (`v` read in a text and in a statement) follows `b`, `c`, goes back, forward and follows `a`, in both navigation modes
- **THEN** after each step the region text, the title, the current-link marks and the field values equal those of a fresh load of the address, in a tab of its own browser context (`browser/e2e/freshload` `TestFreshLoad`: `server` and `views`, pages `list`, `wizard` and `mixed`, steps `arrive again`, `pager 2`, `pager 3`, `back`, `forward`, `search e`, the GET form, `pager 2 of the search`, `back to the search`, `load page 1`, `pager 2 after the load`, `order Z to A`, `step 2`, `step 3`, `step 1`, `b`, `c`, `a`: every step compared, none skipped)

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
signal of a render key in the template that declares it, `NAME.Set changes URL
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
being the component as written. Generation SHALL still succeed. A `Set` of a
key whose every use is followed SHALL NOT warn.

#### Scenario: A handler sets a render key
- **WHEN** a page reads `page.Get()` in a statement and a text and a handler calls `page.Set(2)`
- **THEN** the warning at the call is `app.templ:52:30: page.Set changes URL state "page", which this page reads where the browser does not follow it (page.Get()): the address changes but the page is not rendered again; link to the address instead (a link, a GET form or ui.Go render the page for it), or read page where the browser follows it`, and the handler of a page that reads its key only where the browser follows it, `page.Set(page.Get() + 1)` in `Markup`, has none (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`)

#### Scenario: A key given to a component the generator does not read
- **WHEN** a page declares `sq` as `Query(ctx, "sq", "")`, gives it to `kit.SearchBox` (a component of another package) and a handler calls `sq.Set("")`
- **THEN** the key is a render key and the warning at the call is `uses.templ:135:30: sq.Set changes URL state "sq", which counts as read where the browser does not follow it, sq being given to kit.SearchBox, which the generator does not read (a component of another package or module, a method or a component value): the address changes but the page is not rendered again; give that component the values it shows, read from sq in this page, instead of the signal, or link to the address (a link, a GET form or ui.Go render the page for it)` (`internal/templgen` `TestRenderKeys`, `TestRenderKeyUses`, `testdata/renderkeys/renderkeys.golden`, `testdata/renderkeys/kit/kit.templ`)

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
another expression does not warn), `NAME is bound to a field, and URL state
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
field in a GET form (name="KEY"), which renders the page again`. Generation
SHALL still succeed. A field bound to a key whose every use is followed SHALL
NOT warn.

#### Scenario: A field bound to a key read in a statement
- **WHEN** a page binds a field with `<input { Bind(q)... }/>` and reads `{{ term := q.Get() }}`, `q` being `Query(ctx, "bq", "")`
- **THEN** the warning at the `Bind` is `uses.templ:107:11: q is bound to a field, and URL state "bq" is read where the browser does not follow it (q.Get()): typing changes the address but the page is not rendered again, so that read keeps the old value; read q where the browser follows it, or submit the field in a GET form (name="bq"), which renders the page again` (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`)
