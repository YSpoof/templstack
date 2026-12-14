# Spec Delta

## MODIFIED Requirements

### Requirement: Form state in expressions
A form value captured by an expression SHALL be described as a form capture.
`f.Error(x)`, `f.Pending()`, `f.Failed()`, `f.Progress()`, `f.Sent()` and
`f.Total()` SHALL translate to reads of the page's form state and count as
reactive reads, in any reactive expression and in handlers. `f.Name(r, i, x)`
SHALL translate to the name the server gives. `f.Values(...)` and
`f.Attrs()` inside a reactive expression or a handler SHALL be rejected with
a message that they run on the server only.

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

#### Scenario: Error of a row's field
- **WHEN** a row loop writes `<span>{ order.Error(order.Name("Items", i, "Price")) }</span>`
- **THEN** the span follows the error of `Items.N.Price` of that row in the browser, and the server renders the same text

#### Scenario: Same name on both sides
- **WHEN** `order.Name("Items", 12, "Price")` is computed on the server and in the browser
- **THEN** both give `Items.12.Price`
