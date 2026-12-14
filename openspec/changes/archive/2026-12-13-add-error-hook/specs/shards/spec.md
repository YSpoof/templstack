## ADDED Requirements

### Requirement: Shard failures reach the error hook
The error hook SHALL be told, after the answer is written, of a shard
rendered again that returns an error or panics, whose redirect destination is
refused, or that gives `ui.Fail` a status outside 400 to 599: kind `shard`,
the shard's name, status 500. A shard that fails in a page's first render
SHALL be reported as a failure of the page.

#### Scenario: Panicking shard
- **WHEN** a request renders `hello.results` again and its component panics
- **THEN** the answer is 500 without detail, and the hook is told once with kind `shard`, name `hello.results` and status 500

#### Scenario: Shard in a page's first render
- **WHEN** a shard placed in a page panics while the page renders
- **THEN** the hook is told with kind `page`, not `shard`

### Requirement: Shard answers that are not failures
The error hook SHALL NOT be told of a shard's content, a redirect, a status
chosen with `ui.Fail`, a refused shard request (400, 403, 404, 405, 413,
415), a sent value that fails to decode during the render, or an instance
nested too deep.

#### Scenario: Chosen status
- **WHEN** a shard rendered again renders `@ui.Fail(401)`
- **THEN** the answer is 401 and the hook is not told

#### Scenario: Client gone during the render
- **WHEN** the client goes away while a shard renders again and its content returns the context's error
- **THEN** the hook is not told

#### Scenario: Value that does not decode
- **WHEN** a shard request sends a value of its own scope that fails to decode during the render
- **THEN** the answer is 400 and the hook is not told
