## MODIFIED Requirements

### Requirement: Acting on a zero handle fails alike
A zero handle's `Call`, `Each`, `Refresh` and a resource's `Get` SHALL throw
in the browser with a message that names the method and the zero handle, as
they panic on the server. A zero form's `Reset` and `Cancel` SHALL do
nothing, as on the server. Placing a zero shard in a template, with
`Component`, `Component1`, `Defer` or `Lazy`, SHALL fail the render with an
error that names the zero shard, never a nil dereference.

#### Scenario: Acting on a zero handle
- **WHEN** a handler calls `Call` of a zero procedure, `Refresh` of a zero shard or `Get` of a zero resource
- **THEN** it throws `templstack: Call of a zero ui.Proc: an options field or a variable left unset; …` (and the like), and no request is sent (`browser` `wire.zeroHandles.test.mjs`, `runtime.policy.test.mjs`)

#### Scenario: Placing a zero shard
- **WHEN** a template places a zero `ui.Shard0` with `Component()`, a zero `ui.Shard1` with `Component(1)`, or a zero shard with `Defer` or `Lazy`
- **THEN** each render fails with an error containing "a zero ui.Shard was placed" (`ui` `TestZeroShardPlaced`)
