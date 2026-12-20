## MODIFIED Requirements


### Requirement: Signals
`Get` on a `Signal[T]` SHALL return the signal's current value. `Set`
SHALL replace it, and a later `Get` in the same evaluation SHALL return the
new value. `Peek` on a `Signal[T]` and on a `Computed[T]` SHALL return the
same value as `Get`: on the server the current value, also after a `Set` and
for a derived value; in the browser the value `Get` reads, an optimistic
layer included, as an untracked read, so that the effect, derived value or
block that runs it subscribes nothing. An expression that reads state only
through `Peek` SHALL NOT be reactive. Only the signal `Peek` is called on is
read untracked: its receiver is evaluated as any expression, so that what it
reads on the way (`opts.Value.Peek() + label.Get()`, an index
`rows[count.Get()].Peek()`) is read and followed as `Get` reads it. `Peek`
through a pointer SHALL be refused as `Get` is.

#### Scenario: Increment handler
- **WHEN** `func() { count.Set(count.Get() + 1) }` is called once with `count` holding `41`
- **THEN** `count` holds `42` on both sides

#### Scenario: Read after write
- **WHEN** `func() int { count.Set(5); return count.Get() }` is called
- **THEN** both sides return `5`

#### Scenario: Peek on the server
- **WHEN** `count := State(ctx, 41)` is peeked, set to `42` and peeked again, and `total := Derived(ctx, count.Get()*2)` is peeked
- **THEN** `Peek()` gives `41`, then what `Get()` gives (`42`), and `84` for the derived value (`rx` `TestPeekReadsAsGet`)

#### Scenario: Peek is translated untracked
- **WHEN** `label.Set(label.Peek() + "!")` in a handler, `count.Set(v + count.Peek())` in an `Effect`'s function, `total.Peek() + n` as a derived value's expression, and `count.Get() + count.Peek()` are translated
- **THEN** each peek is `$.peek(...)`, and the expression is reactive only for the last, which also reads with `Get` (`internal/transpile` `TestPeek`)

#### Scenario: A peeked receiver
- **WHEN** `opts.Value.Peek() + label.Get()` is translated, `opts` being a struct that holds the signal `Value`
- **THEN** the translation is `(opts_Value, label) => ($.peek(opts_Value) + label.get())` and the expression is reactive, because of `label` (`internal/transpile` `TestPeek`, `peekReceiver`, `testdata/api/peek.go`)

#### Scenario: A receiver the translation cannot capture
- **WHEN** `peekRows[count.Get()].Peek()` is translated with `peekRows` a `[]rx.Signal[int]`
- **THEN** it is rejected with `indexing a []rx.Signal[int] is not supported in a reactive expression`, as the index of any such slice is (`internal/transpile` `TestRejected`, `testdata/rejected/paths.go`)

#### Scenario: An effect that peeks
- **WHEN** an effect reads `followed.get()` and `$.peek(peeked)`, and `peeked` changes, then `followed` changes
- **THEN** the effect does not run for the first change and runs for the second (`browser/test/expr.peek.test.mjs`: `an effect that peeks does not run again for the peeked signal`)

#### Scenario: A derived value that is peeked
- **WHEN** an effect peeks a computed value whose signal then changes
- **THEN** the effect does not run again, and a later peek reads the new value (`browser/test/expr.peek.test.mjs`: `a computed is peeked as it is read, without subscribing`)

#### Scenario: Peek under an optimistic layer
- **WHEN** a signal holding `false` has an optimistic layer of `true`
- **THEN** `$.peek` reads what `get` reads, `true` (`browser/test/expr.peek.test.mjs`: `peek reads what get reads under an optimistic layer`)

#### Scenario: Peek through a pointer
- **WHEN** `popts.Value.Peek()` is translated with `popts` a pointer to a struct that holds the signal `Value`
- **THEN** it is rejected as `popts.Value.Get()` is, with `reading popts.Value through a pointer is not supported in a reactive expression; pass the struct by value, or the field itself as a parameter` (`internal/transpile` `TestRejected`, `testdata/rejected/paths.go`)

