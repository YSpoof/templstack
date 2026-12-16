## MODIFIED Requirements

### Requirement: Declaring a procedure
`ui.NewProc0` to `ui.NewProc3` SHALL create a procedure from a unique name and
a function that takes `*ui.Cx` and zero to three arguments and returns one
value. Arguments and result SHALL be values of the reactive vocabulary:
`bool`, `int`, `float64`, `string`, structs and slices of those, or named
types of these. Creating two procedures with the same name, or a procedure
with the name of a stream or a resource, SHALL panic at start-up.

#### Scenario: Declared at package level
- **WHEN** a package declares `var double = ui.NewProc1("math.double", func(cx *ui.Cx, n int) int { return n * 2 })`
- **THEN** the program has an endpoint for `math.double`

#### Scenario: Duplicate name
- **WHEN** two procedures are created with the name `math.double`
- **THEN** the program panics while starting, naming the procedure

#### Scenario: Name of a resource
- **WHEN** a procedure is created with the name of a resource
- **THEN** the program panics while starting, naming the procedure

### Requirement: Procedures name stale shards
`cx.Refresh(items...)` inside a procedure SHALL make a successful answer
carry the header `X-Templstack-Refresh` with the names of the shards among
items, joined by `,`, each once, in the order of their first naming. Its
parameter SHALL be `ui.Refreshable`, which only shards and resources
implement; resources go in their own header. An answer of a call that did
not name a shard, that failed, or that redirects SHALL NOT carry the header.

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

#### Scenario: A resource named
- **WHEN** a procedure calls `cx.Refresh(posts)`
- **THEN** the answer carries `X-Templstack-Resources: posts.list` and no `X-Templstack-Refresh`
