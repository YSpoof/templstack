## MODIFIED Requirements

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


## ADDED Requirements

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
