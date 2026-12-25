## MODIFIED Requirements

### Requirement: Options of a block inside a bound select are not marked
An option made inside a block nested in a bound select (an `if` or a `for`
over state there) SHALL be marked on neither side, because the browser renders
the block again alone, where it sees no select; as the page starts the
binding shows the value. A select inside a block SHALL mark its own options.
Options that arrive later, from a block or a shard inside the select rendering
again, SHALL NOT make the binding write the select's value again: the update
itself shows the signal's option, as `shards` "A select keeps the visitor's
choice, else follows the server" says.

#### Scenario: A block inside the select
- **WHEN** a bound select holds an option and, in a block, an option of the same value
- **THEN** the option outside the block is marked and the block's is not, on both sides, and a select written inside the block marks its own (`rx/ref` `TestOptionValueRefInABlock`; `browser` `boundSelect.test.mjs`, "an option of a block inside a bound select is not marked"; `internal/coherence/blocks` `TestBlocksCoherence`, case `BoundSelects` and view `BoundSelectBlocks`)
