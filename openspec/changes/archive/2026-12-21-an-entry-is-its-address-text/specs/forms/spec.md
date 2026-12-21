## MODIFIED Requirements

### Requirement: Field and ErrorFor are checked at generation
`templstack generate` SHALL refuse `Field` that is not a spread directly on
an `<input>`, `<select>` or `<textarea>`, given twice on one element, beside
an attribute it writes (`name`, `aria-invalid`, `aria-describedby`), on an
`<input>` whose `type` is not a constant, is written inside a condition or
is a reactive attribute, or on a checkbox or radio whose `value` is; a hidden
`<input>` over a `bool` field, a row's included, that writes its `value` in no
way that is always written, or writes an empty one, which would send `""`, no
bool, on every submission (a hidden input over a `*bool`, where `""` is nil,
may go without one); `ErrorFor` beside an `id`; and a constant path of either
that names no field. A hidden input over a `bool` SHALL write `value="true"`,
`value="false"` or `value={ expr }`, or have its value bound (`{ Bind(s)... }`
of a string signal) or reactive (`{ Attr("value", …)... }`), the value then
being the signal's, which the author keeps `true` or `false`; none, a bare `value`,
`value=""`, one inside an `if` (the `else` branch's included) and
`value?={ … }` SHALL be refused with `a hidden <input> with f.Field() over a
bool needs a value written outside a condition: value="true" or
value="false", the value the form carries, or for a computed one value={
strconv.FormatBool(x) } (with none, or an empty one, it sends "", which is no
bool)`. A checkbox the generator cannot make a pair of `checked` and
`disabled` for is refused too (requirement "The author's checked on a
checkbox is its initial state").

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

#### Scenario: A hidden input over a bool
- **WHEN** a template writes a hidden `{ signup.Field("Agree")... }` over a `bool` without a `value`, the same with `if kind != "" { value="true" }`, with `value?={ kind != "" }`, and over a row's `bool` without one
- **THEN** generation fails for each with `a hidden <input> with signup.Field() over a bool needs a value written outside a condition: value="true" or value="false", the value the form carries, or for a computed one value={ strconv.FormatBool(x) } (with none, or an empty one, it sends "", which is no bool)`, at the position of the `Field` call (`internal/templgen` `TestErrors`, the case `formfields`, its lines `bad.templ:29:25`, `32:25`, `33:25` and `34:47`)

#### Scenario: A hidden input over a bool with a bare value or a value in each branch
- **WHEN** a template writes a hidden `{ signup.Field("Agree")... }` over a `bool` with a bare `value`, and with `if kind != "" { value="true" } else { value="false" }`
- **THEN** generation fails for each with the same message, naming `value={ strconv.FormatBool(x) }` for a computed value (`internal/templgen` `TestErrors`, the case `formfields`, its lines `bad.templ:36:31` and `37:79`)

#### Scenario: A hidden input over a bool that writes its value
- **WHEN** a hidden input over a `bool` writes `value="true"` or `value={ kind }`, and one over a `*bool` writes none
- **THEN** generation accepts each (`internal/templgen` `TestErrors`, the case `formfields`: no error for its lines 30, 31 and 35)

#### Scenario: A hidden input over a bool with an empty value
- **WHEN** a template writes a hidden `{ signup.Field("Agree")... }` over a `bool` with `value=""`
- **THEN** generation fails with the same message, at the position of the `Field` call (`internal/templgen` `TestErrors`, the case `formfields`, its line `bad.templ:38:34`)

#### Scenario: A hidden input over a bool bound to a bool signal
- **WHEN** a template writes a hidden `{ signup.Field("Agree")... }` over a `bool` beside `{ Bind(flag)... }` of a `bool` signal, which writes no `value`
- **THEN** generation fails with the same message (`internal/templgen` `TestErrors`, the case `formfields`, its line `bad.templ:40:25`)

#### Scenario: A hidden input whose value is bound or reactive
- **WHEN** a hidden input over a `bool` `Terms` writes `{ Bind(name)... }` of a string signal, or `{ Attr("value", name.Get())... }`, beside `{ signup.Field("Terms")... }`
- **THEN** generation accepts each and the value is the signal's (`internal/templgen` `TestGolden`, the case `formfields`, `testdata/golden/formfields/fields.templ`, `Bound`: the hidden inputs over `Terms`)


### Requirement: The author's checked on a radio is its initial state
On a radio with `f.Field`, a `checked` the author writes (bare, `checked?={ cond }`
or inside an `if`) SHALL be the radio group's initial state: it
SHALL be written after `Field`'s attributes, and only while the render knows no
text sent for the field. Once a failed submission sent a text for the field,
only the radio whose own `value` equals it SHALL be checked, as sent whatever
the field's type, and none SHALL be for a text no radio holds, so that the
browser, which shows the last checked radio of a name, never shows the author's
later radio and a second submission sends what the visitor chose; over a
`*bool` the field is then nil. A field the submission did not send, and, after
`ui.Again`, a field held at its zero value that was not sent or nil, SHALL keep
the author's `checked`. The server, the view and a block the browser renders
SHALL write the same markup.

#### Scenario: What a radio group shows
- **WHEN** a group of two radios `pro` and `team`, `team` the author's `checked`, is written with a form's `Field("Plan")` and rendered first, after a failure that did not send `Plan` (only `Name`), after one that sent `Plan=pro`, one that sent `Plan=team` and one that sent `Plan=gold`
- **THEN** the radios checked are `team`, `team`, `pro`, `team` and none (`rx/ref` `TestCheckedInitialRef`)

#### Scenario: A page's radios over a pointer
- **WHEN** a page writes two radios over a `*bool` `Buy`, the later `false` the author's `checked`, and the submission sent nothing, `Buy=`, `Buy=true`, `Buy=false` or `Buy=maybe`, as sent, and after `ui.Again` `Buy=` (nil), `Buy=false` and `Buy=true`
- **THEN** the radios checked are `false`, none, `true`, `false` and none; after `ui.Again` `false` (the author's, for the nil field), `false` and `true` (`internal/templgen/pagetest` `TestMustFormShowsAPointer`)

#### Scenario: Radios in the browser
- **WHEN** a radio's `checkedInitial` runs for the field of a form that shows no outcome, another field's text, `Plan=pro` and `Plan=` sent
- **THEN** it writes ` checked` for the first two and nothing for the other two, and nothing when the author's condition is false (`browser/test/boundSelect.test.mjs`: `a form's radio keeps the author's checked while nothing was sent for its field`); a block with radios over `Must` renders the same markup on the server and in the browser for every case (`internal/coherence/blocks` `TestFormSelectsCoherence`)

#### Scenario: A radio in Chrome
- **WHEN** a document has two radios of one name both checked, and `/choose` is loaded, then a document submission checks the radio `buyYes` with a value no radio holds (`zz`), then one with the value `true`
- **THEN** the browser shows only the last of the two checked radios of the document (`r2`); the first render checks the author's `buyNo`; after the failure no radio is checked for `zz`, and only `buyYes` for `true` (`browser/e2e/freshload` `TestSelectShowsTheLastSelected`, the subtests `values no option holds` and `a later and an earlier option`)

#### Scenario: A radio written checked?={ cond } or inside an if
- **WHEN** a block writes radios `free` with `checked?={ on }` and `pro` with `if !on { checked }`, both with `Choices.Field("Plan")`, for `on` true and false, rendered for no submission, for the failure of another form (`Email=a`), and for the failures that sent `Plan=pro`, `Plan=free`, `Plan=gold`, and `Yes=true` (a failure of this form that did not send `Plan`)
- **THEN** the checked radio is the author's (`free` for `on`, else `pro`) for the first, second and last, `pro`, `free` and none for the others, and the browser's markup equals the server's each time (`internal/coherence/blocks` `TestFormCheckedCoherence`); the generator writes both forms (`internal/templgen` `TestGolden`, the case `formfields`, `testdata/golden/formfields/fields.templ` `Checked`)

### Requirement: The author's checked on a checkbox is its initial state
On a checkbox with `f.Field`, a `checked` the author writes (bare, `checked?={ cond }`
or inside an `if`) SHALL be written after `Field`'s attributes, and
only while the page shows no outcome of THIS form instance: a first render, or
the failure of another form or another instance. Once the page shows one, a
failed submission or `ui.Again`'s, `Field` alone SHALL decide the box, as sent:
checked when its name was sent with its own `value` (a `bool` box, a `string`
box with a `value`, each box of a group over a slice), after `ui.Again` when
the input holds it; a box that was not sent SHALL be unchecked, so a box the
visitor unchecked stays unchecked and a second submission does not send it.
The author's `checked` SHALL NOT come back for a row that is gone, a sensitive
field or `ui.Again` with a zero value not sent. A box written `disabled`, or
`disabled?={ cond }` true in this render, sends nothing the visitor chose and
SHALL keep the author's `checked`. The condition of `disabled?={ cond }` is
evaluated twice, so it SHALL be any expression that calls nothing: constants,
identifiers, field selectors, unary operators (`!`, `-`), binary operators
(comparisons, `&&`, `||`, arithmetic), index expressions, a dereference
`*p` and conversions to a basic type, over operands that are themselves such.
A call (a function, a method, `len(…)` of a non-constant), a channel receive
and a function literal SHALL be refused. `disabled` SHALL be read over all the
attributes of the checkbox, those of the conditional that writes its `checked`
included. `templstack generate` SHALL refuse a `disabled` written inside a
condition (`if`), also the one that writes `checked`, and any condition that
calls something, with `a checkbox with a form's Field and checked of its own
writes disabled outside a condition: disabled?={ cond }` and `a checkbox with
a form's Field and checked of its own evaluates the condition of
disabled?={ cond } twice, so it calls nothing there: write {{ ro :=
can(ctx, "edit") }} before the element and disabled?={ ro }`. A `disabled`
that a spread writes SHALL NOT be seen: the box counts as enabled.
The server, the view and a block the browser renders SHALL write the same
markup. A checkbox without a `checked` of its own SHALL be written as before:
checked when sent.

#### Scenario: What a checkbox shows
- **WHEN** a checkbox `Terms` whose author writes `checked` is rendered first, after the failure of another form, after a failure of its form that sent `Name` alone, and after one that sent `Terms=true`; and the same with the checkbox written `disabled`, first and after the failure that sent `Name` alone
- **THEN** it is checked, checked, unchecked and checked; and the disabled one is checked both times (`rx/ref` `TestCheckboxInitialRef`)

#### Scenario: A page's checkboxes
- **WHEN** a page writes `Keep` (a `bool`) and a group `Picks` (`a` the author's `checked`, `b`) over a slice, and `Locked` written `disabled`, all `checked` by the author and with `f.Field`, rendered first, after the failure of another form (`Plan=pro`), after a failure that sent `Buy=true`, one that sent `Buy=true&Keep=true&Picks=b`
- **THEN** the boxes checked are `Keep`, `Locked` and `Picks` `a` for the first two; `Locked` alone for the third; `Keep`, `Locked` and `Picks` `b` for the fourth, so that the author's `a` is unchecked once the group was not sent (`internal/templgen/pagetest` `TestMustFormCheckboxes`)

#### Scenario: Checkboxes in the browser
- **WHEN** a block with checkboxes `Keep` and `Lock` (written `disabled`) and a group `Picks`, all `checked` by the author, is rendered on the server and in the browser for no submission, for the failure of another form (`Email=a`), for `Keep=true&Picks=b`, for `Picks=a` after `ui.Again` and for every other submission of the block's cases
- **THEN** the boxes checked are `Keep`, `Lock` and `Picks` `a`; the same; `Keep`, `Lock` and `Picks` `b`; `Lock` and `Picks` `a`; and `Lock` alone for every other case, and the browser's markup equals the server's each time (`internal/coherence/blocks` `TestFormSelectsCoherence`)

#### Scenario: A checkbox's browser rule
- **WHEN** the block's `checkboxInitial` runs for a form that shows no outcome, one that shows an outcome with no text, one that sent `Terms`, and with the box disabled for the first and the second
- **THEN** it writes ` checked` for no outcome and for a disabled box in either, nothing for the other two, and nothing for the author's condition false (`browser/test/boundSelect.test.mjs`: `a form's checkbox keeps the author's checked while the page shows no outcome of its form, or while written disabled`)

#### Scenario: A box that cannot be paired with its disabled
- **WHEN** a template writes a checkbox with `checked` and `f.Field` beside `if kind != "" { disabled }`, `disabled?={ len(kind) > 0 }`, `disabled?={ show.Get() }`, `disabled`, `disabled?={ locked }`, `if locked { checked disabled }`, `disabled?={ !locked || kind == "" }`, `disabled?={ *held }` (a `*bool`) or `disabled?={ can(ctx, "edit") }`
- **THEN** generation fails for the first and the sixth with `writes disabled outside a condition: disabled?={ cond }`, and for the second, the third and the ninth with `evaluates the condition of disabled?={ cond } twice, so it calls nothing there: write {{ ro := can(ctx, "edit") }} before the element and disabled?={ ro }`, and accepts the fourth, the fifth, the seventh and the eighth (`internal/templgen` `TestErrors`, the case `formcheckbox`, its errors at `bad.templ:7:46`, `8:46`, `9:46`, `12:38` and `15:46`, none for its lines 10, 11, 13 and 14)

#### Scenario: Which expressions are evaluated twice
- **WHEN** the generator asks of an expression whether it may be evaluated twice: identifiers and selectors (`a`, `s.Editable`, `ps.Editable`), unary and binary operators (`!s.Editable`, `(a && !b)`, `a || b`, `n == 0`, `-n > 2`, `n*2+1 >= n%3`), a dereference (`*p`, `*s.P`), indexes (`m["x"]`, `s.N[n+1] == 0`), a constant, a conversion to a basic type (`B(a)`, `bool(B(a)) != b`, `string(rune(n)) == "x"`) and a constant `len("abc") == n`; and `can("edit")`, `!can("edit")`, `a && can("edit")`, `s.Locked()`, `len(s.N) > 0`, `m[name()]`, `<-ch`, a function literal called, `*ptr()` and `F(nil)(a)`
- **THEN** it answers yes for the first group and no for the second (`internal/templgen` `TestTwiceSafe`)

#### Scenario: A checkbox locked by an operator, in the browser
- **WHEN** a block with a checkbox `Keep`, written `checked disabled?={ !s.Editable }`, is rendered on the server and in the browser with `Editable` true and false, each for no submission, for `Keep=true` and for `Yes=true` (a submission without `Keep`)
- **THEN** the browser's markup equals the server's each time, `disabled` is written exactly when the box is not editable, and the box is checked unless the page shows the submission without `Keep` and the box is editable (`internal/coherence/blocks` `TestFormLocksCoherence`)

#### Scenario: A box the visitor unchecked, in Chrome
- **WHEN** `/choose` is loaded, whose `Keep` checkbox the author checks, the visitor unchecks it and submits the form, whose function refuses every submission on another field, and then submits again as the page shows it
- **THEN** the first render has the box checked, the failure page has it unchecked, and neither submission sent `Keep` (`browser/e2e/freshload` `TestSelectShowsTheLastSelected`, the subtest `a checkbox the visitor unchecked stays unchecked`)

#### Scenario: A checkbox written checked?={ cond } or inside an if
- **WHEN** a block writes checkboxes `Keep` with `checked?={ on }` and `Lock` with `if on { checked }`, both with `Choices.Field(...)`, for `on` true and false, rendered for no submission, for the failure of another form (`Email=a`), for a failure that sent `Keep=true&Lock=true&Plan=pro`, one that sent `Plan=free` and one that sent `Keep=true&Plan=gold` (a failure of this form that sent only some of the fields)
- **THEN** the boxes checked are, for `on` true, `Keep` and `Lock` for the first two renders and, for the failures, `Keep` and `Lock`, none and `Keep`; for `on` false, none for the first two and the same as for `on` true for the failures (the boxes sent); the browser's markup equals the server's each time (`internal/coherence/blocks` `TestFormCheckedCoherence`); the generator writes both forms (`internal/templgen` `TestGolden`, the case `formfields`, `testdata/golden/formfields/fields.templ` `Checked`)

#### Scenario: A receive or a function literal inside an operand
- **WHEN** the generator asks whether `a && <-ch`, `<-ch || a`, `n == <-chi`, `string(rune(<-chi))`, `a && func() bool { return b }()`, `!func() bool { return a }()`, `func(x int) int { return x }(n) == 1` and `m[func() string { return "x" }()]` may be evaluated twice
- **THEN** it answers no for each, as for a receive or a call alone (`internal/templgen` `TestTwiceSafe`)
