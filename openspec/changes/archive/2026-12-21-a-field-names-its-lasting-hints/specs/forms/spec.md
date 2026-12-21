## MODIFIED Requirements

### Requirement: Field attributes
`{ f.Field(path)... }` on an `<input>`, `<select>` or `<textarea>` SHALL
write `name` as the path and, while the render shows an error of that path
for the instance, `aria-invalid="true"` and `aria-describedby` naming the id
of `f.ErrorFor(path)`; without an error neither, nor on a hidden input. The
path follows `Error`'s naming, rows and `f.At(key)` included; one that names
no field SHALL panic, naming the form. `{ f.Field(path, ui.DescribedBy(ids...))...
}` SHALL name the elements that describe the field, a hint shown always, by
their ids: without an error it SHALL write `aria-describedby="HINTS"`, with
one `aria-invalid="true"` and `aria-describedby="HINTS ERRORID"`, the hints
first, the ids one by one in the order written, several options in the order
written, between single spaces; none on a hidden input. The marker
`data-ts-field` SHALL carry the hints as its 4th member, the ids between single
spaces, only when there are any; a marker of three members SHALL behave as
before. An id that is empty, holds ASCII whitespace (space, tab, line feed,
form feed, carriage return) or is not valid UTF-8 SHALL panic at the render,
naming the form and the id.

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

#### Scenario: A hint without an error
- **WHEN** a page renders a field with the hint `nameHint` on a GET, and the same with an instance `f.At("7")` and the hint `h<1>`
- **THEN** the control has ` name="Name" aria-describedby="nameHint"`, the second `aria-describedby="h&lt;1&gt;"`, and the marker holds the hints as its 4th member `["refForm.field",{}],"Name","ID","nameHint"` (`rx/ref` `TestFormFieldHints`, the rows `no error`, `an instance`)

#### Scenario: A hint with an error
- **WHEN** the page renders for a failed submission with an error for `Name`, the field written with the hints `nameHint` and `more`
- **THEN** the input has `aria-invalid="true"` and `aria-describedby="nameHint more ts:refForm.field:Name"`, and the marker's 4th member is `nameHint more`; a field with no error of its own keeps `aria-describedby="ageHint"` alone (`rx/ref` `TestFormFieldHints`, the rows `an error`, `another field's error`)

#### Scenario: A hidden input is described by nothing
- **WHEN** a hidden input, or one with its own value (kind `name`), is written with a hint
- **THEN** it has `name` alone (`rx/ref` `TestFormFieldHints`, the rows `hidden`, `name`)

#### Scenario: A bad id
- **WHEN** a render writes a field with a hint that is `""`, `a b`, or holds a tab, a line feed, a form feed, a carriage return or invalid UTF-8
- **THEN** it panics with `form "refForm.field": Field: ui.DescribedBy: ID is no id: write a text without whitespace`, ID quoted (`rx/ref` `TestFormFieldBadHint`)

### Requirement: Field attributes follow errors in place
In the browser `aria-invalid` and `aria-describedby` of a control written by
`Field` SHALL follow the instance's errors, which start from those the page
rendered: set when its path gets an error from a 422 in place, removed when
the error goes (an edit of the control, a stay, `f.Reset()`, a later
answer). A control written with hints SHALL keep them: when an error appears
`aria-describedby` SHALL be `HINTS ID`, and when the error goes `HINTS`, never
removed. The hints SHALL be read once, from the 4th member of the control's
marker, which a block that renders again writes anew; a marker of three members
or four SHALL bind, and a marker whose 4th member is not a text of ids each
without ASCII whitespace between single spaces, or that has a 5th member,
SHALL be skipped with the console error `templstack: binding data-ts-field
skipped`.

#### Scenario: Error in place, then fixed
- **WHEN** a 422 in place carries an error for `Name`, then the visitor edits `Name`
- **THEN** the input gets `aria-invalid="true"` and `aria-describedby`, then loses both

#### Scenario: Page of a failed document submission
- **WHEN** the runtime starts on the 422 page of a document submission with an error for `Name`, and the visitor types in `Name`
- **THEN** the error text and the input's `aria-invalid` and `aria-describedby` go

#### Scenario: Hints stay described
- **WHEN** a field written with the hints `emailHint more` gets an error from a 422 in place, then an answer whose errors name another field, then a stay
- **THEN** its `aria-describedby` is `emailHint more`, then `emailHint more ts:signin:Email` with `aria-invalid="true"`, then `emailHint more` without `aria-invalid`, and after the stay `emailHint more` again; the field that has no hints has neither attribute (`browser/test/form.field.test.mjs`: `a field's hints stay in aria-describedby, the error's id after them while it shows`)

#### Scenario: A malformed marker
- **WHEN** a field's marker has a 4th member that is empty, holds two spaces, a leading space or a tab, is not a text, or a 5th member
- **THEN** the control is not bound and the console reports `templstack: binding data-ts-field skipped` for each (`browser/test/form.field.test.mjs`: `a malformed field marker is skipped`)

## ADDED Requirements

### Requirement: A field's hints are written alike by the server and the browser
A render in the browser of `{ f.Field(path, ui.DescribedBy(ids...))... }`
SHALL write the same attribute bytes as the server, the `aria-describedby`
and the marker `data-ts-field` with its hints member, the ids escaped as an
attribute value is, for an instance, a row's field, a checkbox and an
error shown; and a hint that is no id SHALL throw there with the same
message the server panics with.

#### Scenario: The server's bytes
- **WHEN** the table `browser/testdata/formrender.json`, which the server writes, holds fields with hints `newPwHint`, `newPwHint` and `more` with an error, `rowHint-0` on a row's field with an error, `h&<1>` on an instance whose key is `k y`, `agreeHint` on a checkbox, and ids holding quotes and a control character
- **THEN** the browser writes the same bytes for each, and none for a hidden input given a hint (`ui` `TestFormRenderTable`; `browser/test/formRender.test.mjs`: `f.Field(path) is the server's`)

