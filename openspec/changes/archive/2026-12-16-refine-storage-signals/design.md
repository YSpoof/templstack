# Design

## Context

`browser/storageState.js` decodes stored text with `decodeValue` of
`browser/wire.js`, the strict decoder of every server payload. The render
already checks every key (`rx.storage` panics through
`render.ValidStorageKey`); only the generator demands a constant
(`internal/templgen/query.go`, `storageKey`). The browser takes the key from
the signal entry's binding `[KIND, KEY]` and checks it again, so it does not
care how the server computed it.

## Decisions

- **Numbers: a pre-pass in `storageState.js`.** `storedNumbers(type, v)`
  walks the parsed JSON along the type and turns a safe integer under an
  `int` into its decimal string, a finite number under a `float64` into the
  wire's text (`encodeValue`), and leaves everything else as it is; the
  strict `decodeValue` then reads the result. Rejected: a `lenient`
  parameter of `decodeValue`, which would thread through the recursion of
  slices and structs and touch the decoder of every payload. With the
  pre-pass `wire.js` does not change, so no other caller can see it.
- **Keys: the generator checks constants only.** A non-constant key is no
  longer an error; a constant one is checked by the key rule as before. The
  render's check and its message (`LocalStorage: key "..." is not ...`) stay
  as they are, and so does `DeclareStorage`, which compares by area and key
  whatever produced them. `Query` and `Snapshot` keep `constantName`.

## Risks / Trade-offs

- [A key from the request lets a link choose which key of the visitor's
  storage a page reads and writes] → documented in `docs/storedstate.md`:
  build keys from data the server looked up, or check the parameter first.
- [`1e3` under an `int` reads `1000`] → it is the same JSON number as
  `1000`; the rule is the value, not its spelling.
