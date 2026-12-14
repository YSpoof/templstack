# Design

## Decisions for the user

Decided by the owner:

- Each value is written once per page or shard answer, in a table, and
  markers refer to it.
- Derived values move into the table (`[id, "=", REF, PAYLOAD]`).
- Form state moves into the table in this change (`[NAME, ERRORS]`, keyed
  by name): `formState` (`browser/form.js:47-61`) keeps the first capture
  of a name and ignores later ones, the rule of a signal.
- One switch, after a step that moves hand-written fixtures to shared
  helpers without changing any form (decision 9).

Chosen in review, finding 1: **renders outside the framework's page and
shard renders keep the inline form for good** (option a). `ui.NewContext`
is documented "for rendering a component outside HTTP, such as in a test or
for static output" (`ui/cx.go:101-103`); with `@ui.Scripts()` such output
carries a token and binds today. A render context that does not own the end
of its output cannot place a table, so it writes markers exactly as today,
and both readers accept both forms permanently. The inline readers exist
today, so this adds no code to remove later, and nothing observable changes
for `ui.NewContext`. Refused: (b) a public function that renders a component
and appends the table: new public surface, and every static-output caller
would have to change.

## Context

Line numbers are of `b9f43c8e` (main, which holds the release line).

- Writer: `(*Context).Payload` (`internal/render/payload.go:71-86`) writes a
  JSON array per marker: `[id, TYPE, value]` per signal (`writer.signal`,
  `:139-153`, with URL state's or a snapshot's binding appended, `:124-130`),
  `[NAME, ERRORS]` per form (`:109-116`), and per derived value
  `[id, "=", REF, PAYLOAD]` once per payload then `[id, "="]`
  (`internal/render/derived.go:29-50`). `encodedOf`
  (`internal/render/payloadcache.go`) reuses an unchanged value's JSON.
- Callers: `rx/ref/forms.go:276-312` (attribute, handler, text, effect,
  guard, trigger markers), `rx/ref/bind.go:74` (model), `ui/shard.go:236-244`
  (shard start comment).
- Renders: `renderPage` renders a page into a buffer and post-processes it
  (`ui/render.go:171-203`); `(*shard).render` renders an answer into a
  buffer (`ui/shardserve.go:416-468`); `skip` renders a deferred fallback
  into `io.Discard` (`ui/sharddefer.go:42-47`); `ui.NewContext` renders
  anything else.
- Browser: `decodeSignal` (`browser/wire.js:301-341`) runs for every
  occurrence: it checks the declared type each time, creates the signal at
  the first, and applies the redeclaration rule of a rendered-again shard.
  `form` (`browser/form.js:73-99`) decodes `[NAME, ERRORS]`. `start`
  (`browser/runtime.js:468-482`) walks after parsing; `replace`
  (`:259-289`) parses an answer, morphs, falls back to a fresh parse, walks
  with the answer's token. Navigation adopts the destination's body
  (`browser/navigatePage.js:114-135`) and binds it.
- Test reader: `internal/render/markerparse.go` (`ShardStarts`,
  `StripFramework`, `segments`), `ui/testwire.go:158-211`, `ui/uitest`,
  `internal/render/rendertest`.
- Format promise: `docs/testing.md:292-293`, "The wire format is not:
  paths, bodies, header values and marker forms may change".

## Goals / Non-Goals

**Goals:**

- Page and answer size O(markers + value sizes) for signals, derived values
  and forms.
- Behavior identical to today, apart from the bytes of pages and answers.

**Non-Goals:**

- Plain values repeated across markers (decision 12).
- A public API.

## Decisions

### 1. The table: one comment per page or answer

Form: `<!--ts= TOKEN {"s":[ENTRY,...],"f":[[NAME,ERRORS],...]}-->`; a member
appears only when not empty; without a token while `render.MarkerTokens` is
off (tests). The JSON goes through `CommentEscaper`: `-`, `<`, `>`, `&` occur
only inside JSON strings and become `\u` escapes, so `-->`, `--!>` and
`</script>` cannot appear. An object with two arrays, not one array: forms
are keyed by name, signals by identity, and an array per kind makes a
repeated key detectable (`JSON.parse` keeps the last of two equal object
keys). Kind `ts=` joins `ts$ ts! ts# ts^`.

