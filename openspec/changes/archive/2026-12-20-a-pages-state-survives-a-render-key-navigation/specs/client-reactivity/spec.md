## MODIFIED Requirements


### Requirement: Derived value that reads no state
A `Derived` whose expression reads no signal, derived value or procedure
state SHALL be reported as a warning at the expression and SHALL stay a
constant on the page. A read with `Peek` is no read of state here, as it
subscribes nothing, and the warning of a `Derived` that reads state only through
`Peek` SHALL say so: `this derived value reads state only through Peek, which
it does not follow, so it never changes; its value is computed once, as a
plain {{ x := expr }} computes it`. Generation SHALL NOT fail.

#### Scenario: Constant derived value
- **WHEN** a template writes `{{ fixed := Derived(ctx, start * 2) }}` with `start` a parameter
- **THEN** generation succeeds with a warning that the derived value never changes, and the page carries it as a constant

#### Scenario: A derived value that only peeks
- **WHEN** a template writes `{{ d4 := Derived(ctx, p4.Peek()*2) }}` with `p4` a `Query` signal
- **THEN** generation succeeds with the warning `this derived value reads state only through Peek, which it does not follow, so it never changes; its value is computed once, as a plain {{ x := expr }} computes it` at the expression, and `p4` is no render key (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`, `testdata/renderkeys/peek.templ`: `Peeked`)
