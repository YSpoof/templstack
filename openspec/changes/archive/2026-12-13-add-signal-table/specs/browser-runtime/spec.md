## ADDED Requirements

### Requirement: References resolve in the render's signal table
The runtime SHALL resolve each `[id]` and each form name a marker holds in
the signal table of the render the marker came with: the page's on load and
after a navigation in place, the answer's for a shard's new content. It
SHALL create each signal, computed or form state once, check the type the
expression declares on every reference, and create nothing no bound marker
refers to.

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
- **WHEN** the table holds a signal that only markers inside a whole kept element capture
- **THEN** no signal is created for it and a shard request does not send it

#### Scenario: Form errors from the table
- **WHEN** two field markers capture the form `shop.order` and the table holds `["shop.order",{"Name":"is required"}]` under `f`
- **THEN** both fields show `is required` and one form state exists

### Requirement: Inline entries keep working
The runtime SHALL bind markers that carry their captures inline, as a
render without a table writes them, exactly as before this change.

#### Scenario: Static output with the runtime
- **WHEN** a page served as a file was rendered through `ui.NewContext` with `@ui.Scripts()` and holds `[0,"i","0"]` in its markers
- **THEN** its counter works

### Requirement: The signal table needs the token
The runtime SHALL read as a render's table only the last comment `ts= TOKEN
TABLE` of the page, or of the shard answer, whose token is the one announced
for that render. A table that is not well formed (members other than `s` and
`f`, a malformed entry, an identity or a form name twice) SHALL be refused
whole, with one report.

#### Scenario: Forged table in user HTML
- **WHEN** user HTML in the page holds a `ts=` comment with a guessed or missing token that redefines signal `0`
- **THEN** it is ignored and signal `0` holds the value of the real table

#### Scenario: Identity twice
- **WHEN** the table of the page holds two entries for identity `0`
- **THEN** no marker that refers to the table binds and the console reports a malformed signal table once

### Requirement: A page without its table
When markers under a root refer to a table and the root has none, the
runtime SHALL bind none of those markers, SHALL report it with one console
error for the root, and SHALL create no signal for them.

#### Scenario: Page cut in transit
- **WHEN** a page whose body ends before its table, with forty markers that refer to identities, is bound
- **THEN** none of those forty binds, one console error says the signal table is missing, and the markers that capture no signal, derived value or form bind

### Requirement: The table is released after binding
The runtime SHALL drop a parsed table once the binding pass that read it
ends, SHALL remove the page's table comment from the document once read,
and SHALL never insert a shard answer's table into the document; later
requests carry live values and need neither.

#### Scenario: After load
- **WHEN** a page with a table is bound
- **THEN** the document holds no `ts=` comment and the page works

#### Scenario: Shard answers
- **WHEN** a shard renders again twice, also when its morph fails and the content is replaced from a fresh parse
- **THEN** the document holds no `ts=` comment and the new content is bound against the answer's table

#### Scenario: Nested shard argument
- **WHEN** a shard answer places a nested shard whose argument is a signal of the outer shard's scope
- **THEN** the nested shard's argument resolves in the answer's table and the nested shard sends no request

#### Scenario: Server value wins in the table
- **WHEN** a shard's draft signal held `milk` in the request and the answer's table holds `""` for it
- **THEN** the browser's draft is empty afterwards

### Requirement: Kept state in the new content
A binding of a shard's new content that reads state whose browser value was
kept over the answer's table entry, or state the browser alone holds, SHALL
write on its first run, as for inline entries.

#### Scenario: Kept value read through the table
- **WHEN** the visitor toggles a scope signal during the request and the answer's table holds the old value
- **THEN** the binding that reads it shows the browser's value and one follow-up request is sent
