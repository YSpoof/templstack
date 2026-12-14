# Design

## Context

A signal is created by `State(ctx, v)` (`rx/signal.go`) with an identity
that is unique within its render: an integer outside shards, `INSTANCE:n`
inside one. The browser learns a signal only from the capture payloads of
markers, entries `[id, TYPE, value]`; the first entry of an identity creates
it in the page's registry (`decodeSignal`, `browser/wire.js`), later ones
reuse it and ignore their value. A navigation in place releases the page's
owner and starts a fresh registry (`boot`, `browser/runtime.js`). The page
list matches paths only (`matchesPage`); the query plays no part in deciding
whether a URL is a page. The head digest is per response: two URLs of one
page with another query have the same digest whenever the layout is the same.
So today a link to `/search?q=b` on `/search?q=a` fetches the page and swaps
the body; a link to exactly the current URL reloads it in place, replacing
the entry. The prefetch cache is keyed by the URL without fragment, query
included. The History driver keeps `shownUrl` (URL without fragment) and
notes by URL; the Navigation API driver maps entry keys to that URL.

Built since this was first written: `add-navigation-hooks` (the leave guard,
`go(to, { replace, external, redirect })`, GET forms taken on the window,
replacing links and GET forms started by the Navigation API driver itself
with `navigation.navigate`, the stub `onlyUrlState` that `prefetches` and
`mayGo` in `browser/navigatePage.js` already call); `go`/`follow` resolve to
`false` on a refusal; `ui.Request(ctx)` gives the request in a render, and
`render.Context.ShardRender` marks a shard rendered on its own; `Bind` takes
`Debounce` and `Lazy`; the development list `browser/debug.js`. `wire.js` is
at its size limit (780 lines) and `runtime.js` near it: the new browser code
lives in `browser/urlState.js`. `add-snapshots` (designed) reuses the key
rule and the binding member of this change. `add-optimistic` (being built)
gives signals a shown value (`get()`) and a real one (`value()`).

Status: the five open questions are decided as recommended; the corrections
against the built code are folded into decisions 3, 5, 6 and 7 and the new
decision 9.

## Goals / Non-Goals

**Goals:** one declaration that makes a signal shareable, reloadable and
undoable by back; the server render is the URL's state; strict decoding of
what the URL holds; no fetch for a change the page can show itself.

**Non-Goals:** composite values in the URL, path parameters, one entry per
keystroke, URL state declared inside a shard's own render.

## Decisions

### 1. The form

```templ
{{ q := Query(ctx, "q", "") }}
{{ page := Query(ctx, "page", 1) }}
<input type="search" { Bind(q)... }>
@results(q, page)
```

`Query[T int | float64 | string | bool](ctx context.Context, key string,
initial T) Signal[T]`, package `rx`. It returns the same `Signal[T]` as
`State`, so `Bind`, `Derived`, `Effect`, handlers and shard arguments need
nothing new. One name.

Rejected: a marker beside a `State` (`@InURL("q", q)`). Two lines for one
idea, and the server's initial value must be known when the signal is
created, before any marker renders.

### 2. Keys

A constant string: an ASCII letter, then ASCII letters, digits, `-`, `_` and
`.`, at most 32 bytes. Case counts. The leading letter keeps `_`-prefixed
keys for the framework (`_form` of `add-forms`). The rule is shared with
`add-snapshots` as `stateKeys` in `browser/testdata/names.json`, read by the
generator's tests, the render's and the runtime's. Two `Query` with one key
in one render panic with `Query: key "q" declared twice in this page; declare
it once and pass the signal`; the render fails as for any panic.

### 3. Where it may be declared

In a page render, layouts and components included, outside every shard: the
identity has no instance. In a shard's own render (`ui.NewShard*` content,
rendered with the page or again on its own) `Query` panics with `Query
declares URL state inside shard NAME; declare it in the page and pass the
signal as an argument`, and the generator reports the same where it sees a
`Query` in a shard component (`internal/templgen/shards.go`). Reason: a
shard rendered again is a `POST` to `/_templstack/shard/NAME` that carries
no page URL, and a shard's signals restart from the values sent, so the URL
would not be the source; as an argument the signal re-renders the shard on
change, which is what a search needs. The render detects it as `State`
does: the identity `render.NextState` gives has an instance inside a shard's
scope, in the page render and in a shard rendered on its own
(`render.Context.ShardRender`). Outside a page render (a context from
`ui.NewContext` without a request) the initial value is used.

### 4. Text forms and parsing, one table

| Type | Text | Refused (initial used) |
| --- | --- | --- |
| `string` | any, decoded | over the length limit |
| `int` | canonical decimal, 64-bit | `+5`, `05`, `-0`, `1e3`, empty |
| `float64` | the codec's text (`1.5`, `-0`, `NaN`, `Infinity`) | `1.50`, `.5`, `1e400`, empty |
| `bool` | `true`, `false` | `1`, `True`, empty |

