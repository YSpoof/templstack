## ADDED Requirements

### Requirement: Derived value over a form
The expression of a `Derived` SHALL be able to read `Error`, `Failed`,
`Pending` and `Values` of a form or of a form instance, and the render SHALL
NOT fail for it. The derived value's captures SHALL carry the form as a
marker's do, with the errors of the failed submission the render shows, also
when a second derived value reads the first. The server and the browser SHALL
render it alike, on a fresh page and after a failed submission of the form or
of the instance, `Values` in the browser reading the submitted input that the
page's table carries. In the browser it SHALL follow the form's errors,
pending and failed state in place, with and without a signal table.

A span that shows a derived value computed from a form whose outcome the page
shows SHALL count in the frame digest, also when the outcome holds no errors.
The outcome of another instance SHALL NOT make it count.

#### Scenario: Derived value that reads a form's error
- **WHEN** a template writes `{{ d := Derived(ctx, signup.Error("Email")) }}`, shows a second derived value over `d`, and renders fresh or for a failed submission, of the form or of the instance `signup.At("7")`
- **THEN** the render succeeds and the capture is `["NAME",ERRORS]` or `["NAME","7",ERRORS]`, `ERRORS` being empty unless the shown submission is that instance's

#### Scenario: Block rendered in the browser
- **WHEN** a block shows values derived from `Error`, `Failed` and `Values` of a form and of an instance, and the browser renders it from the block's captures, fresh, after the form failed and after the instance failed
- **THEN** its markup is the server's

#### Scenario: Page view
- **WHEN** a page with such derived values renders fresh, after a failed submission of the form and after one of the instance
- **THEN** the view renders what the server rendered

#### Scenario: Submission in place
- **WHEN** derived values over `Error` and over `Pending` and `Failed` are shown, inline or from the signal table, for a form or for an instance, and it is submitted by the runtime
- **THEN** they show the pending state, then the errors of a 422 answer; an edit of the field clears its error; a request answered 500 shows `status 500`

#### Scenario: Values of the shown submission
- **WHEN** the page's table carries the input of a failed submission of the instance and a derived value reads its `Values`
- **THEN** the derived value is computed from that input

#### Scenario: Submitted value counts in the frame
- **WHEN** a layout shows, beside URL state or live state, a derived value over a form's `Values`, and two failed submissions of that form differ in the value sent
- **THEN** the two frame digests differ

#### Scenario: Form without an outcome
- **WHEN** a layout shows such a derived value beside URL state, no submission failed, and two requests differ in the URL state alone
- **THEN** the two frame digests are equal

#### Scenario: Outcome without errors and another instance
- **WHEN** a span shows a derived value over URL state and a form instance, and the page shows that instance's outcome, with or without errors
- **THEN** the span counts in the frame digest, and a span over another instance of the form does not
