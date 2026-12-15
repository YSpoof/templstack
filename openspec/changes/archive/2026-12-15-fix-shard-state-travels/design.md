# Design

## Context

The table of a page or shard answer (`internal/render/table.go`) records a
signal at its first capture by a marker. The browser creates a signal only
when a marker refers to its entry (`decodeSignal`, `browser/wire.js`), keeps
every signal it created in the page's registry for the page's life, and a
shard request sends the registry's signals of the instance's scope
(`scopedSignals`, `browser/shardRequest.js`). The server restores only
signals made by `rx.State` (`render.Restored`); `Derived` values and refs are
never sent.

A handler captures what it reads from outside, so a signal a rendered
handler writes is in the table and reaches the browser today. The state that
is lost is the state no rendered marker captures: read by Go code only, set
during the render, or written by a handler that a later render no longer
writes (its registry signal stays, but the server's new value of it is never
taken).

## Goals / Non-Goals

**Goals:** every `State` of a shard scope travels; page-scope rules, limits,
`ui.NewContext` output and the wire format stay as they are.

**Non-Goals:** sending `Derived` values or refs; page-scope state no marker
captures; a way to mark state as server-only.

## Decisions

- **Note at creation, write at the table's end.** `rx.State` hands the new
  signal to the render (`Context.HoldState`), which keeps it when the
  identity lies in a shard scope and the table records (not paused by a
  discarded fallback). `SignalTable` writes, after the captured entries,
  those held signals no marker captured, with the value they hold then.
  Writing at creation would freeze the value before the render's own `Set`
  (a "first run" flag the render clears) and would move captured entries,
  whose value is that of their first capture. Alternative rejected: a
  separate table member for held entries (see the digest below).
- **A type that cannot travel is refused.** A marker that captures a
  signal of a type the codec does not carry (`int64`, `time.Time`, a map, a
  pointer, an interface, a struct with an unexported, embedded or tagged
  field) is rejected by the generator and fails `Payload` at render. A shard
  `State` of such a type that only Go reads used to pass and reset on every
  render. `NextState` now refuses it at the first render with the message
  of the other scope limits (`rx.State: signal ID of type T in shard
  instance N: ...; a shard request sends this signal back and could not
  carry it`). Alternative rejected: a development-mode report and no
  travel; no example, fixture or golden holds such a `State` (the full test
  and end-to-end suites pass with the refusal), and a `State` that silently
  resets breaks its promise.
- **The digest and "same as shown" leave out held entries.** State no
  marker reads may advance on every render (a count, a "last seen" stamp);
  it changes nothing shown. The server's digest covers the content and the
  table without the held-only entries (`Context.ShownTable`, `answerShard`
  in `ui/shardserve.go`), so such an answer is 204 when the markup and the
  captured values are unchanged: the browser keeps its value and sends it
  with the next request, and the server goes on from it. The browser's
  comparison for holding and view transitions (`shownContent`,
  `browser/transition.js`) leaves out the whole table: a captured value
  that changes with the markup unchanged changes nothing on screen either,
  and the answer is applied all the same. Alternative rejected: a member of
  its own for held entries, which both readers and the shared test data
  would have to learn.
- **The browser declares the scope's entries after the walk.** Before the
  table is released, `holdScoped` (`browser/wire.js`) passes every signal
  entry of the scope to `decodeSignal`: string identities for a page, the
  instance's and its nested shards' for a shard answer. An entry a marker
  already declared is returned as is; a new one is created; one the
  registry holds from an earlier answer is redeclared, so the server's value
  wins unless the visitor changed the signal meanwhile, as for a marker.
  This also covers an entry only a whole kept element captures: a shard's
  state is the shard's whether or not something on screen binds it, so it
  is sent back and takes the server's value like any other.
- **The registry keeps them as it keeps every signal.** No owner removes a
  signal from the registry today; held entries follow the same rule and are
  dropped with the page's registry.

## Risks / Trade-offs

- [Size] Answers grow by the entries of uncaptured shard state → bounded by
  the existing per-scope limit (4096 signals, type limits), which already
  counts every `State` of a shard.
- [Exposure] A value kept in a shard's `State` now reaches the visitor even
  when nothing shows it → `docs/security.md` says it exactly; secrets stay
  out of signals.
- [Goldens] Shard answers that create uncaptured state carry one more entry
  each → updated through the repository's update commands.
