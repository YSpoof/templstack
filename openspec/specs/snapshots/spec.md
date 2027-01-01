# snapshots Specification

## Purpose

Keeps the value of a signal declared with `Snapshot` with its history entry:
it is stored when the visitor leaves the page and restored when back or
forward returns to that entry, so input such as a half-written comment
survives navigation in place as it does a document load's back-forward cache.

## Requirements

### Requirement: Declaring snapshot state
`Snapshot(ctx, key, initial)` SHALL return a signal of the render, of any
value type the codec carries, used like a signal of `State`, whose value is
kept with the history entry. The key SHALL follow the key rule of URL state,
be a constant, and be declared at most once per render; a second declaration
SHALL fail the render with a message that names the key and the way to share
it, one handle, `rx.NewSnapshotState(key, initial)` declared once at package
level, whose `Use(ctx)` declares the same signal and is the key's one
declaration however often a render calls it (capability `url-state`,
requirement "A layout and its pages share a key through one handle"). `templstack generate`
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
- **THEN** generation fails at the second, `page.templ:43:9: Snapshot declares the key "d" a second time in this render (first by Snapshot at 41:10), where the server panics: declare it once and pass the signal, or share it through one handle: var H = rx.NewSnapshotState(KEY, INITIAL) at package level, and H.Use(ctx) in each template` (`internal/templgen` `TestKeyDeclaredTwice`, `testdata/keytwice/page.templ`: `Snapshots`)

#### Scenario: A snapshot and URL state of one key
- **WHEN** a template writes `Query(ctx, "s", 1)` and `Snapshot(ctx, "s", 1)`
- **THEN** generation reports no error (`internal/templgen` `TestKeyDeclaredTwice`: `KindsApart`)

#### Scenario: A layout's snapshot and its page's
- **WHEN** a layout declares `Snapshot(ctx, "draft", "")` and a page under it declares `Snapshot(ctx, "draft", "")`, and another page declares `Query(ctx, "draft", 1)`
- **THEN** generation of the tree fails at the first, `dash.templ:11:9: Snapshot declares the key "draft" that the layout keytree.Layout around it declares too (by Snapshot at .../app.templ:17:14): ...`, and reports no error for the second (`internal/templgen` `TestKeyDeclaredByLayoutAndPage`: `admin-area/dash.templ`, `kinds.templ`)

#### Scenario: A layout's snapshot and its page's through one handle
- **WHEN** `draftState = rx.NewSnapshotState("draft", "")` is declared at package level, a layout and the page under it declare `draftState.Use(ctx)`, and a render calls `draftState.Use(ctx)` twice
- **THEN** generation of the tree reports no error, the render does not panic, and the entry's binding is `["s","draft","shared"]` (`internal/templgen` `TestSharedKeyThroughOneHandle`, `testdata/sharedkeys`; `rx` `TestHandleUsesShareTheKey`)

#### Scenario: A snapshot handle beside a direct Snapshot
- **WHEN** a layout declares `sharedkit.Draft.Use(ctx)` and the page under it declares `Snapshot(ctx, "draft", "")`, or a render calls `draftState.Use(ctx)` and `rx.Snapshot(ctx, "draft", "")`
- **THEN** generation fails at the page, `direct.templ:10:14: Snapshot declares the key "draft" that the layout sharedclash.Layout around it declares too (by sharedkit.Draft.Use at ...app.templ:14:14): ...` ending with `rx.NewSnapshotState(KEY, INITIAL)`, and the render panics naming `rx.NewSnapshotState(KEY, INITIAL)` (`internal/templgen` `TestSharedKeyRefusals`; `rx` `TestHandlePanics`: `snapshot`)

### Requirement: Where snapshot state is declared
Snapshot state SHALL be declared in a page render outside every shard. A
declaration in a shard's own render SHALL fail that render, and the generator
SHALL refuse it in a shard component, with a message that says to declare it
in the page and pass the signal as an argument.

#### Scenario: Declared in a shard
- **WHEN** a shard component declares `Snapshot(ctx, "draft", "")`
- **THEN** generation fails with a message that says to pass the signal as an argument

