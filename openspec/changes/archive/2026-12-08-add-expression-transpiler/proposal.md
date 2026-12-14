# Proposal

## Why

The framework's central promise is that one Go expression runs on the server
for the first render and in the browser for updates, with the same result.
Nothing else in the framework is worth building until that is proven, and no
existing Go project does it (see `docs/context.md`, "Prior art"). This change
builds the translator from Go expressions to JavaScript and the test harness
that proves both sides agree.

## What Changes

- New Go module `templstack` (Go 1.27, standard library only).
- New user-facing package `github.com/yspoof/templstack/ui` with the two names a reactive expression
  needs: `Signal[T]` (`Get`, `Set`) and the conditional helper `If`.
- New translator that takes a type-checked Go expression and returns
  JavaScript source. Names the expression uses from its surroundings become
  parameters of the JavaScript function.
- First expression vocabulary, deliberately minimal:
  - Types: `bool`, `int`, `float64`, `string`, `ui.Signal[T]`, function
    literals.
  - Operators: arithmetic, comparison, boolean logic, string concatenation.
  - Calls: `len` of a string, `float64(int)`, `ui.If`, `Get` and `Set` on a
    signal, a call of a local function value.
  - Statements inside function literals: declaration, assignment, `if`,
    `for`, `break`, `continue`, `return`.
- Anything outside the vocabulary is rejected when the expression is
  translated, with the source position. Nothing unsupported reaches the
  browser.
- New browser module with the helpers the translated code calls (64-bit
  integer arithmetic, string comparison, string length in bytes).
- New coherence harness: each test case is one Go function. The Go compiler
  compiles it, the translator translates the same source, both run over
  boundary inputs, and the results must be identical.
- New capped scripts for tests and checks, so nothing runs uncapped.

Not in this change: the template language and generator, rendering values as
text, the reactive browser runtime (effects, DOM bindings), sending values
between server and browser, the raw JavaScript escape hatch, an `if`
expression in the superset syntax, and every type outside the list above.

## Capabilities

### New Capabilities

- `reactive-expressions`: the Go subset allowed in a reactive expression, the
  meaning of each construct, and the guarantee that server and browser
  results are identical.
- `expression-translation`: turning a type-checked Go expression into
  JavaScript: the shape of the output, how surrounding names are captured,
  and how unsupported code is reported.

### Modified Capabilities

None. The project has no specs yet.

## Impact

- Code: new `go.mod`, `ui/`, `internal/transpile/`, `browser/`,
  `internal/coherence/`, `scripts/`.
- Public API: `github.com/yspoof/templstack/ui` gets `Signal[T]`, `NewSignal`, `If`. The way a
  signal is created will change when rendering is added, because a signal
  then needs a request and an identity.
- Dependencies: none added. Tests need `node` on the machine.
- Platforms: `int` is treated as 64-bit. A server built for a 32-bit
  architecture is not supported.
