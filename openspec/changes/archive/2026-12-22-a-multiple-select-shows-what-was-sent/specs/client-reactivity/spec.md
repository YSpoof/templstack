## MODIFIED Requirements

### Requirement: The author writes no selected on a bound select
An option of a select bound with `Bind`, `BindAt` or `BindField` that has a
`selected` of the author's, plain, `selected="selected"`, `selected?={ … }` or
inside a conditional attribute, SHALL fail generation with `remove selected
from this option: the binding of its select marks the option whose value the
select holds`. A select that is not bound, and a `<select multiple>` with a
binding (which a binding does not take), SHALL keep the `selected` the author
writes; so does a select with a form's `Field`, which marks its options by the
rules of capability `forms` (requirements "The author's selected in a form's
select is its initial state" and "A form's multiple select shows what was
sent"). A `selected` that a spread
(`{ attrs... }`) brings cannot be seen by the generator and is not checked.

#### Scenario: Selected on a bound select
- **WHEN** an option of a bound select has `selected`, `selected?={ on }`, `selected="selected"` or `if on { selected }`
- **THEN** generation fails at each, with that message (`internal/templgen` `TestErrors` case `boundselect`)

#### Scenario: A select that is not bound
- **WHEN** an option of a select with no binding and no form's `Field`, or of a `<select multiple>` with a binding, has `selected` or `selected?={ … }`
- **THEN** the generated code keeps it as written (`internal/templgen` `TestGolden` case `boundselect`)

### Requirement: An option whose value the generator cannot follow
An option of a select with a binding or a form's `Field` (also a `<select
multiple>` with a form's `Field`: capability `forms`, requirement "A form's
multiple select shows what was sent") SHALL write its value as `value="text"`
or `value={ expr }` of type `string` or `int`, once and outside a condition, or
else have no `value` and as content one text or one `{ expr }` of such a type
that is safe to evaluate twice, because the mark evaluates it again as the
text: any expression that calls nothing, as the condition of a checkbox's
`disabled?={ cond }` (constants, identifiers, selectors, unary operators other
than a receive, binary operators, index expressions, a dereference `*p` and
conversions to a basic type, over operands that are themselves such). A call
SHALL be refused, with the way out in the message: `an option of a select with a
binding or a form's Field without a value attribute evaluates its text twice,
for its mark and as text, so the text calls nothing: write {{ t := label(c) }}
before the option and { t } as its text, or value={ … }`. A `value` of another
type SHALL be refused with `the value of an option of a select with a binding
or a form's Field has type float64: write a string or an int, whose text the
select compares: value={ int(v) } for another integer type, a string you
format for any other` (the type named as written). Anything else SHALL fail
generation, an option with other content asking for `value="text"` or
`value={ … }`. A `value={ … }` that reads state
on an option outside a block SHALL be written once, and generation SHALL warn
that it does not follow the state and advise writing the options in a block
inside the select.

#### Scenario: Values and contents refused
- **WHEN** a bound select has `value?={ on }`, `if on { value="f" }`, `value={ price }` of a `float64`, `<option>h <b>bold</b></option>`, `<option>{ price }</option>`, `<option>{ next() }</option>` or `<option>{ xs[len(xs)-1] }</option>`
- **THEN** generation fails at each: the first with `an option of a select with a binding or a form's Field writes its value as value="text" or value={ expr }`, the second with `... writes its value once, outside a condition`, the third and the fifth with `the value of an option of a select with a binding or a form's Field has type float64: write a string or an int, whose text the select compares: value={ int(v) } for another integer type, a string you format for any other`, the fourth with `... whose text is more than one text or one { expr } needs a value attribute: value="text" or value={ expr }`, the last two with the text below; and `<option>{ xs[i] }</option>` is accepted (`internal/templgen` `TestErrors` case `boundselect`, its errors at `bad.templ:14:11` to `20:13`)

#### Scenario: A text that calls something
- **WHEN** a bound select has `<option>{ next() }</option>`, `<option>{ xs[len(xs)-1] }</option>`, `<option>{ "x" + next() }</option>` or `<option>{ string(rune(len(xs))) }</option>`
- **THEN** generation fails at each with `an option of a select with a binding or a form's Field without a value attribute evaluates its text twice, for its mark and as text, so the text calls nothing: write {{ t := label(c) }} before the option and { t } as its text, or value={ … }` (`internal/templgen` `TestErrors` case `boundselect`, its errors at `bad.templ:19:13`, `20:13`, `22:13` and `23:13`)

#### Scenario: A text that is an expression without a call
- **WHEN** a bound select has options whose text is `prefix + c.Name` in a `for`, `names[i]`, `*p`, `string(cats[i].Kind)` and `prefix + "-" + names[i+1]`
- **THEN** each option is marked by its text evaluated again, in the generated code (`internal/templgen` `TestGolden`, `testdata/golden/boundselect/selects.templ` `Expressions`), and the option whose text the signal holds is the one marked selected, on the server and in the browser alike (`internal/coherence/blocks` `TestOptionTextMarks`, `TestBlocksCoherence`, the case `OptionTexts`)

#### Scenario: A reactive value
- **WHEN** an option outside a block of a bound select writes `value={ extra.Get() }`
- **THEN** generation warns that it reads state but is rendered once on the server, with `an option's value in a select with a binding or a form's Field is written once: to follow the state, write the options in a block inside the select, a for over the signal's list` (`internal/templgen` `TestWarnings` case `boundselect`)
