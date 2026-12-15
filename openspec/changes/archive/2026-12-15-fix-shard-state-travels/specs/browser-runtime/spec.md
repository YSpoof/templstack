## MODIFIED Requirements

### Requirement: References resolve in the render's signal table
The runtime SHALL resolve each `[id]` and each form name a marker holds in
the signal table of the render the marker came with: the page's on load and
after a navigation in place, the answer's for a shard's new content. It
SHALL create each signal, computed or form state once, check the type the
expression declares on every reference, and create nothing no bound marker
refers to but the shard state the table holds.

#### Scenario: Two markers, one signal
- **WHEN** two handlers capture `[0]` and the table holds `[0,"i","3"]`
- **THEN** one signal holding `3` exists and a change through one handler is seen by the other

#### Scenario: Two expected types
- **WHEN** two markers refer to `[0]`, the table declares it `i`, and the second marker's expression expects `t`
- **THEN** the first binding works and the second is skipped and reported

#### Scenario: Head marker before the table
- **WHEN** a reactive attribute in the head captures a signal whose entry stands at the end of the body
- **THEN** the attribute is bound on load

#### Scenario: Navigation in place
- **WHEN** a visitor navigates in place to a page whose markers capture `[0]`
- **THEN** the new page's signal `0` holds the value of the new page's table

#### Scenario: Identity missing from the table
- **WHEN** a marker holds `[7]` and the table has no entry `7`
- **THEN** that binding is skipped, the console names its reference, and the other markers bind

#### Scenario: Entry only a kept element refers to
- **WHEN** the table holds a page-scope signal that only markers inside a whole kept element capture
- **THEN** no signal is created for it

#### Scenario: Form errors from the table
- **WHEN** two field markers capture the form `shop.order` and the table holds `["shop.order",{"Name":"is required"}]` under `f`
- **THEN** both fields show `is required` and one form state exists

## ADDED Requirements

### Requirement: Shard state no marker refers to
Before it drops a table, the runtime SHALL create, as a reference would, the
signal entries of shard scopes that no bound marker referred to: every
shard's for a page, the instance's and its nested shards' for a shard
answer, so that the scope's requests send them.

#### Scenario: Shard entry no marker refers to
- **WHEN** a page's table holds `["1:1","t","x"]` and no marker refers to it, and the shard of instance `1` then sends a request
- **THEN** the request carries `"1:1":["t","x"]`; an entry of another instance in a shard answer's table, or a page-scope entry, creates no signal

#### Scenario: Server value of an entry no marker refers to
- **WHEN** a shard answer's table holds `["1:1","i","2"]` for a signal the browser holds at `1`, no marker refers to it, and the visitor did not change it while the request was under way
- **THEN** the signal holds `2` and the next request sends `2`

