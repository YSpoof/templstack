## ADDED Requirements

### Requirement: Names of procedures and shards in the browser follow the server's rule
The browser SHALL take a procedure's name (a payload entry) and a shard's name (a
start comment) only if it is of the server's rule of names, `[A-Za-z0-9][A-Za-z0-9._-]*`,
since the name is the last segment of its request's address and `..` would
resolve to the directory above the endpoint. A start comment whose name is outside
the rule SHALL be malformed; a procedure entry whose name is outside it SHALL skip
its binding with an error that says `skipped`, send no request, and not be read as an
entry (`procedure expected`). The marker's reader and the policy's rule SHALL agree
for every name.

#### Scenario: A shard's start comment
- **WHEN** the comments `app.cards 1 []`, `.. 1 []`, `. 1 []`, `a/b 1 []`, `-a 1 []` and `a?b 1 []` are read
- **THEN** the first reads the name `app.cards`, the others throw an error naming the name, and for `a`, `A1.b-c_d`, `0`, `a.`, `.a`, `_a`, `a:b`, `a%2F`, `é` and `""` the marker's reader and `isShardName` give the same answer (`browser` `runtime.defer.test.mjs`: `a start comment whose name is outside the rule of names is malformed`)

#### Scenario: A procedure entry
- **WHEN** an entry names `..`, `.`, `a/b`, `a b`, `-a` or `a?b`, as a name alone, with a policy, or with a policy and resources, and its button is clicked
- **THEN** no request is sent, an error that says `skipped` is reported, and the entry is no procedure entry (`browser` `runtime.policy.test.mjs`: `a procedure entry whose name is outside the rule of names skips its binding`)

#### Scenario: The path
- **WHEN** a procedure named `A1.b-c_d` is called
- **THEN** the request goes to `/_templstack/call/A1.b-c_d` (`browser` `runtime.procedure.test.mjs`: `the procedure name is the last segment of the path`)
