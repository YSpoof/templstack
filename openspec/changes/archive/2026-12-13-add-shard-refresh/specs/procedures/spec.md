## ADDED Requirements

### Requirement: Procedures name stale shards
`cx.Refresh(shards...)` inside a procedure SHALL make a successful answer
carry the header `X-Templstack-Refresh` with the names of the shards, joined
by `,`, each once, in the order of their first naming. Its parameter SHALL be
`ui.Shard`, which only `ui.Shard0` to `ui.Shard3` implement. An answer of a
call that did not name a shard, that failed, or that redirects SHALL NOT
carry the header.

#### Scenario: Two shards named
- **WHEN** a procedure calls `cx.Refresh(todoList)`, then `cx.Refresh(summary, todoList)`
- **THEN** the answer carries `X-Templstack-Refresh: todos.list,todos.summary`

#### Scenario: No shard named
- **WHEN** a procedure does not call `cx.Refresh`
- **THEN** the answer has no `X-Templstack-Refresh` header

#### Scenario: Panic after naming
- **WHEN** a procedure calls `cx.Refresh(todoList)` and then panics
- **THEN** the answer is a 500 without the header

#### Scenario: Redirect wins
- **WHEN** a procedure calls `cx.Refresh(todoList)` and `cx.Redirect("/done")`
- **THEN** the answer is the redirect answer without the refresh header
