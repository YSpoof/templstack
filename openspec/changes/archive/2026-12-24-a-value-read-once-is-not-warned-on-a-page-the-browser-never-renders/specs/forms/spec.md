## ADDED Requirements

### Requirement: A form's state given to a component as a value is warned
An argument of a component call that is a string, a boolean or a number
computed from a form's `Error`, `Pending` or `Failed` SHALL be a generation
warning at the read, also for a component nested in an argument: `READ is read
once here: a component given GIVEN does not show a later LATER of a form
submitted in place; pass the form (templ Field[T any](f ui.Form[T], ...)) and
read it in the component`, GIVEN and LATER being `the text` and `error`, `the
flag` and `pending state`, or `the text` and `failure`. The form itself as an
argument, a read inside a function literal and the arguments of `@Text` and
`@Effect`, which follow the form, SHALL NOT warn. Generation SHALL still
succeed. The warning SHALL NOT be made in a function whose markup the browser
never renders, and in a component, a layout or a `csr=false` page that other
markup places its text SHALL go on with `; nothing to do where every page that
shows it is marked csr=false (no form is submitted in place there)`, as
"A value read once is not warned where the browser renders nothing"
(capability `templ-integration`) says.

#### Scenario: A form's error, pending state and failure as arguments
- **WHEN** a component calls `@Field("Name", form.Error("Name"))`, `@Flag(form.Pending())` or `@Field("Name", form.Failed())`
- **THEN** each warns at the read, naming the text and the error, the flag and the pending state, or the text and the failure, and ending with the clause of the form (`internal/templgen` `TestFormReadAsArgument`)

#### Scenario: A read inside another expression or a nested component
- **WHEN** the argument is `form.Error("Name") != ""` or `strings.ToUpper(form.Error("Name"))`, or the call is `@Wrap(Field("Name", form.Error("Name")))`
- **THEN** the warning is made at the read (`TestFormReadAsArgument`)

#### Scenario: What follows the form
- **WHEN** the form itself is given to a component, the read is inside a function literal, or it is an argument of `@Text` or `@Effect`
- **THEN** no warning is made (`TestFormReadAsArgument`)

#### Scenario: Not a failure
- **WHEN** `templstack generate` finds a form's error given to a component as text
- **THEN** it prints the warning and exits 0 (`cmd/templstack` `TestFormArgumentWarningDoesNotFail`)

#### Scenario: A form's read where nothing is submitted in place
- **WHEN** a `csr=false` page, or an unexported component that only such pages place, gives `form.Error("")` to a component
- **THEN** no warning is made for it (`internal/templgen` `TestReadOnceOnPages`, `TestReadOnceInComponents`)
