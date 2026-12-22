## MODIFIED Requirements

### Requirement: A choice that must be made
A form's input struct, and a row of a row field, SHALL take fields of type
`*bool`, `*int` and `*float64` (a named type of the base too), to tell a choice
not made from one made: a pointer field SHALL be nil when its name is absent
from the submission or sent empty, with white space only too for a number;
another text SHALL follow the rule of the type it points to, a text that does
not parse being that type's field error, with the field nil, and `false` and
`0` being values. Other pointer types (`*string`, a pointer to a struct, a
slice or a pointer, a slice of pointers) SHALL be refused when the form is
created, at program start, with a message that names the field and what is
allowed. After `ui.Again` a nil field SHALL show nothing: no `value`, no
`checked`, no option marked, and the author's `selected` and `checked` SHALL
stay; a pointer to a value shows that value. A function's own check of nil
(`ui.Invalid`) SHALL come back at the field with the placeholder shown. A
universal page whose view reads the form's input (`f.Values`) when the input has
a pointer field SHALL generate: an optional value travels as `null` or its
scalar (capability `typed-values`, requirement "Optional values travel"), so
the view shows what the server shows after a failed submission. An input that
does not travel (a field of type `int64`, a `*int64`, or any other type the
browser cannot hold) SHALL still fail generation, as any expression the browser
cannot run: the error names the form's input, the field and its type and gives
three ways out, to write its controls with `f.Field`, which gives back what was
sent, to read their initial values from a resource whose result the browser
holds, and to mark the page `//templstack:server`; `-explain` SHALL print the
same. A template's `switch` on such a field SHALL take `case nil`, compared as
Go does with nil, and SHALL refuse a `case` that names another optional value.

#### Scenario: Absent, empty and a text
- **WHEN** a body holds nothing, `Done=&Count=&Score=`, `Count=+&Score=%09`, `Done=true&Count=3&Score=0.5`, `Done=on`, or `Done=false&Count=0`
- **THEN** the first three leave every pointer field nil, the fourth gives `true`, `3` (a named `int` type) and `0.5`, the fifth `true`, the sixth pointers to `false` and `0` (`internal/render` `TestDecodePointers`)

#### Scenario: A row's pointer field
- **WHEN** a body holds `Items.0.Key=1&Items.1.Key=2&Items.1.Pick=false&Items.2.Key=3&Items.2.Pick=`
- **THEN** the rows are `1` with `Pick` nil, `2` with a pointer to `false`, `3` with nil (`internal/render` `TestDecodePointers`)

#### Scenario: A text that does not parse
- **WHEN** a body holds `Done=+`, or `Done=maybe&Count=x&Score=NaN`
- **THEN** the fields are nil with the errors `is not yes or no` for `Done`, and also `is not a whole number` for `Count` and `is not a number` for `Score` (`internal/render` `TestDecodePointers`)

#### Scenario: Another pointer type
- **WHEN** a form's input has a `*string`, a `**bool`, a `*struct`, a `*[]int` or a `[]*int` field, or a row has a `*string` field
- **THEN** `FormFields` and the row's check refuse it with a message that names the field and says that a field is a string, int, float64, bool, a pointer to an int, float64 or bool, and so on (`internal/render` `TestFormFields`, `TestRowFields`)

#### Scenario: The choice that must be made
- **WHEN** a form with a `*bool` field `PurchaseOnly`, whose select begins with a disabled placeholder the author selects, receives no body, `PurchaseOnly=`, `PurchaseOnly=maybe` and `PurchaseOnly=false`, and its function answers `ui.Invalid("PurchaseOnly", "choose one")` for nil
- **THEN** the first two are 422 with the placeholder selected and `choose one` at the field, the function having run once; the third is 422 with `is not yes or no` and the function not run; the fourth reaches the function with a pointer to `false` (`ui` `TestFormChoiceThatMustBeMade`)

#### Scenario: A page's select and radios
- **WHEN** a page has a select and radios over a `*bool`
- **THEN** a choice sent marks its option and checks its radio, an empty or malformed one keeps the placeholder, and a nil pointer after `ui.Again` leaves the placeholder (`internal/templgen/pagetest` `TestMustFormShowsAPointer`)

