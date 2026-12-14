# Design

## Context

A navigation in place releases the page's owner and binds the destination
with a fresh signal registry (`boot`, `browser/runtime.js`); back and
forward fetch the page again. The Navigation API driver knows each entry by
`NavigationHistoryEntry.key`, which the browser keeps across reloads and
returns from other documents within the tab. The History driver writes its
own key into the state of its entries (`{ templstack: { key, scroll } }`),
which also survives reloads; entries the application makes carry no mark
(`app` keys in memory only). History state is bounded by the browsers
(Firefox 16 MiB per entry, Safari less) and shared with the application's
own state. `add-url-state` adds a fourth member to signal entries,
`["q", KEY, INITIAL]`, the key rule `stateKeys` and the table
`signalBindings`.

Built since this was first written:

- `add-url-state`: `browser/urlState.js` holds the bindings of the page on
  screen per document, one key space per kind; kind `s` (`["s", KEY]`) is
  already accepted and checked there (one signal per key, one binding per
  signal). `wire.js` only hands the fourth member over; it stays untouched
  here.
- `add-optimistic`: a signal has a shown value (`get()`) and a real value
  (`value()`).
- `add-keep-navigation`: kept elements are carried across a swap.
- The build check (`browser/stale.js`): the build changes with every
  executable, not only with the runtime modules.
- `add-forms`: a form answered with 422 shows the fields the visitor typed.
- `runtime.js` is near its size limit and being split by another unit: the
  restore after a document load runs where navigation installs
  (`createPages`), which `boot` starts once the page is bound.
- `examples/hello` is being retired: the example is `examples/snapshots/`,
  the browser test one of its own in `browser/`.

Status: the five open questions are decided as recommended; the
corrections against the built code are folded into decisions 3, 4, 6, 7 and
the new decision 11.

## Goals / Non-Goals

**Goals:** input survives back and forward in place, as it survives the
browser's back-forward cache for documents; one declaration; stored values
are untrusted input; bounded storage; both drivers alike.

**Non-Goals:** restoring after a reload, persistence across tabs or
sessions, snapshots of anything but signals.

## Decisions

### 1. The form: a variant of `State`

```templ
{{ draft := Snapshot(ctx, "draft", "") }}
<textarea { Bind(draft)... }></textarea>
```

`Snapshot[T any](ctx context.Context, key string, initial T) Signal[T]`,
package `rx`; `T` any value type the codec carries. It returns a plain
`Signal[T]`.

Rejected: `@Snapshot("draft", draft)` beside a `State`. Two lines, a marker
that needs a place in the markup (not inside `textarea` or `title`), and a
signal could be marked twice or after it was captured. The variant puts the
binding where the signal is created, as `Query` does.

### 2. Keys and place

Keys follow `stateKeys` (`add-url-state`): an ASCII letter, then letters,
digits, `-`, `_`, `.`, at most 32 bytes, a constant. One declaration per key
per render (panic naming the key otherwise). Not in a shard's own render
(panic and generator error, as `Query`): a shard rendered again declares its
signals anew from the values sent, so a key could meet a second signal the
page already bound, and nothing on the server could see it. A snapshot
signal passed to a shard as an argument works.

### 3. The binding in the payload

Every entry of the signal carries `["s", KEY]` as its fourth member, checked
as `add-url-state` checks `q`: inside tokened markers only, the key by the
rule, one signal per key and page, an entry binding a known signal
differently refused, an entry without a binding reusing the signal. The
registry is `add-url-state`'s (`browser/urlState.js`, kind `s`), which
`browser/snapshot.js` reads; `wire.js` needs no change.

### 4. When values are stored

For the current history entry, when it is one of the runtime's (not an
entry the application made with `pushState`):

- just before the page on screen is swapped by a navigation in place (in
  `show`, before `swapPage`), for the entry whose page is on screen, which
  each driver tracks (`shownKey`; the Navigation API driver records the key
  at each show, since `navigation.currentEntry` already names the
  destination then);
- on `pagehide`, for a document unload or the back-forward cache.