Which renders write it: the render context gets a flag set only by
`renderPage` and `(*shard).render`, the renders that own the end of their
output. With it, payloads write references and record entries; without it,
payloads are written as today.

Place in a page: after the render and before `finishHead`, the writer
searches the buffer for the last body end tag with the `segments`
tokenizer, treating `script`, `style`, `textarea`, `title`, `noscript`,
`xmp`, `noembed`, `noframes` and `iframe` as raw text (what a browser with
scripting on does) and ending the search at `plaintext`. It inserts the
table before that tag; without one, before the last `</html>`; without
either, at the end. The parser then puts the comment inside the body (a
comment before `</html>` in body mode lands in the body; after `</body>` it
would land in the `html` element, after `</html>` in the document).

Built (review): the **first** end tag of the body or of the document,
outside a `template`, not the last. The parser leaves body mode at the
first `</body>` (a first `</html>` acts as one): content after it is taken
back into the body, but a comment there is appended to the `html` element,
so with `</body></body>`, or `</body>` then white space then `</body>`, a
table before the last one would miss the body a navigation adopts. Before
the first it always lands in the body. The tokenizer ends comments as the
parser does (`<!-->`, `<!--->`, `--!>`), so `<!--></body>` hides no end
tag; `TestPlaceTable` holds these cases. A
`</body>` the search cannot see as text (authored inside `plaintext` with no
real end tag after it) fails safe: the table becomes text, nothing that
refers to it binds, and one console error says the table is missing. Place
in an answer: appended.

Reading: before its walk, `start(root)` takes the last comment under `root`
starting `ts= TOKEN ` (TreeWalker over comments from the end, through
`dom.js`); `replace` takes it out of the parsed answer's nodes. Refused:

- **At first use** (the first marker carries the value): an ordering rule
  that breaks where the walk skips the first marker (a whole kept element,
  `noscript`, a malformed marker), where `placeHead` moves a head element
  before earlier markers, and where `markerRanks` binds the model first.
- **An inert element** (`<script type="application/json">`, `<template>`):
  it changes the element tree (`:last-child`, `body > *`, morph matching)
  and meets CSP tooling and sanitizers. A comment changes none.
- **Appending after the document** or **in the head**: outside the body,
  which is what navigation adopts.

### 2. A value set during the render: the first written value

Today each marker writes the value at its own position, and the browser
keeps the first occurrence in binding order; a text rendered after a `Set`
shows the new value while the browser's signal holds the first, until it
changes. After: the entry holds the value at the render's first capture,
encoded then; later captures write the reference without encoding. That is
today's browser value and today's rendered text. Render order and binding
order differ only for an element `ui.Head` places, and for two markers of
one element; only a value changed between them would differ. No example or
test sets a signal during a render; `rx/ref/payloadcache_test.go`, which
pins per-marker values after `Set`, goes with the cache. Forms: the errors
of a render are fixed before it starts, so the first capture holds them.

Refused: **the value at the end of the render.** It changes the browser's
starting value and what a shard request sends for a template that sets a
signal after its first marker, and publishes a value no marker wrote.

`skip` renders a deferred fallback with recording off, so the table holds
only what the answer's markers capture. A head element `placeHead` drops by
key precedence keeps its entries (rare; never decoded).

### 3. Browser reading

New `browser/signalTable.js` parses and checks a table (members `s` and
`f` only; each entry well formed; no identity or form name twice) and
refuses it whole. A reference resolves as follows, in `wire.js` and
`form.js`:

- `[id]`: the table entry goes through `decodeSignal` or `decodeComputed`
  on every reference, as an inline entry does today, so the declared type
  is checked each time and the redeclaration rule of a rendered-again shard
  applies once per identity. Only the creation is memoized, by the
  registry, as today; a later reference neither decodes the value again nor
  skips the type check (review finding 2).
- A form name: `formState(name, errors)` with the table's errors, keeping
  its first-wins rule.