The query is parsed by one rule on both sides: split on `&`; a pair splits
at its first `=` (no `=`: empty value); `+` is a space; percent escapes
decode as UTF-8. A pair with a malformed escape, invalid UTF-8 or a `;` is
skipped, as Go's `url.ParseQuery` skips it. The key must occur in exactly one
pair; a repeated key gives the initial value (the sender is not this
runtime, and picking one would be a guess). Values over `queryValueBytes`
(1024 bytes of decoded UTF-8, in `browser/testdata/limits.json`) give the
initial value. Writing uses form encoding: letters, digits and `*-._`
literal, space as `+`, the rest percent-encoded. `browser/testdata/query.json`
pins parse (`raw query, key, type, initial -> value`) and write (`type,
value -> text`) for Go (`internal/render/query.go`) and JavaScript
(`browser/urlState.js`). `URLSearchParams` is not used for parsing: it
accepts malformed escapes as literal text, which Go refuses.

Invalid values are never an error: the URL is the visitor's input, and an
error page for `?page=x` helps nobody. The address keeps the invalid text
until the signal is written (decision 6).

### 5. The payload entry carries the binding

A signal entry of URL state has a fourth member: `[id, TYPE, value, ["q",
KEY, INITIAL]]`, `INITIAL` encoded as the value. The binding kinds (`q`
here, `s` for `add-snapshots`, whose member is `["s", KEY]`) are pinned as
`signalBindings` in `browser/testdata/markers.json`. Keys form one space per
kind (a URL key and a snapshot key may be the same text), and a signal has
at most one binding: a second binding on one signal is refused. `wire.js`
only lets `decodeSignal` take the fourth member and hands it to
`browser/urlState.js`, which checks it, keeps the page's registry per
document (released with the page's owner, `ctx.page`) and serves
`add-snapshots` the same way. Every entry the page render writes for the
signal carries it, inside markers that carry the token, so data cannot bind
a signal to the URL. The browser checks it strictly: a scalar `TYPE`, a key
of the key rule, `INITIAL` decoding as `TYPE`; the first entry registers the
binding in the page's URL-state table; a second signal with the same key, or
a later entry of the same identity with another binding, is refused (the
binding is skipped, reported once). An entry without a fourth member reuses
the signal as it is: a shard's new content writes the argument's entries
without it.

Rejected: a separate comment marker per declaration. A `{{ }}` statement
renders nothing, and a marker would need a place in the markup.

### 6. Writing back: replace, after 300 ms

A change of a URL-state signal schedules one write 300 ms after the last
change (`queryWriteDelay`, JavaScript only). The write computes the URL: the
pair of each key is set in place (the first occurrence, later duplicates
removed) or appended, and removed when the value equals the initial value;
other pairs keep their exact text and order; the fragment stays. A URL equal
to the current one writes nothing. The write replaces the current entry,
never pushes: typing must not fill the history; links push (decision 7).

The write goes through the driver, `replaceAddress(url)`, so the entry stays
the runtime's: the History driver merges its mark (`remark`) and updates
`shownUrl` and its notes; the Navigation API driver updates `shownUrl` and
its entry map before calling `history.replaceState(history.state, "", url)`,
whose `navigate` event it does not intercept.

From the start of a navigation in place (`begin`) until it ends (`end`),
nothing is written: a write would abort an ongoing Navigation API
navigation, or put this page's value into the destination's URL. A change
made meanwhile is written once the navigation was cancelled or refused and
the page stays. A pending write is flushed at once when the runtime starts a navigation (a
click, a submit, `go`) and on `pagehide`, and dropped when the entry changes
under it (back or forward): writing after the traversal would rewrite the
wrong entry. A value longer than the limit is not written (one console
error per key); the signal keeps it. Writes are also at least a second apart (`queryWriteGap`), so a value that
keeps changing every few hundred ms stays far below the browsers' rate limits
on `replaceState` (Safari throws after 100 calls in 30 seconds); a write the
browser refuses anyway is caught and reported once.

A field bound with `Bind(q, Debounce(...))` writes the signal after its own
delay; the 300 ms write delay starts then. Documented, not compensated. With
optimistic writes (`add-optimistic`), the URL gets the real value
(`value()`), never the shown one: a guess must not travel in a link.

Rejected: push per change (history floods); throttle with a leading write
(the first keystroke makes an entry state nobody wants); writing on blur
(a reload loses the last term).

### 7. Navigations that change only URL state

A navigation changes only URL state when the destination has the shown
page's origin and path, has no fragment, differs from the current URL, and
equals it once the page's URL-state keys are removed from both (other pairs
compared as text, in order). Pure function `onlyUrlState(destination,
current, keys)` in `browser/urlState.js`, pinned by
`browser/testdata/urlstate.json` (JavaScript only). The page's keys come
from the registry of the document. It replaces the stub in
`navigatePage.js`, and one check serves links, GET forms, replacing links
and GET forms the Navigation API driver starts with `navigation.navigate`,
`ui.Go`/`ui.Replace`, prefetch (never for such a destination) and the leave
guard (never asked: the document stays).

Such a navigation:

