## ADDED Requirements

### Requirement: Shard requests of another build are refused
A shard request whose `X-Templstack-Page` names another build than the
server's SHALL be answered `412 Precondition Failed` with `X-Templstack-Page`
naming the server's build, before its body is read; the shard SHALL NOT
render and no sent value SHALL be restored.

#### Scenario: Identities of an older build
- **WHEN** a page of build `b1` asks for a shard after the server was deployed as `b2`
- **THEN** the answer is 412 and no value of the request reaches a signal
