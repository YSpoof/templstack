## MODIFIED Requirements

### Requirement: Warnings inside a shard
Inside a shard component, structure that reads state created inside the
shard, a procedure's state or a shard's state, SHALL be a block the browser
renders again; when its body cannot be rendered in the browser, generation
SHALL give a warning at the structure that a change of that state does not
render the shard again, naming the construct that stops it.

#### Scenario: if over state created in the shard
- **WHEN** a shard component writes `{{ open := State(ctx, false) }}` and `if open.Get() { ... }` whose body translates
- **THEN** the condition is a block that follows `open` in the browser, with no warning

#### Scenario: if over procedure state
- **WHEN** a shard component writes `if save.Pending() { ... }` whose body places a shard
- **THEN** generation warns that a change of the state does not render the shard again, and that the body places a shard

#### Scenario: if over shard state
- **WHEN** a shard component writes `if results.Pending() { ... }` whose body declares `State`
- **THEN** generation warns in the same way, naming the declaration of state inside a shard

### Requirement: Warnings outside a shard name shards
Outside a shard, the warning for structure that reads state and that the
browser cannot render again SHALL name the construct that stops it, and
shards as the way to render it again.

#### Scenario: if over a signal in a page
- **WHEN** a page component writes `if count.Get() > 3 { ... }` whose body places a shard
- **THEN** generation warns that the condition is rendered once on the server, that its body places a shard, and that making the component a shard with `ui.NewShard1` (or `NewShard0` to `NewShard3`) and passing the signal as its argument renders it again
