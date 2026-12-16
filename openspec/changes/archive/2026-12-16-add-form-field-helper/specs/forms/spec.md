## ADDED Requirements

### Requirement: Field attributes
`{ f.Field(path)... }` on an `<input>`, `<select>` or `<textarea>` SHALL
write `name` as the path and, while the render shows an error of that path
for the instance, `aria-invalid="true"` and `aria-describedby` naming the id
of `f.ErrorFor(path)`; without an error neither, nor on a hidden input. The
path follows `Error`'s naming, rows and `f.At(key)` included; one that names
no field SHALL panic, naming the form.

#### Scenario: No submission
- **WHEN** a page renders `<input { signUp.Field("Name")... }/>` on a GET
- **THEN** the input has `name="Name"` and no `value`, `aria-invalid` or `aria-describedby`

#### Scenario: Field with an error
- **WHEN** the page renders for a failed submission with an error for `Name`
- **THEN** the input has `aria-invalid="true"` and `aria-describedby` equal to the `id` that `signUp.ErrorFor("Name")` writes

#### Scenario: Another field's error
- **WHEN** the page renders for a failed submission whose only error is for `Age`
- **THEN** the `Name` input has no `aria-invalid` and no `aria-describedby`

#### Scenario: Computed path
- **WHEN** a template renders `{ f.Field(name)... }` with `name` `"Nme"`, no field of the input
- **THEN** the render panics naming the form and `Nme`

### Requirement: Values written by Field
After a failed submission of the instance `Field` SHALL write what was sent
for the field: `value` with the text sent on a text-like input, `checked`
on a checkbox or radio whose own `value` (`on` without one) was sent under
the field's name. A password or file input, a `<select>`, a `<textarea>`
and an element with its own `value` or `checked` SHALL get none, nor any
control of a sensitive field.

#### Scenario: Text kept
- **WHEN** a submission with `Name=Ann&Address.City=` fails
- **THEN** the `Name` input has `value="Ann"` and the `Address.City` input has no `value`

#### Scenario: Zero and a number that does not parse
- **WHEN** a submission with `Age=0`, then one with `Age=abc`, fails
- **THEN** the `Age` input has `value="0"`, then `value="abc"` beside `is not a whole number`

#### Scenario: Checkbox and radio
- **WHEN** a submission with `Terms=on&Plan=pro` fails, `Terms` a bool and `Plan` a string
- **THEN** the `Terms` checkbox and the radio with `value="pro"` are `checked`, the radio with `value="free"` is not

#### Scenario: No radio chosen
- **WHEN** a submission that sends no `Level`, an `int` with a radio `value="0"`, fails
- **THEN** no radio of `Level` is `checked`

#### Scenario: Password without Sensitive
- **WHEN** a submission of `Email=ann&Password=hunter2` to a form without `ui.Sensitive` fails on `Email`
- **THEN** the `<input type="password">` written with `Field` has no `value` and the page holds no `hunter2`

#### Scenario: Row and instance
- **WHEN** a submission of instance `7` with `Items.0.Qty=3` fails
- **THEN** `rf.Field(rf.Name("Items", 0, "Qty"))` of `rf := f.At("7")` writes `value="3"`, and the instance `8` writes none

### Requirement: Values written by Field after Again
When `ui.Again` replaced the input, `Field` SHALL write the input's value
instead: `value` with a string as it is or a number in its shortest form,
none for the zero value, and `checked` when the option's value decodes to
the field's value other than the zero value, or to one of a slice's.

#### Scenario: Row added
- **WHEN** the function returns `ui.Again(in)` with `in.Items[2].Qty` 4
- **THEN** the input of `Items.2.Qty` has `value="4"`

### Requirement: Error element ids
`{ f.ErrorFor(path)... }` SHALL write the `id` of the element that shows
the field's error, made of the form's name, the instance's key and the
path, without white space, the same in every render, and different for two
instances or two paths; and `aria-live="polite"`, unless the element has a
`role` or `aria-live` of its own. It SHALL panic, naming the form, for a
path that is no field of the input.

#### Scenario: Two instances
- **WHEN** a page renders `f.At("a").ErrorFor("Title")` and `f.At("a b").ErrorFor("Title")`
- **THEN** the two ids differ and neither holds a space

#### Scenario: Author's role
- **WHEN** a template writes `<p role="alert" { f.ErrorFor("Email")... }>`
- **THEN** the element has the id and no `aria-live`

### Requirement: Field and ErrorFor are checked at generation
`templstack generate` SHALL refuse `Field` that is not a spread directly on
an `<input>`, `<select>` or `<textarea>`, given twice on one element, beside
an attribute it writes (`name`, `aria-invalid`, `aria-describedby`), on an
`<input>` whose `type` is not a constant, is written inside a condition or
is a reactive attribute, or on a checkbox or radio whose `value` is; `ErrorFor` beside an `id`; and
a constant path of either that names no field.

#### Scenario: Bad path
- **WHEN** a template writes `{ signUp.Field("Emial")... }`
- **THEN** generation fails with `SignUp has no field "Emial"`

#### Scenario: Attribute written twice
- **WHEN** a template writes `<input name="Name" { signUp.Field("Name")... }/>`
- **THEN** generation fails naming the `name` attribute

