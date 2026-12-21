## MODIFIED Requirements

### Requirement: A section's code that fails to load
A code module that fails to load SHALL be remembered as failed for the
document. At start-up the page SHALL reload as for a failed `exprs.js`, unless
the server of the page's build is shown to have refused the module at its
address (a 4xx or a redirect: capability `browser-runtime`, requirement "A
start-up module that fails to load reloads once"), when the page SHALL stay
unbound without a reload; a navigation SHALL load the destination as a
document and send no probe; a shard answer SHALL fail with the text `update failed`, its content unchanged. A shard answer
superseded while its modules load SHALL change nothing.

#### Scenario: Module refused during a navigation
- **WHEN** the module's request is refused while a navigation into `admin` is under way
- **THEN** the destination loads as a document

#### Scenario: Module refused for a shard answer
- **WHEN** the module a shard answer names fails to load
- **THEN** the shard's failed text is `update failed` and its content stays

#### Scenario: Module refused at start-up
- **WHEN** the module a page names fails to import at start-up, `exprs.js` loaded, the server answers the build probe with the page's build and the module's own address with 403
- **THEN** the page does not reload and stays unbound (`browser/test/runtime.gone.test.mjs`: `a code module that fails at start-up: the module answers 403`)

#### Scenario: Module failing after start-up
- **WHEN** a code module fails to load after start-up, through `loadCode`, as for a navigation or a shard
- **THEN** no probe is sent and the page does not reload (`browser/test/runtime.gone.test.mjs`: `a code module that fails after start-up, for a navigation or a shard, sends no probe`)
