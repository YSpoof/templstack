## ADDED Requirements

### Requirement: Password inputs of method components and of controls shown as text
A password input written in a method component SHALL be registered as one
written in a function component. The registration SHALL name the input type
itself, so a type declared inside a function is not marked by the package-level
type of the same name, and a registration made once `ui.Assets` ran SHALL
panic. The runtime SHALL remember, when it binds a form, which controls are
password inputs, and empty them after a 422 in place or a stay that keeps the
values whatever their `type` is at submission.

#### Scenario: A method component
- **WHEN** a method component writes `<input type="password" { f.Field("Password")... }/>` in a branch the render does not take, and the form's handler refuses a submission
- **THEN** the outcome holds no value of the field (`internal/templgen/pagetest` `TestMethodPasswordsRegistered`)

#### Scenario: A local type and a late registration
- **WHEN** a function declares a type named as a registered package-level input type, and when passwords are registered after `ui.Assets` ran
- **THEN** the local type's form is not marked (`ui` `TestRegisteredPasswordsLocalType`) and the late registration panics (`ui` `TestRegisterPasswordsAfterStart`)

#### Scenario: A password shown as text
- **WHEN** a control bound as a password input has its type switched to `text` and the submission is answered 422 in place, or stays keeping the values
- **THEN** the control is emptied and `input` and `change` fire (`browser` `form.field.test.mjs`: `a password input shown as text is emptied after …`)
