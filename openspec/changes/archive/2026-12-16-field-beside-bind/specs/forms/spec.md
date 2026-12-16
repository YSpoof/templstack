## ADDED Requirements

### Requirement: Field beside a binding
`Field` SHALL write no `value` or `checked` on an element with a binding
spread on it (`Bind`, `BindAt`, `BindField`, `BindGroup`), or with a
reactive `Attr` or `Attrs` named `value` (a text-like input) or `checked`:
it writes the name and the aria attributes only, as beside the element's
own `value` or `checked`.

#### Scenario: Bound text input after a failure
- **WHEN** a submission with `Email=ann` fails on `Email`, and the page writes `<input { f.Field("Email")... } { Bind(email)... }/>` with `email := State(ctx, "bound")`
- **THEN** the input has one `value`, `value="bound"`, beside `aria-invalid="true"`

#### Scenario: Bound checkbox
- **WHEN** a template writes `<input type="checkbox" { f.Field("Terms")... } { Bind(terms)... }/>`
- **THEN** only the binding writes `checked`

### Requirement: Sensitive controls written during a submission
The runtime SHALL record what each control of a sensitive field holds as a
submission's body is built. A control that holds something else when the
answer arrives (written again by the visitor or a script while the request
was in flight), or that was added since, SHALL be left as it is, with no
`input` or `change`.

#### Scenario: Token renewed during the submission
- **WHEN** a script writes a new token into a sensitive control while the submission is in flight, and the answer is a 422 in place or a stay that keeps the values
- **THEN** the control keeps the new token and gets no `input` or `change`

## MODIFIED Requirements

### Requirement: Sensitive fields are never given back
A sensitive field SHALL be its zero value in `f.Values` after a failed
submission, `ui.Again` included, and `Field` SHALL write no value for it.
After a 422 in place or a stay that keeps the values, the runtime SHALL
empty the form's controls of that name that still hold what was submitted
and send each `input` and `change`, so a signal bound to one follows.
Answers in place never carry values.

#### Scenario: Password after a failure
- **WHEN** a submission of `Email=a@b&Password=hunter2` to a form with `ui.Sensitive("Password")` fails
- **THEN** `f.Values(init).Password` is `""`, `Email` is `a@b`, and the page holds no `hunter2`

#### Scenario: Password in place
- **WHEN** the same submission is answered 422 in place
- **THEN** the password input is empty and the email input keeps `a@b`

#### Scenario: Bound password
- **WHEN** the password input is bound to a signal, plain, lazy or debounced, and the answer is a 422 in place
- **THEN** the signal is `""` and the answer's error for `Password` shows
