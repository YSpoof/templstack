## MODIFIED Requirements

### Requirement: State in a component of a row
State declared in a component that a block's row calls SHALL be kept by the
key of the element the component starts with; without such a key the block
SHALL stop as a row with state and no key. The key MAY read the component's
parameters and its locals declared by a `{{ x := EXPR }}` at its top level
before that element, assigned nowhere else, whose EXPR reads only parameters,
constants and such locals; a key that reads another local SHALL stop the
block with `calls C, whose row's key reads X, a local the generator cannot
express by the component's parameters: write the key from the parameter`. A
block in a shard SHALL stop at every call of a component that declares state.

#### Scenario: Reversed component rows
- **WHEN** rows call `@counted(id)` whose `<li id>` declares `State` and the rows are reversed
- **THEN** each row keeps its count

#### Scenario: A key from the component's locals
- **WHEN** rows call `@localKeyRow(it, editing)`, which declares `{{ id := it.ID }}`, `{{ key := "row-" + id }}` and keys its `<li>` by `key`, with `State` inside, and the rows are reversed
- **THEN** the block builds and each row keeps its state (`internal/coherence/blocks` `TestSiblingSteps`, case `LocalKeyRows`)

#### Scenario: A key from a local read through another
- **WHEN** rows call `ChainKeyState(p)`, which declares `{{ id := p.ID }}` and `{{ k := "row-" + id }}` and keys its `<li>` by `k`
- **THEN** the block builds (`internal/templgen` `TestRowKeys`)

#### Scenario: A key from a local made from state
- **WHEN** rows call `StateKeyState(p)`, which declares `{{ seed := State(ctx, p.ID) }}` and `{{ k := seed.Get() }}` and keys its `<li>` by `k`
- **THEN** the block stops with `calls StateKeyState, whose row's key reads k, a local the generator cannot express by the component's parameters: write the key from the parameter` (`internal/templgen` `TestRowKeys`)

#### Scenario: A key from a local assigned twice
- **WHEN** rows call `TwiceKeyState(p)`, which declares `{{ k := p.ID }}`, assigns `{{ k = k + "!" }}` and keys its `<li>` by `k`
- **THEN** the block stops with the same message naming `k` (`internal/templgen` `TestRowKeys`)
