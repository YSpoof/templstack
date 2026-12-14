# Spec Delta

## MODIFIED Requirements

### Requirement: Form state in expressions
A form value captured by an expression SHALL be described as a form capture.
`f.Error(x)`, `f.Pending()`, `f.Failed()`, `f.Progress()`, `f.Sent()` and
`f.Total()` SHALL translate to reads of the page's form state and count as
reactive reads, in any reactive expression and in handlers. `f.Values(...)`
and `f.Attrs()` inside a reactive expression or a handler SHALL be rejected
with a message that they run on the server only.

#### Scenario: Error text
- **WHEN** a template writes `<span>{ signup.Error("Email") }</span>`
- **THEN** the span is a reactive text that follows the form's errors in the browser

#### Scenario: Pending attribute
- **WHEN** a template writes `disabled?={ signup.Pending() }`
- **THEN** the attribute follows the form's pending state

#### Scenario: Values in a handler
- **WHEN** a handler reads `signup.Values(Signup{})`
- **THEN** generation fails with a message that `Values` runs on the server only

#### Scenario: Progress value
- **WHEN** a template writes `<progress value={ upload.Progress() }>`
- **THEN** the attribute follows the upload's progress in the browser, and is `0` in the page the server renders

## ADDED Requirements

### Requirement: Cancelling a form in a handler
`f.Cancel()` SHALL translate, as a statement of a handler only, to stopping
the form's submission under way. Anywhere else in a reactive expression it
SHALL be rejected with a message that `Cancel` belongs in a handler.

#### Scenario: Cancel in a handler
- **WHEN** a template writes a click handler whose body is `upload.Cancel()`
- **THEN** the click stops the form's submission

#### Scenario: Cancel in an expression
- **WHEN** a reactive expression that is no handler calls `upload.Cancel()`
- **THEN** generation fails with a message that `Cancel` belongs in a handler
