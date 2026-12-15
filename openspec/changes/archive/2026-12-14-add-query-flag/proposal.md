# Proposal

## Why

A page needs `/?add=` to open a dialog and `/` not to. `Query(ctx, "add", "")`
reads an absent key and an empty value alike (both `""`), and a `bool`
`Query` reads only `true` and `false` as values, so applications fall back to
a sentinel default such as `"\x00"`. Next.js, Nuxt and SvelteKit answer this
with a presence read (`url.searchParams.has("add")`).

## What Changes

- New `rx.QueryFlag(ctx, key) Signal[bool]`: URL state that is true when the
  address holds exactly one pair with the key, whatever its value, and false
  otherwise (no pair, several, or a value over the length limit).
- Setting it true writes `key=` (an address that already reads true is left
  as it is, so `?add=1` stays); setting it false removes the key. History,
  write spacing, back and forward and links that change only URL state behave
  as for `Query`.
- The flag shares `Query`'s rules for its key and its place: page level only,
  the key rule, one declaration per key across `Query` and `QueryFlag`.
- Its binding is `Query`'s with a fourth member: `["q", KEY, false, "flag"]`.

## Capabilities

### New Capabilities

### Modified Capabilities
- `url-state`: presence flags, and the one-declaration-per-key rule spans
  `Query` and `QueryFlag`.

## Impact

`rx/query.go`, `internal/render/query.go`, `internal/templgen/query.go`,
`browser/urlState.js`, the shared table `browser/testdata/query.json`, tests,
`examples/urlstate`, `docs/reactivity.md` (or a new `docs/urlstate.md`),
`docs/reference.md`. No new dependency; existing bindings and goldens keep
their form.