#### Scenario: The same panic
- **WHEN** the browser renders a field with a hint that is `""`, `a b`, or holds a tab, line feed, form feed, carriage return or a lone surrogate
- **THEN** it throws a `Panic` with the message `ui: form "uiFormRender.plain": Field: ui.DescribedBy: ID is no id: write a text without whitespace`, ID as JSON text (`browser/test/formRender.test.mjs`: `a hint of f.Field that is no id panics, as the server's does`)

### Requirement: DescribedBy is checked at generation
`templstack generate` SHALL read the options of `f.Field(path, options...)`
where they are written and SHALL refuse, with an error at the option: an
option that is not written inline as `ui.DescribedBy(...)` (a variable, a slice
spread `opts...`, the result of another function), `ui.DescribedBy` with no id
or with a spread (`ids...`), an id that is a constant and is empty, holds ASCII
whitespace or is not valid UTF-8 (`ui.DescribedBy: "a b" is no id: write a text without
whitespace`), and an option on a hidden `<input>`, with or without its own
`value`. An alias of the `ui` import and a dot import SHALL be accepted. An
`aria-describedby` written on the element beside `Field` SHALL still be
refused, and the message SHALL name `ui.DescribedBy` as the way to name the
elements that describe the field. A constant path SHALL be checked as for a
`Field` without options. A non-constant id (an expression, a parameter, a
state's `Get()`) SHALL be accepted and is checked when it renders. The rewrite
SHALL pass the ids after `Field`'s own arguments, in a template, a block the
browser renders again and a view, and SHALL remove an import of `ui` that only
`DescribedBy` used. A generic helper SHALL be allowed to call `Field(name,
option)` on a form whose type holds a type parameter, and a block with such a
call SHALL still build.

#### Scenario: What generation refuses
- **WHEN** a template writes `aria-describedby="hint"` beside `account.Field("Name")`, an option `opt`, `opts...`, `ui.DescribedBy(ids...)`, `ui.DescribedBy()`, `ui.DescribedBy("")`, `ui.DescribedBy("ok", "a b")`, `ui.DescribedBy("a\tb")`, and `ui.DescribedBy("h")` on a hidden input with and without a `value`
- **THEN** each is an error at its position with the text the golden holds, the first naming `ui.DescribedBy`, and the valid `ui.DescribedBy("fine")` on a text input is the only line without one (`internal/templgen` `TestErrors`, the case `formhints`, `testdata/errors/formhints/errors`)

#### Scenario: A hint written in a template
- **WHEN** a template writes hints as a constant id, two ids, an expression, an id in a loop, two options on one field, and, in a block the browser renders again, a parameter and a state's value
- **THEN** the generated code passes them after the path, kind and own value, `FormField(ctx, account, "Name", "value", "", "nameHint", "nameMore")`, and the block's function passes the same (`internal/templgen` `TestGolden`, the case `formhints`)

#### Scenario: The import of ui goes with its last use
- **WHEN** `ui` is imported under another name, or dot-imported, and only `DescribedBy` uses it
- **THEN** the generated file has no import of `ui`; where a parameter has the type `ui.Form[T]` the import stays (`internal/templgen` `TestGolden`, the cases `formhintsalias`, `formhintsdot`, `formhintstype`)

#### Scenario: A hint in a generic helper
- **WHEN** a generic helper `templ genericHinted[T any](f ui.Form[T], name string)` writes `f.Field(name, ui.DescribedBy("hint-" + name))`, called with a constant path, and another block writes `Signups.Field("Email", ui.DescribedBy("emailHint", name))`
- **THEN** both blocks build, and a non-constant path of a form whose input is known still stops its block (`internal/templgen` `TestBlockFormPaths`)