Not stored: moves that keep the page (fragment links, URL-state navigations
of `add-url-state`). A page without snapshot signals stores nothing and
removes the entry's old record, if any. Values equal to the server's initial
value are stored too: the visitor may have cleared a field on purpose. The
stored value is the real one (`value()`), never an optimistic guess. A kept
element's own state (`data-templstack-keep`: a playing video, an unbound
field) is not snapshotted: it is carried by keep, or stays as it is. A
form's fields after a 422 answer (`add-forms`) are stored only where they
are bound to a snapshot signal.

### 5. Where: `sessionStorage`, keyed by entry, both drivers

Record key `templstack:snapshot:` + entry key; value JSON:
`{"build":"BUILD","url":"/edit?id=3","values":{"draft":["t","half a
comment"]}}`, the URL without fragment, each value as `[TYPE, encoded]` in
the codec's form (`encodeValue`). An index record `templstack:snapshots`
lists the entry keys, oldest first.

Rejected: history state. Both drivers would differ (the Navigation API
driver cannot write the entry being left once the destination committed;
`navigation.updateCurrentEntry` writes only the current one), the size
counts against the application's own state, and the History driver merges
into state it does not own. Rejected: `localStorage`. A snapshot belongs to
one tab's history; another tab or a later session must not see it.

Without `sessionStorage` (blocked, or throwing), a `Map` in memory holds the
records for the document's life: restoring in place works, after a document
load nothing is restored.

### 6. When values are restored

- A page shown in place by back or forward (`ui.Back` included): after its
  bindings started, the record of the destination entry is read and each
  snapshot signal of the page whose key it holds is set.
- A document loaded by back or forward (`performance` navigation type
  `back_forward`) and not restored from the back-forward cache: the same,
  for the current entry, when navigation installs (`createPages`, which
  `boot` starts after it bound the page). A page without navigation in place
  (no build or page list) restores nothing.
- Never on a fresh visit (another entry key, no record), on a link to the
  page, on `ui.Go`, nor after a reload (type `reload`), which removes the
  entry's record (open question 2).

Restoring is an ordinary change of the signals: texts, attributes and bound
fields follow, shards that take them as arguments render again, effects that
watch them run once (open question 5).

### 7. Strict decoding

The record is untrusted: another script of the origin, an extension or an
older build may have written it. On restore: JSON parse in a `try`; exactly
the members `build`, `url`, `values`; `build` equal to the page's build;
`url` equal to the entry's URL without fragment (a redirect met on the
traversal shows another page: nothing applies). Since the build changes with
every executable, a deploy, and every rebuild in development, drops all
snapshots: documented; each value a pair `[TYPE,
v]` whose `TYPE` equals the signal's declared descriptor and whose `v`
decodes by `decodeValue` (limits of `browser/testdata/limits.json` on depth
and elements). A key the page does not declare is ignored; a value that
fails is ignored alone. In development each ignored part is reported once.
The shapes are pinned by `browser/testdata/snapshots.json` (record text,
declared keys and types, page build and URL, values applied), JavaScript
only.

### 8. Limits

A record's JSON text at most 65 536 characters: a page whose values exceed it
stores nothing for that entry and reports once in the console. At most 50
records; the oldest is dropped first. A write that fails on the quota drops
the oldest records one by one and retries, then gives up and reports once.
Both numbers go into `browser/testdata/limits.json` as `snapshotBytes` and
`snapshotEntries`, read by node tests (the server has no part).

### 9. Security

What a snapshot stores sits in the tab's `sessionStorage` until the tab
closes, readable by any script of the origin. The docs say: never a password
or a secret; a restored value is visitor input, to be validated by whatever
the server does with it, as for `Query`.