#### Scenario: A pointer field in a block in the browser
- **WHEN** a block has a select and radios over a `*bool` `Must`, and the submission sends `Must=`, `Must=true`, `Must=false`, `Must=maybe`, as sent and after `ui.Again`
- **THEN** the browser's markup equals the server's (`internal/coherence/blocks` `TestFormSelectsCoherence`)

#### Scenario: A view that reads a pointer input
- **WHEN** a universal page reads `offerForm.Values(Offer{Title: "a"})` of a form whose input has a `*bool` field `Done` and writes a select over it with `Field`, and another page reads `sizedForm.Values(Sized{})` of an input with an `int64` field
- **THEN** the first generates, and a generated file decodes the input as `{Title:t,Done:?b}`; the second fails `templstack generate` with exit status 1, `app.templ:5:10: in page PKG.Page: has an expression the browser cannot run: sizedForm.Values of offer.Sized, whose input has no JavaScript form (the field Sized.Size of type int64): `, followed by `write its controls with f.Field`, `read their initial values from a resource` and `or mark the page //templstack:server`, and `-explain` names the field (`cmd/templstack` `TestPointerFormValuesIsUniversal`)

#### Scenario: A translation of a pointer input read
- **WHEN** the translation of a view meets `choiceForm.Values(choiceInput{})` of a form whose input has a `*int64` field (an optional value of a sized integer, no value) `PurchaseOnly`
- **THEN** it is refused with `choiceForm.Values of rejected.choiceInput, whose input has no JavaScript form (the field choiceInput.PurchaseOnly of type *int64)` (`internal/transpile` `TestRejected`, `testdata/rejected/formvalues.go`)

#### Scenario: A switch on a pointer field
- **WHEN** a page's template switches on `v.Done` of `offerForm.Values(Offer{})` with `case nil` and a `default`, and another switches with `case w.Done`, `w` being another read of the same input
- **THEN** the first generates and a generated file compares the tag with `=== null`; the second fails with `comparing two optional bools is not supported in a reactive expression: Go compares the pointers; compare each with nil, then their values` (`cmd/templstack` `TestPointerSwitchCases`)

## ADDED Requirements

### Requirement: A failed submission shows optional values alike on the server and in the browser
A page that shows a failed submission SHALL carry, in the member `o` of its
table, the form's input with `null` for a pointer field that is nil (a control
absent or empty) and the value of one made (`false`, `"0"`, `"1.5"`), and `null`
for a sensitive pointer field, as the view's `f.Values` decodes it.

#### Scenario: The input in member o
- **WHEN** a form with `Title`, `News *bool`, `Count *int`, `Rate *float64` and a sensitive `Pin *int` fails with every choice nil and a `Pin`, with `false`, `0` and `1.5`, and with `true` and `-1`
- **THEN** the member holds the input `{"Title":"a","News":null,"Count":null,"Rate":null,"Pin":null}`, `{"Title":"","News":false,"Count":"0","Rate":"1.5","Pin":null}` and `{"Title":"","News":true,"Count":"\u002d1","Rate":null,"Pin":null}` (`internal/render` `TestOutcomeMemberOptionalValues`)

### Requirement: A choice in the example
The sign-up example of `examples/forms` SHALL ask for a newsletter with a `*bool`
select that begins with a disabled placeholder the author selects: nothing sent
or `maybe` SHALL be refused at the field with the placeholder shown, `false` and
`true` choices the welcome names, and a failure for another field keeps the
choice made.

#### Scenario: The newsletter choice
- **WHEN** the example is submitted without `Newsletter`, in place, with `maybe`, with `false` and `true`, and with `Newsletter=false` and an age that fails
- **THEN** the first is 422 with the placeholder selected and `choose yes or no` at the field (in place, `Newsletter` is the one error), `maybe` is 422 with the placeholder, the choices are 303 with `Welcome, linus! Newsletter: no` and `Newsletter: yes`, and the last is 422 with `<option value="false" selected>no</option>` (`examples/forms` `TestNewsletter`)
