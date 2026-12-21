## MODIFIED Requirements

### Requirement: An option whose value the generator cannot follow
An option of a bound select SHALL write its value as `value="text"` or
`value={ expr }` of type `string` or `int`, once and outside a condition, or
else have no `value` and as content one text or one `{ expr }` of such a type
that is safe to evaluate twice, because the mark evaluates it again as the
text: any expression that calls nothing, as the condition of a checkbox's
`disabled?={ cond }` (constants, identifiers, selectors, unary operators other
than a receive, binary operators, index expressions, a dereference `*p` and
conversions to a basic type, over operands that are themselves such). A call
SHALL be refused, with the way out in the message: `an option of a bound select
without a value attribute evaluates its text twice, for its mark and as text,
so the text calls nothing: write {{ t := label(c) }} before the option and { t }
as its text, or value={ … }`. Anything else SHALL fail generation, an option
with other content asking for `value="text"` or `value={ … }`. A `value={ … }` that reads state
on an option outside a block SHALL be written once, and generation SHALL warn
that it does not follow the state and advise writing the options in a block
inside the select.

#### Scenario: Values and contents refused
- **WHEN** a bound select has `value?={ on }`, `if on { value="f" }`, `value={ price }` of a `float64`, `<option>h <b>bold</b></option>`, `<option>{ price }</option>`, `<option>{ next() }</option>` or `<option>{ xs[len(xs)-1] }</option>`
- **THEN** generation fails at each with its own message, and `<option>{ xs[i] }</option>` is accepted (`internal/templgen` `TestErrors` case `boundselect`)

#### Scenario: A text that calls something
- **WHEN** a bound select has `<option>{ next() }</option>`, `<option>{ xs[len(xs)-1] }</option>`, `<option>{ "x" + next() }</option>` or `<option>{ string(rune(len(xs))) }</option>`
- **THEN** generation fails at each with `an option of a bound select without a value attribute evaluates its text twice, for its mark and as text, so the text calls nothing: write {{ t := label(c) }} before the option and { t } as its text, or value={ … }` (`internal/templgen` `TestErrors` case `boundselect`, its errors at `bad.templ:19:13`, `20:13`, `22:13` and `23:13`)

#### Scenario: A text that is an expression without a call
- **WHEN** a bound select has options whose text is `prefix + c.Name` in a `for`, `names[i]`, `*p`, `string(cats[i].Kind)` and `prefix + "-" + names[i+1]`
- **THEN** each option is marked by its text evaluated again, in the generated code (`internal/templgen` `TestGolden`, `testdata/golden/boundselect/selects.templ` `Expressions`), and the option whose text the signal holds is the one marked selected, on the server and in the browser alike (`internal/coherence/blocks` `TestOptionTextMarks`, `TestBlocksCoherence`, the case `OptionTexts`)

#### Scenario: A reactive value
- **WHEN** an option outside a block of a bound select writes `value={ extra.Get() }`
- **THEN** generation warns that it reads state but is rendered once on the server, and that the options belong in a block inside the select (`internal/templgen` `TestWarnings` case `boundselect`)
