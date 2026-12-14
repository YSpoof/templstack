## ADDED Requirements

### Requirement: Optimistic values stay in the browser
A layer on a signal that is an argument of a shard, or a signal of a shard's
scope, SHALL NOT make the shard render again. Every shard request SHALL carry
signal values, never layers, so the server receives the same requests with
and without `SetOptimistic`. The server-values-win rule SHALL compare values
only: a layer is not a change by the visitor.

#### Scenario: Layer on an argument
- **WHEN** a handler layers `query`, an argument of `hello.results`, with `go` and then awaits a call
- **THEN** no shard request is sent until `query`'s value changes

#### Scenario: Request during a layer
- **WHEN** a shard request is sent while `query` holds `g` and shows the layer `go`
- **THEN** the request carries `g`

#### Scenario: Server value under a layer
- **WHEN** a shard's new content brings a server value `true` for a scope signal that shows a layer `true` over the value `false`
- **THEN** the value becomes `true` and no follow-up request is sent because of the layer

### Requirement: New content shows live layers
A binding that reads a signal with a live layer SHALL show the layer from
its first run, writing over what the server rendered, and the layer SHALL
NOT count as a kept value.

#### Scenario: Refresh lands before the run ends
- **WHEN** a shard renders again while a handler that layered `done` with `true` still awaits a second call, and the server rendered `done` as `false`
- **THEN** the new content shows `true` and no follow-up request is sent