- A derived entry: decoded on first resolution, with the open-set cycle
  check of today; its payload's `[id]`s resolve in the same table.

Nothing is created for an identity no bound marker refers to, so
`scopedSignals`, the debug list and snapshots see today's set.

Missing table (a page cut in transit; pages are buffered and error paths
send whole pages, so only truncation applies): every reference under the
root fails; the root reports once, "the signal table is missing", and no
signal is created. A malformed table reports once and binds nothing that
refers to it. An identity the table lacks skips that one binding.

Kept and browser-only state: `readsKept` (`wire.js:286`) decides whether a
new content's binding writes on its first run. Resolution through the
table calls the same `decodeSignal`, so `kept` is filled as today; the
pending fix that marks form, procedure and shard request state as
browser-only state in `readsKept` lands first and must hold unchanged
(`tasks.md`, "Before building").

### 4. The table's lifetime

After its walk nothing needs the table: shard requests send live values
(`runtime.js:302-306`), a deferred or lazy shard resolved its arguments when
bound, and a navigation brings its own table. `start` drops the parsed
table after the walk and removes the page's table comment; `replace` drops
the answer's after its walk. Checked:

- (i) `browser/keepPage.js`: an element kept whole across a navigation is
  static: its verified mark is remembered (`browser/keep.js:33-48`) and the
  walk skips it (`staticKept`), on the old page and the new; it is never
  bound and needs no table. An element kept with a list of names is the
  destination's element, bound from the destination's table and token.
- (ii) Snapshots store values in session storage at `pagehide` and restore
  them after the page is bound (`browser/navigatePage.js:555-580`,
  `browser/snapshot.js`); a page shown from the back-forward cache
  (`pageshow`, `persisted`) keeps its JavaScript state and is not bound
  again (`navigatePage.js:439-443`). No path binds a document a second
  time, so removing the comment breaks nothing.
- (iii) The morph-failure fallback parses the answer again; the table node
  is removed from that parse too, and the content is bound against the
  table parsed once from the first.
- (iv) `ui/uitest` `Refresh` sends the placement `Answer.Shard` read from the
  answer's body; `ShardStarts` resolves its `[id]` arguments in the same
  body's table, so the request is today's. It reads nothing else from the
  page (`ui/uitest/shard.go:23-60`).
- (v) `openspec/changes/add-live-shards/` digests the answer's HTML with the
  render's token removed (its design, decision 12): the table is appended
  to that HTML before the digest is taken, and its token is removed with
  the rest. Entries are in order of first capture, deterministic for a
  deterministic render.

### 5. Shards

An answer's table holds the arguments (page identities, with the value the
server rendered from), the scope's signals, those of nested shards and the
forms the content captures. A known identity outside the scope reuses the
signal and ignores the value; the first resolution of a scope identity is
its redeclaration. Requests do not change; only the start comment's
arguments become `[id]`, and an array still always means a signal there.

### 6. What moves, what stays

Moves, in table renders: signals with their binding member, derived values
with or without a reference, forms. Stays in the marker: plain values,
field-path values, procedures and streams (`name`, `[name, policy]`, and
`[name, policy, "restart"]` of `add-lasting-streams`), shards (name),
element references, the effect's two capture arrays, the guard's message,
marker words.

### 7. The payload cache goes

In a table render each value is encoded once by construction. In an inline
render (`ui.NewContext`) the cache saved encoding work proportional to the
output's own bytes; its output is O(N x S) bytes anyway. Removed, with its
test; `BenchmarkRowMarkers` stays and reports bytes per page.

### 8. Compatibility

No document mixes builds: navigation shows in place only pages of its
build, requests of another build get 412 and reload, and the built-in
service worker serves runtime files only to pages of its own build
(`docs/serviceworker.md`). Both forms stay valid, so an application's own
worker that breaks that rule fails no worse than today.

### 9. One switch

