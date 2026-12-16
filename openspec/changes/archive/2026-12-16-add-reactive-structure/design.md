# Design

The full design is the build handover `.templstack/design-reactive-structure.md`
(not committed). This file records the decisions as built.

## 1. Which structures are blocks

- A candidate is an `if`, `for` or `switch` whose header (any condition, the
  range expression, the switch tag) reads state by the implicit pass's
  `readsState`; inside a shard, state the shard does not take as an argument.
- The implicit pass records candidates instead of warning; the rewrite
  builds them, outermost first. A built block's nested candidates are part of
  its function. A candidate that does not build gets the warning, with the
  construct and its position, and its nested candidates are tried in turn.
- Opt-out: a Go comment `//templstack:static` as the last node before the
  structure among its siblings. Before a structure that reads no state, or
  before no structure, it warns.
- Inside a candidate the implicit pass does not warn for `class`, `style`
  or a bool attribute that reads state: a built block renders them again,
  and a block that does not build warns once for the whole block.

## 2. The check is the builder

One walk over the tree builds the block's JavaScript; the first construct it
cannot build stops it and is the warning's construct. The constructs are one
table (`blockConstructs`, `internal/templgen/blockcheck.go`): its allowed rows
name the coherence cases that prove them, and a test fails when a row names
a case that does not exist. Check and builder cannot disagree; the
`internal:` error remains for a built block whose statement the generated Go
does not have where the tree says (templ changed).

## 3. Server

- `<!--ts% TOKEN REF PAYLOAD-->BODY<!--/ts% TOKEN[ STATES]-->`, written by
  `ref.BlockOpen` and `ref.BlockClose`, which the rewrite inserts around
  templ's `if`, `for` or `switch` statement. templ's own writes are
  unchanged. `STATES` is the JSON array of the wire identities of the
  `State` calls made while the body rendered.
- `render.Context` keeps a stack of open blocks; `rx.State` records into the
  innermost.

## 4. The function

`(c0, ...) => (b) => { let o = ""; ...; return o; }`, an ordinary entry of the
file's table: captures are the union of the body's captures from outside the
block, by the translator's rule (a struct read through its fields travels as
its field paths). Variables declared inside (range variables, `{{ x := }}`,
`State`) are JavaScript constants. Each expression is translated alone and
applied in place. A component of the same file called in a block is a second
entry `[() => (b, p0, ...) => html, []]`.

Text and attribute values follow templ: `fmt.Sprint` (Go's `%v` for floats),
`html.EscapeString`, `templ.URL` in URL attributes. Whitespace follows
templ's generator over the same tree.

## 5. Browser

- `block.js` binds `ts%`: walks the server's content, then an effect runs the
  function; the first run compares in development and applies only when it
  read a kept value (storage, optimistic, a shard's kept value). Later runs
  morph the region and bind it again (`rerender.js`, shared with shards).
- `blockRender.js` holds the render context `b`: escaping, `templ.URL`, Go's
  float text, and one helper per marker that writes the server's bytes with
  `@N` for the payload.
- `@N` is accepted only by a walk that carries `ctx.live`.

## 6. State in a body

`b.state` keeps signals by slot (`row keys` and `branch indexes`, then the
call's ordinal). The first run adopts the server's signals by the identities
in `STATES`; later rows get fresh signals, with `signalInfo` id `null`.

## Departures from the handover

- The check is the builder (section 2), in the rewrite, not a separate walk in
  the implicit pass; the implicit pass only records candidates.
- Components of the same file only, not of the package; a component with a
  block of its own stops the block. `BindAt`, `BindField` and an element
  reference's `.Attr()` stop it too: no coherence case covers them yet.
- A translator rejection reads "has an expression the browser cannot run:
  MESSAGE", and stops are added for constructs the handover did not name
  (fallthrough, doctype, initial statements, type switch, a component reading
  variables outside its parameters, a component inside `<textarea>`).
- The opt-out covers the structures nested in the opted-out one.
- No shared table lists comment kinds; `ts%` is added where the kinds are.
- The runtime is three modules: `block.js`, `blockRender.js`, `rerender.js`.
- Floating-point products of a block's plain expressions are wrapped in the
  Go too, as markers' are, so both sides round alike.
- The builder finds each expression's Go by mapping Go back to the template:
  the source map's other direction is ambiguous on a line where the implicit
  pass wrapped an expression.
- The cost is measured as a render again of the same rows (the worst case of
  the morph and the binds), at 100 and 1000 rows.
