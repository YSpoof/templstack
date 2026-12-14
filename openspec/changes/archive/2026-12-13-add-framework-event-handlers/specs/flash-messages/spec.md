## MODIFIED Requirements

### Requirement: The flash event
On an answer to a procedure call or a form submission that carries
`X-Templstack-Flash`, the runtime SHALL dispatch `templstack:flash` on the
document once, not bubbling, not cancelable, `detail` `{ kind, text }`: for
a procedure's result after `Failed()` is cleared and `Pending()` and the
policy turn ended; for a form's 422 after its errors are set and `Pending()`
ended; for a stay after the shards are asked for and `Pending()` ended. It
SHALL come before the answer's application events.

#### Scenario: Toast after a stay
- **WHEN** a stay answer carries `X-Templstack-Flash: success%3AAdded`
- **THEN** `templstack:flash` is dispatched on the document with detail `{ kind: "success", text: "Added" }` before the answer's application events

#### Scenario: Procedure no longer pending
- **WHEN** the answer of a `save` call carries a flash and a listener of `templstack:flash` reads whether `save` is pending
- **THEN** it reads not pending, and the code that awaits the call has not resumed yet