Records belong to one visitor (review finding 1): the page names its visitor
on the script element, `data-templstack-visitor`, the first 16 hex digits of
SHA-256("templstack snapshot\x00" + id), id the session's id (SHA-256 of the
token) as `Session` sees it at that point of the render, or the name
`ui.SnapshotVisitor` gave (an application's own session cookie); absent
without one. The tag is read without `ReadSession`, so headers stay; the head
digest leaves it out, so one visitor's page replaces another's in place. A
record carries the tag and is restored only into a page of the same tag; the
tab keeps one tag for all its records (`templstack:snapshotVisitor`), and a
page of another tag, shown in place or at boot, drops them all. A header that
tells the runtime to clear was considered and left out: it is lost across a
redirect, which `fetch` follows, and never seen by a document load; the tag
covers both.

A page a shared cache may keep carries the unknown tag `?` (audit finding
1): Page reads the `Cache-Control` the application set before the render
(page code cannot reach the answer), and one without a bare `private` or
`no-store` makes the tag `?` whatever the session, so no visitor's tag is
served to others. The runtime stores and restores nothing on such a page and
keeps the records; an absent tag keeps its meaning, no session, which drops
them. A header rewritten after the render is not decidable here; the docs
say to set it before the page's handler.

The digest is not keyed with a secret (audit finding 2): a per-process
random key would give each server of a deployment, and each restart, another
tag for the same session, so a record stored behind one server would never
restore behind another, and every restart would drop all drafts. The docs
require instead an id bound to the session and not guessable (a session id,
never a user id or an email), whose unsalted digest reveals nothing.

The tag follows the cookie (audit finding 7): a session ended only in the
application's store leaves it; the docs tell a guard that finds the id
unknown to call `ui.EndSession` or `ui.SnapshotVisitor(ctx, "")`. In
development mode a page with a snapshot, for a request with cookies but no
framework session and no `SnapshotVisitor` call, is reported once in the
log (`warnVisitor`, after the render, where the declared keys are known).
The generator does not refuse a snapshot bound to a password field: telling
it needs data flow from the `Snapshot` call to the `Bind` spread, beyond the
binding check; the docs forbid it.

### 11. Placement in the code

`browser/snapshot.js` holds the records (store, restore, drop, index,
limits, quota, memory fallback, strict decoding). `navigatePage.js` stores
before `swapPage` in `show` and restores after the new page started, when
the driver says the navigation is a traversal; it also restores at install
for a document loaded by back or forward and drops on a reload. The drivers
tell which entry is on screen: the History driver's `shownKey` for its own
entries, the Navigation API driver's key recorded at each show.

### 10. Tests

Go: `Snapshot` in a page, twice (panic), in a shard (panic and generator
error), the fourth member in a golden page. Node: binding checks; store on
show and on `pagehide`; restore on traversal under both fakes and on a
document `back_forward`; no restore on reload, link or `ui.Go`; the record
table; limits and quota with a fake storage; memory fallback. Headless
Chrome, once per driver, in a test of its own in `browser/`: type a draft,
follow a link, back shows the draft, forward and back again, reload clears
it.

## Risks / Trade-offs

- [Effects run on restore] An autosave effect saves the restored draft
  again. → Documented; usually what the author wants.
- [Stale records] Records of entries no longer in history stay until the
  bound drops them. → Bounded at 50.
- [Shared computer] A draft stays in the tab until it closes. → Documented
  in `docs/security.md`.
- [Order] Needs `add-url-state` groups 1 and 3 (key rule, binding member).

## Migration Plan

Additive. Templates that use `Snapshot` need `templstack generate`.
Rollback: remove `Snapshot`; stored records are ignored and expire with the
tab.

## Open Questions

All five are decided as recommended.

1. **Form: `Snapshot(ctx, key, initial)` or a marker beside a signal?**
   Recommended: the constructor, for the reasons of decision 1. Affects:
   "Declaring snapshot state".
2. **Restore after a reload?** Options: no, and drop the record; yes.
   Recommended: no. A reload is the visitor asking for the server's state;
   Chrome does not restore form input on reload either. Affects: "Fresh
   visits start from the server".
3. **Restore after a document loaded by back or forward?** Options: yes;
   only in place. Recommended: yes. It is the same entry reached the same
   way, and the browser's own cache restores such a page when it can.
   Affects: "Values restored on back and forward".
4. **Snapshot in a shard: refused, or allowed with the browser refusing a
   second signal for a key?** Recommended: refused, as `Query`. Affects:
   "Where snapshot state is declared".
5. **Do effects run on restore?** Options: yes, as any change; no, the
   values set before binding as if the server rendered them. Recommended:
   yes. The server did not render them, so shards and effects must see the
   change; the second option needs the kept-value machinery of shards for
   every binding. Affects: "Values restored on back and forward".