Step 0 (green, no form changes): every hand-written fixture or expectation
of the marker form of a page or shard render moves to shared helpers:
Go `internal/render/rendertest` (`Signal(id, type, value)` for an expected
capture, `Form(name, errors)`, `Table(token, entries...)` for the expected
table) and the test readers of `markerparse.go`; one JavaScript helper,
`browser/markerFake.mjs`, that builds a marker and a table for node tests
and the e2e page helpers. In step 0 they emit today's form (`Table` returns
"" and the node helper writes inline entries). Fixtures of `ui.NewContext`
renders keep their literal inline form: it stays valid.

Step 1, one commit: the writer (table renders write references and the
table; `skip` records nothing; the cache removed), the readers gain the
table form (`signalTable.js`, `wire.js`, `form.js`, `runtime.js`,
`shardRequest.js`, `model.js`, `effectMarker.js`; `markerparse.go`,
`rendertest` masks), the shared tables, and the helpers switch to the table
form. Readers keep the inline form; nothing is removed from them.

### 10. Security

- Exposure: the table holds what the render's markers captured, as markers
  held it, minus values written after a `Set` and a discarded fallback's.
- Token: the table is ignored without the render's token; a forged table in
  sanitized user HTML cannot know it. The last table with the token counts.
- Injection: `CommentEscaper`; U+2028 is valid in a comment and in
  `JSON.parse`; invalid UTF-8 is refused by the encoder as today.

### 11. Size and speed, measured

Scratch prototype of this design under `.templstack/plan-signals/proto`
(copy of `43fd8412`; references and the table in page and shard renders;
derived values and forms in the table; no encoding after the first
capture; the cache code still present, unused after it), measured through
`scripts/capped.sh` at niceness 19 with `.templstack/plan-signals/measure/`:

| case | before (bytes) | after (bytes, of which table) |
|---|---|---|
| formrows rows shard, 50 rows | 446,427 | 126,892 (3,265) |
| formrows rows shard, 300 rows | 12,270,591 | 767,707 (19,216) |
| formrows rows shard, 1000 rows | 130,510,005; 1.7 s | 2,566,022 (64,017); 0.37 s |
| formrows 422 page, 20 failing rows | 366,392 | 54,362 (2,258) |
| formrows 422 page, 50 failing rows | 2,037,482 | 132,392 (5,468) |
| formrows page `/` | 5,675 | 5,115 (191) |
| counter page `/` | 1,468 | 1,349 (96) |
| forms page `/` | 2,911 | 2,942 (86) |

Times are the handler through `uitest`, on a busy machine; the forms page
grows by 31 bytes, a table for one form captured once. Task 2.6 pins the
1000-row time with a generous bound.

### 12. What stays quadratic

- Plain slices or structs captured by value by every row (a local copy of
  `lines.Get()` read in each row's handler, an effect's watched value, a
  large field read through a field path): N x S. A later change could
  intern them in the same table, keyed by content above a size threshold,
  with a reference shape the capture types tell apart.
- Plain shard arguments repeated per nested placement (a large struct
  passed to a shard placed per row): N x S. The same table could hold them;
  the start comment has no types and reads an array as a signal, so they
  would need a shape of their own.
- Every capture of an inline render (`ui.NewContext`): as today, by choice.
- Linear but repeated: the token (26 bytes) and the expression reference in
  every marker; procedure and shard names. Not worth a table.

## Risks / Trade-offs

- [The search misses the body's end tag in odd markup] → raw-text set of a
  scripting browser, fallbacks, fail-safe; tests with `script`, `textarea`
  and `noscript` holding `</body>`, no body tags, an unclosed element.
- [Head digest no longer sees captured values of head markers] → head
  markers bind only on a document load, and rendered attribute values stay
  in the digest; a test pins that two heads differing in rendered text
  compare unequal.
- [Large comments] → verified in Chrome only: the e2e test of task 2.7
  loads a page and a shard answer (through `template.innerHTML`) with
  tables of several megabytes. Firefox and Safari are unverified; no limit
  on comment length is known in either, but none is tested.
- [Two forms of markers] → both pinned by tests; the inline form is today's
  code, unchanged.
- [Removing a body comment at load] → a script that observes body mutations
  sees one comment removal; documented.

## Migration Plan

Step 0, then step 1 (`tasks.md`). No data migration. Rollback: revert step
1; pages of the old build reload through the stale check.
