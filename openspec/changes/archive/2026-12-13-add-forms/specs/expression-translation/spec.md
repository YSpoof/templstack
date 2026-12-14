## ADDED Requirements

### Requirement: Form state in expressions
A form value captured by an expression SHALL be described as a form capture.
`f.Error(x)`, `f.Pending()` and `f.Failed()` SHALL translate to reads of the
page's form state and count as reactive reads, in any reactive expression and
in handlers. `f.Values(...)` and `f.Attrs()` inside a reactive expression or
a handler SHALL be rejected with a message that they run on the server only.

#### Scenario: Error text
- **WHEN** a template writes `<span>{ signup.Error("Email") }</span>`
- **THEN** the span is a reactive text that follows the form's errors in the browser

#### Scenario: Pending attribute
- **WHEN** a template writes `disabled?={ signup.Pending() }`
- **THEN** the attribute follows the form's pending state

#### Scenario: Values in a handler
- **WHEN** a handler reads `signup.Values(Signup{})`
- **THEN** generation fails with a message that `Values` runs on the server only
