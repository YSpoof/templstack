## ADDED Requirements

### Requirement: Direct uploads in a submission
`uitest.Direct(field, filename, content)` SHALL, before `Submit` sends the
form, upload the file as the runtime does: the begin hook, a PUT of each
part to its URL over a plain HTTP client, sign when needed, the complete
hook, and then send the stored token as the field's value. A begin or
complete answered 422 SHALL be the answer `Submit` returns; any other
failure SHALL fail the test, naming the step.

#### Scenario: Upload to a fake store
- **WHEN** a test submits a form with `Direct` through `uitest.Direct("Cover", "a.png", data)` against an `httptest` store
- **THEN** the store receives the bytes and the form's function receives `Cover` with the reference `Begin` returned

#### Scenario: Begin refuses
- **WHEN** `Begin` returns an `Invalid` error for the file
- **THEN** `Submit` returns that 422 answer, whose `FormErrors` hold the error, and sends no submission

### Requirement: Stored files in a submission
`uitest.Stored(field, ref, name, typ, size)` SHALL send a stored token for
the field sealed as the framework seals one, so a test reaches the form's
function without a store. A stored field without either option SHALL be
sent empty.

#### Scenario: The function alone
- **WHEN** a test submits with `uitest.Stored("Cover", "asset-1", "a.png", "image/png", 3)`
- **THEN** the function receives `Cover` with those values and no hook runs
