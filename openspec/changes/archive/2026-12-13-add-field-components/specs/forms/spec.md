## ADDED Requirements

### Requirement: Forms passed to components
A form passed to a component as a parameter of type `ui.Form[T]`, also in a
generic component or as a field of an options struct, SHALL behave as the
form's own variable:
`f.Error(name)`, `f.Pending()` and `f.Failed()` SHALL render on the server
and follow the form's state in the browser, in text, reactive attributes and
`Class` conditions. A field name that is not a constant SHALL NOT be checked
at generation; a name the form does not have SHALL read `""`.

#### Scenario: Shared field component after a failed document submission
- **WHEN** `templ Field(f ui.Form[SignUp], name, label, value string)` writes `{ Class("input", "input-error", f.Error(name) != "")... }`, `aria-invalid={ If(f.Error(name) != "", "true", "false") }` and `{ f.Error(name) }`, the page calls it for `Name` and `Email`, and a submission without JavaScript fails on `Email`
- **THEN** the answer is 422 and the `Email` input has `class="input input-error"` and `aria-invalid="true"` with its error text next to it, while the `Name` input has `class="input"` and `aria-invalid="false"`

#### Scenario: Shared field component after a submission in place
- **WHEN** the same form is submitted by the runtime and fails
- **THEN** the answer is 422 with the errors as JSON, and every expression of the component that reads `f.Error(name)` captures the form and the field's name, so it is evaluated again from those errors

#### Scenario: Form in an options struct
- **WHEN** a component takes `o FieldOptions` holding the form, the name and a signal, and writes `aria-invalid={ If(o.Form.Error(o.Name) != "", "true", "false") }`, `{ o.Form.Error(o.Name) }` and `{ Bind(o.Value)... }`
- **THEN** a failed submission without JavaScript renders the error state and text for that field, and each expression captures `o.Form` and `o.Name`, so it follows the form's errors in the browser