#### Scenario: Not a form control
- **WHEN** a template writes `<div { signUp.Field("Name")... }>`
- **THEN** generation fails naming `<input>`, `<select>` and `<textarea>`

#### Scenario: Reactive type
- **WHEN** a template writes `<input { f.Field("Password")... } { Attr("type", If(show.Get(), "text", "password"))... }/>`
- **THEN** generation fails: the type is not written as a constant

#### Scenario: Conditional type
- **WHEN** a template writes `<input if x { type="checkbox" } else { type="text" } { f.Field("A")... }/>`
- **THEN** generation fails: the type is written inside a condition

### Requirement: Field attributes follow errors in place
In the browser `aria-invalid` and `aria-describedby` of a control written by
`Field` SHALL follow the instance's errors, which start from those the page
rendered: set when its path gets an error from a 422 in place, removed when
the error goes (an edit of the control, a stay, `f.Reset()`, a later
answer).

#### Scenario: Error in place, then fixed
- **WHEN** a 422 in place carries an error for `Name`, then the visitor edits `Name`
- **THEN** the input gets `aria-invalid="true"` and `aria-describedby`, then loses both

#### Scenario: Page of a failed document submission
- **WHEN** the runtime starts on the 422 page of a document submission with an error for `Name`, and the visitor types in `Name`
- **THEN** the error text and the input's `aria-invalid` and `aria-describedby` go

### Requirement: Declaring sensitive fields
`ui.Sensitive(paths...)`, an option of `ui.NewForm`, SHALL name fields that
are never given back. A path that is no field of the input, a row's field,
a file field, or one given twice, SHALL panic at start, naming the form.

#### Scenario: Unknown path
- **WHEN** a form of `SignIn` is created with `ui.Sensitive("Pasword")`
- **THEN** the program panics naming the form and `Pasword`

### Requirement: Sensitive fields are never given back
A sensitive field SHALL be its zero value in `f.Values` after a failed
submission, `ui.Again` included, and `Field` SHALL write no value for it.
After a 422 in place or a stay that keeps the values, the runtime SHALL
empty the form's controls of that name and send each `input` and `change`,
so a signal bound to one follows. Answers in place never carry values.

#### Scenario: Password after a failure
- **WHEN** a submission of `Email=a@b&Password=hunter2` to a form with `ui.Sensitive("Password")` fails
- **THEN** `f.Values(init).Password` is `""`, `Email` is `a@b`, and the page holds no `hunter2`

#### Scenario: Password in place
- **WHEN** the same submission is answered 422 in place
- **THEN** the password input is empty and the email input keeps `a@b`

#### Scenario: Bound password
- **WHEN** the password input is bound to a signal, plain, lazy or debounced, and the answer is a 422 in place
- **THEN** the signal is `""` and the answer's error for `Password` shows

## MODIFIED Requirements

### Requirement: Reading errors and values
`f.Error(field)` SHALL give the message for the field (`""` the form-level
one) of the submission the render shows, or `""`. `f.Values(initial)` SHALL
give the input of a failed submission of `f` that the render shows, the one
`ui.Again` gave or else the decoded one, its file fields and sensitive
fields cleared, else `initial`. `f.Pending()` SHALL be false and
`f.Failed()` empty on the server. Outside a failed submission of `f` the
errors SHALL be empty.

#### Scenario: Edit form
- **WHEN** a page renders `{{ v := edit.Values(Profile{Name: user.Name}) }}` on a GET
- **THEN** `v.Name` is the user's name

#### Scenario: Values after failure
- **WHEN** the same page renders for a failed submission with `Name=Ann`
- **THEN** `v.Name` is `Ann`

#### Scenario: Another form on the page
- **WHEN** a page holds forms `a` and `b` and `a` failed
- **THEN** `b.Error("X")` is empty and `b.Values(init)` is `init`

#### Scenario: Rows after failure
- **WHEN** a page renders for a failed submission of three rows whose second has `Items.1.Description=Hose&Items.1.Quantity=abc`
- **THEN** `v.Items` holds three rows, the second with `Description` `Hose` and `Quantity` 0, and `f.Error("Items.1.Quantity")` is `is not a whole number`

#### Scenario: Values given by Again
- **WHEN** the function appends an empty row to two submitted rows and returns `ui.Again(in)`
- **THEN** `v.Items` holds three rows in the page rendered again

#### Scenario: File field in the input of Again
- **WHEN** a form with `Avatar *multipart.FileHeader` receives a file and its function returns `ui.Again(in)`
- **THEN** `f.Values(init).Avatar` is `nil` in the page rendered again

### Requirement: Form methods are rewritten in templates
In a template `templstack generate` SHALL rewrite `f.Attrs()`, `f.Error(x)`,
`f.Values(v)` and `f.Field(x)` to `ref.FormRef(ctx, f)`,
`ref.FormError(ctx, f, x)`, `ref.FormValues(ctx, f, v)` and
`ref.FormField(ctx, f, x, ...)`, which read the render's context. The
methods themselves SHALL panic, naming the form and the ref form.

#### Scenario: Error read in Go code
- **WHEN** Go code outside a template calls `signup.Error("Email")`
- **THEN** it panics naming `ref.FormError(ctx, f, field)`
