## ADDED Requirements

### Requirement: A zero handle reads at rest
A procedure, stream, shard, resource or form left at its Go zero value, an
options field a caller leaves out or a variable never assigned, SHALL read
its state alike on the server and in the browser: `Pending()` false,
`Failed()` and a form's `Error(field)` empty, a form's `Progress()`,
`Sent()` and `Total()` zero. The server SHALL write such a handle `null` in a
payload, with no form entry in the signal table; the runtime SHALL decode
it as the zero handle, with no console error.

#### Scenario: An optional shard left unset
- **WHEN** a shared component writes `disabled?={ o.Rows.Pending() || o.Form.Pending() }` and its caller leaves `Rows` unset
- **THEN** the server writes `null` for `Rows`, the binding binds with no console error, reads false and follows the form's state (`browser` `wire.zeroHandles.test.mjs`, `internal/coherence/blocks` `TestZeroHandleBlocksCoherence`)

#### Scenario: Each state read of each kind
- **WHEN** an expression reads `Pending()` or `Failed()` of a zero shard, procedure or resource, or `Pending()`, `Failed()`, `Error(field)`, `Progress()`, `Sent()` or `Total()` of a zero form
- **THEN** the browser shows what the server renders (`browser` `wire.zeroHandles.test.mjs`, `ui` `TestZeroHandleStateReads`)

### Requirement: Acting on a zero handle fails alike
A zero handle's `Call`, `Each`, `Refresh` and a resource's `Get` SHALL throw
in the browser with a message that names the method and the zero handle, as
they panic on the server. A zero form's `Reset` and `Cancel` SHALL do
nothing, as on the server.

#### Scenario: Acting on a zero handle
- **WHEN** a handler calls `Call` of a zero procedure, `Refresh` of a zero shard or `Get` of a zero resource
- **THEN** it throws `templstack: Call of a zero ui.Proc: an options field or a variable left unset; …` (and the like), and no request is sent (`browser` `wire.zeroHandles.test.mjs`, `runtime.policy.test.mjs`)

## MODIFIED Requirements

### Requirement: Procedure entries are checked
The runtime SHALL accept as a procedure's payload entry only a non-empty name,
or a pair of a non-empty name and `drop`, `latest` or `queue`, or `null`, the
zero procedure (A zero handle reads at rest). It SHALL skip, with a console
error, a binding whose entry has another form, and one whose entry gives a
procedure another policy than an earlier entry of the same page.

#### Scenario: Unknown policy
- **WHEN** a payload holds `["shop.pay","overlap"]` for a procedure
- **THEN** the binding is skipped and the console names it

#### Scenario: Two policies on one page
- **WHEN** one binding gives `shop.pay` the policy `drop` and another on the same page `queue`
- **THEN** the second binding is skipped and the console names it
