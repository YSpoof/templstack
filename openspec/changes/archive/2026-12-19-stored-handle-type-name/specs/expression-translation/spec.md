## MODIFIED Requirements

### Requirement: A struct value has one spelling
A struct literal SHALL translate to an object holding every field of its
type in the order the type declares them, a field left out as its zero
value, however the literal is written: two literals of one value SHALL be
one text, the server's order. The elements SHALL still run in source order:
when two that call a function or may panic would change places, they SHALL
be passed in source order to a function called in place that builds the
object.

#### Scenario: Literals of one value
- **WHEN** `Point{X: 1, Y: 2}`, `Point{Y: 2, X: 1}` and `Point{1, 2}` are translated, and likewise a partial, a full and a positional `User` and a slice of a struct nesting both
- **THEN** each group translates to one text, the fields in the type's order (`internal/transpile` `TestLiteralSpelling`, `TestCompositeSources` `keyedLiteral`)

#### Scenario: Elements that run code
- **WHEN** `Point{Y: s[i], X: s[i+1]}` and `Point{Y: s[0], X: 1}` are translated, and `Size{H: element(s, n+1), W: element(s, n)}` and `Size{H: s[n], W: 10 / (n - 1)}` run in Go and in Node
- **THEN** the first passes both indexes in source order to a function called in place, the second moves its one index, and the values and panics are Go's (`TestLiteralCallOrder`, `TestLiteralsRun` `LiteralCalls`, `LiteralOrder`)

#### Scenario: Declarations of one key in another field order
- **WHEN** a handle declares `rx.NewMemoryState("k", Point{X: 1, Y: 2, Name: "p"})` and a page `Memory(ctx, "k", kit.Point{Name: "p", Y: 2, X: 1})`, and a slice of such literals likewise
- **THEN** generation reports no disagreement (`internal/templgen` `TestStoredAgreementFieldOrder`), and the browser carries both initial values as one text (`browser/test/blockIsland.order.test.mjs`)

