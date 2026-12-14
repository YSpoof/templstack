## ADDED Requirements

### Requirement: Updated content holds only the new render's markers
After a shard's content is updated in place, every marker in it, attribute or
comment, SHALL be the response's, carrying the token of the response's
header; a marker a kept element had and the response lacks SHALL be removed.
The content SHALL be bound with that token only, so a marker carrying the
token of an earlier render binds nothing.

#### Scenario: Kept element with an old marker
- **WHEN** a kept element carried a reactive attribute marker with the old response's token and the new response renders the element without it
- **THEN** the marker attribute is gone and nothing on the element follows that signal

#### Scenario: Kept element with a new marker
- **WHEN** a kept element gains a handler marker carrying the new token
- **THEN** the handler fires on the next click

### Requirement: An update binds as a replacement does
An update in place SHALL release the old content's owner before it changes
any node, and SHALL bind the content under a new owner afterwards, in the
same task, with the same rules for kept browser values, redeclared signals
and the follow-up request as a replacement. Nested shards in the content
SHALL be released with it and bound anew, sending no request of their own.

#### Scenario: Nested shard after an update
- **WHEN** a shard holding a nested shard is updated in place
- **THEN** the nested shard's old bindings are stopped, its content is bound anew and it sends no request

#### Scenario: Kept value through an update
- **WHEN** the visitor toggles a scope signal during the request and the response renders the old value
- **THEN** the binding that reads it shows the browser's value and one follow-up request is sent, as with a replacement
