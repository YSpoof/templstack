## MODIFIED Requirements

### Requirement: Invalidate on a shard that is not live
`ui.Invalidate` of a shard never created or registered without `ui.Live`
SHALL panic in development mode and in a test binary, naming the shard and
`ui.Live`. Otherwise it SHALL do nothing, log an error once per shard, and
tell the error hook once with kind `live`, the shard's name, status 0 and a
nil request.

#### Scenario: Development mode
- **WHEN** `ui.Invalidate(results)` is called in development mode for a shard registered without `ui.Live`
- **THEN** it panics with a message naming `hello.results` and `ui.Live`

#### Scenario: Production job goroutine
- **WHEN** a job goroutine of a production build calls `ui.Invalidate(results)` twice on an error path
- **THEN** the process keeps running, one error is logged, and the hook is told once with kind `live` and a nil request

#### Scenario: A test binary
- **WHEN** `ui.Invalidate(shardNone)` is called in a test binary that is not in development mode, for a shard registered without `ui.Live`, and for one never created
- **THEN** it panics naming the shard and `ui.Live`, as it did when the test binary was told by package `testing` (`ui` `TestLiveMisuseDevelopment`)