- from a link or a GET form (`add-navigation-hooks`): adds an entry (or
  replaces it with `data-templstack-replace`), sets each declared signal from
  the destination (decoded by decision 4, absent or invalid: the initial
  value), keeps the scroll position, fetches nothing, prefetches nothing
  (`add-prefetch-triggers`), asks no leave guard, keeps snapshots alone, and
  fires `templstack:navigate`;
- on back or forward between two entries of the page: sets the signals
  from the entry's URL and restores the entry's scroll position, without a
  fetch; also to an entry with a fragment (a fragment link made it), which
  is not a hash change when the query differs.
  The Navigation API driver intercepts it with a handler that sets the
  signals and calls `event.scroll()`; the History driver does both in
  `popstate`. A traversal to an entry whose page is another one fetches as
  today.

Shards whose arguments are those signals render again as for any change;
structure outside shards that reads them stays as rendered, as for any
state (the generator already warns). The page's title stays: a page whose
title or structure outside shards depends on the value declares it with
`State` instead, and its links navigate as today (open question 3).

Rejected: always fetching the page (today's behavior for links). It loses
focus in the search box, swaps the whole body, and the shards already know
how to render the part that changes.

### 8. What a visitor without JavaScript and a search engine get

The server render for the URL: `/search?q=go&page=2` renders the results of
that state. Links with a query and GET forms work as documents. A value equal
to the initial value is never written, so each state has one URL.

### 9. The drivers

- "The page on screen", wherever a driver compares URLs (the History
  driver's `shownUrl`, its notes and `sameEntry`; the Navigation API
  driver's `shownUrl` and entry map), is the URL without fragment and
  without the page's URL-state keys. So entries of one page that differ only
  in URL state are entries of the page on screen, and a traversal between
  them fetches nothing. Each entry a driver records holds its page and that
  page's URL-state keys, and its URL is compared without its own keys: back
  from another page (with other keys, or none) to an entry of a URL state is
  shown in place, not loaded as a document.
- `ui.Go` and `ui.Replace` to a destination that changes only URL state set
  the signals without a fetch, pushing or replacing the entry, fire
  `templstack:navigate` and resolve as any navigation shown (only a refusal
  gives `false`).
- A navigation that fetches nothing sets no pending mark (`begin`/`end` of
  `add-pending-state` are not called), asks no leave guard and drops no
  waiting prefetch.
- The development list (`browser/debug.js`) shows URL-state signals as any
  signal.

### 10. Tests

Go: the shared table for parsing and writing; `Query` in a page, in a
layout, twice (panic), in a shard (panic and generator error), without a
request; the fourth member in payloads (golden pages). Node: decoding of the
fourth member (refusals), registry per page, writes (delay, flush on
navigation, drop on traversal, removal at the initial value, other pairs
kept, limit), `onlyUrlState` table, links, forms and traversals under both
fakes. Headless Chrome, once per driver, in a test of its own in `browser/`
(`examples/hello` is being retired; `examples/urlstate` gets server tests
only): type in a bound search box, the
address follows after the delay, reload keeps the term, back and forward set
it, a pager link changes `page` without a fetch, a document without
JavaScript renders the term.

## Risks / Trade-offs

- [The URL shows an invalid value until the next write] → Harmless: the
  server and the browser both ignore it.
- [Lost write on a quick back] A change less than 300 ms old when the
  visitor goes back is not in the entry left. → Accepted; flushing during a
  traversal would rewrite the wrong entry.
- [Title and structure outside shards stay] → Documented; shards are the
  way to render state again.
- [Order with the drivers' other changes] → Built after
  `add-navigation-hooks`, which brings GET forms and `go` options.

## Migration Plan

Additive. Templates that use `Query` need `templstack generate`. Rollback:
remove `Query`; URLs keep working as plain query strings.

## Open Questions

All five are decided as recommended.

1. **Writes: replace or push?** Options: replace always; push always; push
   per key chosen by the author (a second constructor). Recommended: replace;
   links and forms push. Typing must not flood history, and one name stays
   one name. Affects: "Changes are written back".
2. **Write delay: 300 ms, configurable, or on every change?** Recommended:
   fixed 300 ms. Safari's rate limit rules out every change; a setting is a
   name few need. Affects: "Changes are written back".
3. **A link that changes only URL state: set the signals, or fetch the page
   as today?** Options: signals (decision 7); fetch, then the new page's
   signals start from its URL. Recommended: signals; the author who needs a
   new render of the whole page (title, structure) declares the value with
   `State` and links normally.
   Affects: "Links that change only URL state".
4. **A repeated key in the URL: initial value, first or last?** Recommended:
   initial value. The runtime never writes one, so it comes from elsewhere,
   and the server and browser agree only on a rule both can state.
   Affects: "Initial value from the request".
5. **`Query` in a shard: refused, or start from the sent value like
   `State`?** Recommended: refused. Inside a shard the URL could not be the
   source, and a signal that only sometimes follows the URL is worse than
   none. Affects: "Where URL state is declared".