### Requirement: Snapshot bindings are checked strictly
The browser SHALL treat a signal as snapshot state only from an entry of a
signal table that carries the page's token, or the token of the shard answer
it came with, or from an entry inside a marker that carries that token, and names a key by the rule. It SHALL refuse a second signal
for the same key, unless both bindings are a handle's, `["s", key, "shared"]`,
which are one signal (capability `url-state`, requirement "A handle's
declarations are one signal in the browser"), and an entry that binds a known
signal differently; an entry without a binding SHALL reuse the signal.

#### Scenario: Forged binding
- **WHEN** content placed as data carries a marker or a signal table without the token that binds a signal as snapshot `draft`
- **THEN** that signal is never stored nor restored

#### Scenario: A handle's bindings
- **WHEN** a layout binds `[1,"t","",["s","draft","shared"]]`, its signal is set to `typed`, and the page region binds `["0:0","t","",["s","draft","shared"]]`
- **THEN** the page's binding returns the layout's signal, the table of snapshots holds `draft` once and nothing is reported (`browser/test/urlState.shared.test.mjs`: `a snapshot handle's bindings are one signal too`)

#### Scenario: A direct binding beside a handle's
- **WHEN** a direct binding and a handle's binding of the snapshot `draft` are bound, in either order
- **THEN** the second returns another signal, the table keeps the first's, and one console error says `s draft is bound to another signal` with the way to share (`browser/test/urlState.shared.test.mjs`: `a direct snapshot binding and a handle's of its key: the second is refused with the way to share`)

### Requirement: Values stored when the page is left
When the page on screen is left by a navigation in place to another page, and
when the document is hidden or unloaded, the runtime SHALL store the current
value of each snapshot signal for the history entry of the page on screen,
when that entry is one of the runtime's. Moves that keep the page (fragment
links, navigations that change only URL state) SHALL store nothing.

#### Scenario: Link after typing
- **WHEN** a visitor types `half a comment` into the box bound to `draft` and follows a link to another page in place
- **THEN** the value is stored for the entry left

#### Scenario: A shared snapshot is stored once
- **WHEN** a layout and a page region bind the snapshot `draft` through a handle, the page's is set to `typed` and the entry is stored
- **THEN** the entry's record is written once, with `draft` once (`browser/test/urlState.shared.test.mjs`: `a shared snapshot with two live bindings is stored once, in one write of the entry's record`)

### Requirement: What a snapshot holds
A snapshot SHALL hold the real value of each snapshot signal, never an
optimistic guess shown over it. A kept element's own state and the fields of
a form answered with 422 SHALL NOT be stored unless bound to a snapshot
signal.

#### Scenario: Guess while leaving
- **WHEN** a handler set a guess on `draft` with `SetOptimistic` and the visitor follows a link before the answer
- **THEN** the value stored is `draft`'s value, not the guess

### Requirement: Values restored on back and forward
When back or forward (`ui.Back` included) shows an entry in place, or loads it
as a document that the back-forward cache did not keep, the runtime SHALL set
each snapshot signal of the page from the entry's stored value after the page
is bound, as an ordinary change: texts, fields, shards that take the signal
as an argument and effects that watch it follow. A back or forward in place
SHALL set every live snapshot, a layout's too, shared through a handle or
declared directly, also one the page before changed, to what a document load of
the destination entry would show: the record's value, or the signal's initial
value where the record does not name the key or there is no record (longer than
the bound, dropped as the oldest, of another visitor, or a page a shared cache
may keep). A record names every snapshot bound when its page was left, at its
initial value too. After a document load, a signal the visitor changed since the page was
bound keeps its value.

#### Scenario: Back to the draft
- **WHEN** the visitor of the previous scenario goes back
- **THEN** the page is fetched again and the box shows `half a comment`

#### Scenario: Typing before the restore
- **WHEN** after a document load by back the visitor types into the draft before navigation runs
- **THEN** the typed value is kept and the record's other values are restored

#### Scenario: Back loaded as a document by the runtime
- **WHEN** the page of the entry cannot be shown in place on back and the runtime loads it as a document
- **THEN** the next document restores the entry's values once

#### Scenario: Back from another site
- **WHEN** the visitor leaves for another origin from the box with text and comes back with back, and the page is loaded as a document
- **THEN** the box shows the text

#### Scenario: A layout's snapshots on back in place
- **WHEN** a layout holds the snapshots `draft`, shared with its page through a handle, and `note`, its own; they hold `a1` and `n1`, the visitor follows a link in place to another page, sets them to `b1` and `n2`, and goes back
- **THEN** the first page shows, and the layout's `draft` and `note` hold, `a1` and `n1` (`browser/test/navigate.sharedKey.test.mjs`: `back in place restores the entry's record into the layout's snapshots, shared and its own`)

#### Scenario: Back to an entry without a record
- **WHEN** a layout holds the snapshots `draft`, shared with its page, set to 70000 characters (too long for a record to be kept), and `note`, its own, set to `n1`; the visitor follows a link in place to another page, sets them to `b1` and `n2`, goes back, and then forward
- **THEN** Back shows the first page with `draft`, the page's `draft` and `note` at their initial values, empty, as a document load of the entry shows, and Forward shows `b1`, `b1` and `n2`, the second entry's record (`browser/test/navigate.sharedKey.test.mjs`: `back in place to an entry without a record sets the layout's snapshots to their initial values, as its document load shows`)

#### Scenario: Back and Forward between pages that share a note
- **WHEN** in Chrome the visitor types `a` into the layout's note box on the list page, follows a link in place to About, types `b`, goes Back and then Forward
- **THEN** Back shows `a` in the list's text and in the box, and Forward shows `b` in the about page's text and in the box (`examples/page_modes` `TestSharedSnapshotInTheBrowser`, build tag `e2e`)

### Requirement: Fresh visits start from the server
A link to the page, `ui.Go`, a redirect and a reload SHALL show the server's
values. A reload SHALL remove the entry's stored values.

#### Scenario: Link to the same page
- **WHEN** a visitor left the draft page and follows a link to it again
- **THEN** the box shows the value the server rendered

#### Scenario: Reload
- **WHEN** the visitor reloads the draft page and later comes back to that entry by back or forward
- **THEN** the box shows the value the server rendered both times

### Requirement: Stored values are decoded strictly
The runtime SHALL treat stored values as untrusted: a record that is not
well-formed, belongs to another build, or names another URL than the entry's
SHALL be ignored; a value whose type differs from the declared type or that
does not decode by the codec's strict rules and limits SHALL be ignored alone;
a key the page does not declare SHALL be ignored. Nothing ignored SHALL stop
the page.

#### Scenario: Value of another type
- **WHEN** the stored record holds `draft` as an `int` and the page declares it as `string`
- **THEN** `draft` keeps the server's value and other keys of the record are applied

#### Scenario: Record of another build
- **WHEN** a deploy changed the build since the record was stored
- **THEN** nothing is restored

#### Scenario: Rebuilt program
- **WHEN** the program was rebuilt and restarted, whatever changed, since the record was stored
- **THEN** nothing is restored, since the build names the executable

### Requirement: Pages name their visitor
Every page SHALL name its visitor on the framework's script element
(`data-templstack-visitor`): the first 16 hexadecimal digits of the SHA-256 of
a fixed prefix and the session's id, or of the name `ui.SnapshotVisitor` gave,
absent without either. The digest's first bit SHALL be cleared for a session's
id and set for a name, so the first digit, 0 to 7 or 8 to f, tells which of the
two a tag is compared with (capability `sessions`, "A request of a page is
compared with its request's visitor"). Reading the session for it SHALL NOT
change the answer's headers.

#### Scenario: Page a shared cache may keep
- **WHEN** the application set `Cache-Control: public, max-age=600` before the page's handler and the request carries a session cookie
- **THEN** the page carries the tag `?`, and the runtime stores and restores nothing there and keeps the records

#### Scenario: Own session cookie without a name
- **WHEN** in development mode a page declares a `Snapshot` for a request with cookies but no framework session and no call of `ui.SnapshotVisitor`
- **THEN** the log reports it once, naming `ui.SnapshotVisitor`

#### Scenario: Session of the application's own
- **WHEN** the application's middleware calls `ui.SnapshotVisitor(ctx, id)` with its session's id
- **THEN** the page's tag is the digest of that id

#### Scenario: A name beside the framework's session
- **WHEN** in development mode a render has both a name `ui.SnapshotVisitor` gave and the framework's session
- **THEN** the log reports once that the name replaces the session's visitor

#### Scenario: A session's tag and a name's
- **WHEN** the same text is taken as a session's id and as a name
- **THEN** the two tags differ in the first digit alone, 0 to 7 for the session and 8 to f for the name (`ui` `TestVisitorTagKinds`)

### Requirement: Snapshots belong to one visitor
Each record SHALL carry the tag the page that stored it is of by then, the one
it sends: adopted from an answer or else the one it was rendered with. It SHALL
be restored only into a page of that tag; a page of another person, shown in
place or loaded as a document, SHALL drop every record at once (capability
`client-navigation`, "No page swap for another visitor", says which page shown
in place is the same person's).

#### Scenario: Another visitor in the tab
- **WHEN** visitor A types a draft, signs out, visitor B signs in in the same tab and goes back to the entry
- **THEN** B's page shows the server's value and A's records are gone from the storage

#### Scenario: A page that became a visitor's
- **WHEN** someone signed in on a page of no one that stayed, typed a draft, and goes to another page and back
- **THEN** the draft comes back to a page of theirs and to no other (`browser/test/navigate.snapshot.test.mjs`: `history: a draft of a page that became a visitor's comes back to that one's page`, `history: a draft of a page that became a visitor's comes back to no page of ""`, `history: a draft of a page that became a visitor's comes back to no page of "vb"`, and `api: ...`)

### Requirement: Storage of snapshots
Snapshots SHALL be kept in the tab's session storage, one record per history
entry, at most 65 536 characters per record and 50 records, the oldest dropped
first; a page whose values exceed the limit SHALL store nothing for that entry
and report it once in the console. A write the storage refuses SHALL be tried
again after dropping the oldest records, one by one. When the storage refuses a
record even alone, it SHALL hold no record of that entry, so none older than the
values kept stays behind. Without session storage, or once it refuses a write,
the values SHALL be kept in memory for the document's life; a storage error
SHALL NOT stop a navigation. Both navigation drivers SHALL store and restore
alike.

#### Scenario: Many entries
- **WHEN** a visitor leaves 60 entries of pages with snapshots
- **THEN** records exist for the 50 most recent entries only

#### Scenario: Storage blocked
- **WHEN** session storage throws and the visitor goes back in place
- **THEN** the value is restored from memory

#### Scenario: Storage refuses writes
- **WHEN** the origin's storage is full and the visitor follows a link
- **THEN** the page is shown in place and the value is kept in memory

#### Scenario: A full storage with older records
- **WHEN** five entries have records, the storage has no room for a sixth and another entry is stored
- **THEN** the oldest records are dropped and the new record is stored (`browser/test/snapshot.test.mjs`: `a full storage drops the oldest records and tries again`)

#### Scenario: A refused record leaves no older one
- **WHEN** an entry has a record and the storage refuses its new one
- **THEN** the storage holds no record of the entry and the new value is restored from memory (`browser/test/snapshot.test.mjs`: `a storage that refuses an entry's new record does not keep its old one`)

#### Scenario: A storage that refuses the index
- **WHEN** the storage refuses the list of the entries that have records
- **THEN** it holds no record and the value is restored from memory (`browser/test/snapshot.test.mjs`: `a storage that refuses the index holds no record the index does not name`)

### Requirement: SnapshotVisitor in a directory's middleware
A directory's middleware MAY call `ui.SnapshotVisitor` for every request it
runs on, outside a page's render too: on the resource endpoint, in a page data
request, in a view navigation and on the riders of a procedure's and a form's
answer it SHALL not panic and the answer SHALL be that of the same request
without the call (status, header with no `Set-Cookie`, body), but for what the
visitor check says of a request whose page names another visitor (capability
`sessions`). What the chain of a riding read names SHALL NOT replace the
request's visitor. A view navigation
SHALL name the visitor the page on screen is of by now, so the frame
matches, and one sent from a page of another visitor SHALL be answered as the
page's `GET` navigation. At a live connect the chain SHALL return and leave the
open frame as it is. In a wrapper around `Handler()`, which runs before the
request's record exists, `ui.SnapshotVisitor` SHALL panic, naming itself and
saying that the context belongs to no request the framework serves, before any
answer is written.

#### Scenario: Off a page render
- **WHEN** a resource's chain names the visitor, for the endpoint, a page data request, a view navigation and the riders
- **THEN** each answer equals the same request's without the call, no failure is told (`ui` `TestSnapshotVisitorInChainOutsideARender`)

#### Scenario: Another visitor
- **WHEN** a view navigation is sent as from a page that names no visitor to a page whose chain names one
- **THEN** the answer is the `GET` navigation's (`ui` `TestSnapshotVisitorInChainViewNavigationOfAnotherVisitor`)

#### Scenario: A live connect
- **WHEN** a connection lists a resource whose chain names the visitor
- **THEN** the open frame equals that of the connection without the call (`ui` `TestSnapshotVisitorInChainAtLiveConnect`)

#### Scenario: In a wrapper
- **WHEN** a wrapper around `Assets()` or a page calls it
- **THEN** it panics with `ui.SnapshotVisitor: the context belongs to no request the framework serves`, and nothing was written (`ui` `TestSnapshotVisitorInWrapperPanics`)

### Requirement: A snapshot of an optional value
A snapshot of an optional value (`*string`, `*bool`, `*int`, `*float64`, whose
descriptors are `?t`, `?b`, `?i` and `?f`, capability `typed-values`,
requirement "Optional values travel") SHALL write its entries with the
optional descriptor and the value `null` or the scalar, under the binding
`["s", key]`, and the value of the entry SHALL decode back equal: nil stays
nil, a set value stays set. The runtime SHALL store a nil optional as
`[descriptor, null]`, never dropping it nor turning it into `""`, `0` or
`false`, and a set one as the scalar's wire form; each store SHALL replace the
record of the entry. It SHALL restore each as stored, nil included, over a
signal that is still at its initial value only. An entry whose descriptor
differs from the declared one, or whose value does not decode as the declared
type, SHALL be ignored alone, without an error, the page's other keys being
restored. A signal declared with a plain kind (`string`, `bool`, `int`,
`float64`) SHALL take no `null`, and the stored descriptor decides: a record
of the plain kind is not read by the optional declaration, nor the reverse.

#### Scenario: Entries of optional values
- **WHEN** a snapshot "n" of a nil `*string`, of one set to `a b`, of a nil `*bool` and one set to `true`, of a nil `*int` and one set to `-3`, of a nil `*float64` and one set to `1.5` is declared, and its entry written
- **THEN** the entry is `[0,"DESCRIPTOR",VALUE,["s","n"]]` with the descriptors `?t`, `?b`, `?i`, `?f` and the values `null`, `"a b"`, `null`, `true`, `null`, `"-3"`, `null`, `"1.5"`, and the value decodes to one equal to the initial (`rx` `TestSnapshotOptionalValues`)

#### Scenario: The descriptors differ from the plain ones
- **WHEN** the descriptors of `*string`, `*bool`, `*int`, `*float64`, `string`, `bool`, `int` and `float64` are compared, and `"1.5"` is decoded as `*int`, `null` as `int`, `"x"` as `*bool` and `true` as `*string`
- **THEN** no two descriptors are equal, and each decoding is refused (`rx` `TestSnapshotOptionalValues`)

#### Scenario: Null is stored and restored
- **WHEN** a signal of each optional kind, initially set, is set to `null` and its entry stored, and the page is declared again and restored from it; and when a signal initially `null` is stored and restored
- **THEN** the record holds `{"v":[DESCRIPTOR,null]}`, and the restored signal is `null` in both, with nothing logged (`browser/test/snapshot.optional.test.mjs`: `?t: null is stored and restored as null`, `?b: ...`, `?i: ...`, `?f: ...`, and `...: a nil initial stays null across a restore of null`)

#### Scenario: A set value is stored and restored
- **WHEN** a signal of each optional kind, initially `null`, is set to `a`, `true`, `3` (a BigInt) and `1.5`, stored and restored
- **THEN** the record holds `"a"`, `true`, `"3"` and `"1.5"` with the descriptor, and the restored signal equals the value, with nothing logged (`browser/test/snapshot.optional.test.mjs`: `?t: a set value is stored and restored`, `?b: ...`, `?i: ...`, `?f: ...`)

#### Scenario: Stores of one entry replace each other
- **WHEN** one entry is stored set, then `null`, then set again, each time restored by a fresh page
- **THEN** each restore shows the last stored value (`browser/test/snapshot.optional.test.mjs`: `?t: set then null, and null then set, across stores of one entry`, `?b: ...`, `?i: ...`, `?f: ...`)

#### Scenario: A value moved off its initial
- **WHEN** a record holds `null` for an optional signal and the signal was set by the visitor before the restore
- **THEN** the value the visitor set is kept (`browser/test/snapshot.optional.test.mjs`: `?t: a value moved off its initial is not overwritten, null or not`, `?b: ...`, `?i: ...`, `?f: ...`)

#### Scenario: An entry of another descriptor or form
- **WHEN** a record holds for an optional signal an entry of another descriptor (`["t","a"]` or `["?i","3"]` for `?t`; `["?t","true"]` for `?b`; `["i","3"]` or `["?f","3"]` for `?i`; `["f","1.5"]` for `?f`), or of its own descriptor with a value that does not decode (`["?t",5]`, `["?b","true"]`, `["?i","1.5"]`, `["?i","03"]`, `["?f",1.5]`), and for a plain signal an entry of an optional descriptor (`["?t","a"]`, `["?i",null]`) or a plain one that does not decode (`["t",5]`, `["i","1.5"]`), and another key `w` is stored with `["t","kept"]`
- **THEN** the signal keeps its initial value, `w` is restored to `kept`, and nothing is logged (`browser/test/snapshot.optional.test.mjs`: `?t: a record entry of another descriptor or form is left out alone`, and the same title for `?b`, `?i`, `?f`, `t`, `i`, `b` and `f`)

#### Scenario: A plain declaration takes no null
- **WHEN** a signal of the plain kind `t`, `b`, `i` or `f` finds the entry `[KIND,null]` in its record
- **THEN** it keeps its initial value and nothing is logged (`browser/test/snapshot.optional.test.mjs`: `t: a plain declaration is not restored from null`, `b: ...`, `i: ...`, `f: ...`)

#### Scenario: The plain kind and the optional one
- **WHEN** a record is stored by a page that declares the key as `t` and read by one that declares `?t`, and a record stored by the latter is read by the former
- **THEN** neither restores, each keeps its initial value, and nothing is logged (`browser/test/snapshot.optional.test.mjs`: `a record of the plain kind is not read by the optional declaration, nor the reverse`)

### Requirement: A layout's snapshot across navigations in place
A snapshot a layout declares, directly or through a handle (capability
`url-state`, requirement "A layout and its pages share a key through one
handle"), SHALL keep its live value across a navigation in place to a new entry,
whichever of the server and the browser renders the page, and a page region that
joins a shared snapshot SHALL show its value (capability `url-state`, requirement
"A handle's declarations are one signal in the browser"). A reload of an entry
SHALL start from the initial value, as the requirement "Fresh visits start from
the server" states: the entry's record is dropped on reload.

#### Scenario: The layout's value stays
- **WHEN** a layout holds the snapshots `draft`, shared with the page through a handle, and `note`, its own, both are set, and the visitor follows a link in place to another page
- **THEN** the layout's `draft`, the new page's `draft` and the layout's `note` keep their values (`browser/test/navigate.sharedKey.test.mjs`: `back in place restores the entry's record into the layout's snapshots, shared and its own`, its first half)

#### Scenario: In Chrome, in both navigation modes and after a reload
- **WHEN** the layout's note box is bound to the snapshot handle `note`, the list and about pages show it, and in each of the two modes (the browser renders the navigation, then the server does) `a` is typed in the box on the list page, the visitor follows the link to About and back to List in place, and then to About, types `b`, goes Back, Forward, and reloads
- **THEN** the page reached shows `a` and the box holds `a`, Back shows `a` in the list's text and the box, Forward shows `b` in the about page's text and the box, and the reload shows an empty text and an empty box, with no console error (`examples/page_modes` `TestSharedSnapshotInTheBrowser`, build tag `e2e`)

### Requirement: A page with another visitor's content stores no snapshot
While the page on screen holds another visitor's content (capability
`browser-runtime`, "A page with another visitor's content sends no act"),
leaving it and hiding the document SHALL store no record, and SHALL remove the
record of its entry.

#### Scenario: Leaving such a page
- **WHEN** a page that got another visitor's content is left by a navigation in place
- **THEN** its entry has no record
