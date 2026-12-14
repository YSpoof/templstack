## MODIFIED Requirements

### Requirement: Snapshot bindings are checked strictly
The browser SHALL treat a signal as snapshot state only from an entry of a
signal table that carries the page's token, or the token of the shard answer
it came with, or from an entry inside a marker that carries that token, and names a key by the rule. It SHALL refuse a second signal
for the same key and an entry that binds a known signal differently; an
entry without a binding SHALL reuse the signal.

#### Scenario: Forged binding
- **WHEN** content placed as data carries a marker or a signal table without the token that binds a signal as snapshot `draft`
- **THEN** that signal is never stored nor restored
