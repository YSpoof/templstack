# Design

## Context

`Query` (rx/query.go) reads through `render.ReadQuery` and its `queryValue`,
which gives a value only for exactly one well-formed pair within 1024 bytes.
The browser repeats the rule in `browser/urlState.js`; the shared table
`browser/testdata/query.json` pins both. A signal entry carries its binding
`["q", KEY, INITIAL]`; the browser keeps one key space per kind.

## Goals / Non-Goals

**Goals:** a presence read with `Query`'s rules for keys, place, history and
writes; one shared code path; no change to existing bindings or goldens.

**Non-Goals:** new link or `ui.Go` API (typed links carry no query; a plain
`href="?add="` already changes only URL state); a flag inside a shard.

## Decisions

- **One rule, one helper.** `queryValue` already answers "exactly one pair
  within the limit": the flag is `ok` of it. Server: `render.QueryHas`;
  browser: `readFlag`. Invalid forms (repeated, too long) read false, the
  flag's initial value, as `Query` reads its initial.
- **Shared declaration.** `Query` and `QueryFlag` go through one unexported
  `urlState` in rx with the reading passed in, so the panics (key, shard,
  duplicate) and `DeclareState("q", key)` are shared and the messages name
  the function called.
- **Binding: kind `q` plus a fourth member, `"flag"`**: `["q", KEY, false,
  "flag"]`. The type text `b` cannot tell a flag from a `bool` `Query`; a
  fourth member can, and the Go table parser never reads the binding's
  members. Keeping kind `q` gives the shared key space, `urlKeys`, back and
  forward and links that change only URL state with no further change. A new
  kind would need all of those taught again.
- **Writing.** True: leave the pair when the address already reads true,
  else `writeQuery(query, key, "")`. False: remove the key.
- **Generator.** `internal/templgen/query.go` checks `QueryFlag` calls
  (2 arguments) as it checks `Query`'s: a constant key by the rule, none in
  a shard component.

## Risks / Trade-offs

- Writes replace the current entry, as for `Query`: closing a dialog by
  setting the flag false makes no entry, so back goes to the entry before
  the one that opened it. A close that should be undone by back is a link
  to the address without the key.
