## MODIFIED Requirements

### Requirement: Initial content of text areas and selects
The signal SHALL be the source of truth for every field bound with `Bind`,
`BindAt` or `BindField`. A `<select>` so bound SHALL mark its first option
whose value equals the bound value `selected`, on the server and in a
browser render alike, byte for byte, so the first paint and a page without
JavaScript show it. A value that no option holds SHALL mark no option on
either side, and as the page starts the runtime SHALL leave such a select and
its signal as they are; after the start a value no option holds SHALL be
written to the select like any other. A bound `<textarea>` whose template
leaves it empty, or white space only, SHALL get the bound value as its
content, as text, on both sides; content the author writes SHALL stay.
`<select multiple>` SHALL stay unbound.

#### Scenario: Without JavaScript
- **WHEN** a page renders a select bound to a signal holding `b`, with the options `a`, `b` and `c`, and an empty `<textarea>` bound to a signal holding `a < b`, and is loaded with JavaScript disabled
- **THEN** the option `b` is selected and the text area shows `a < b`, escaped (`rx/ref` `TestOptionValueRefMarksTheFirstMatch`, `TestBoundTextRef`)

#### Scenario: Same bytes in the browser
- **WHEN** a block renders bound selects and text areas, with a value some option holds once or twice, a value none holds, values with spaces and hostile texts, in the browser and on the server
- **THEN** both write the same bytes (`internal/coherence/blocks` `TestBlocksCoherence`, case `BoundSelects`; `browser` `boundSelect.test.mjs`)

#### Scenario: Fields of a struct and of a row
- **WHEN** a select is bound with `BindField` to a field of a struct, or with `BindAt` to a field of a keyed row, also in a generic component
- **THEN** it marks its option as one bound with `Bind` does (`internal/templgen` `TestGolden` case `boundselect`; `rx/ref` `TestBoundTextRef`; `internal/coherence/blocks` `TestBlocksCoherence`)

#### Scenario: No option holds the value
- **WHEN** a bound select's value is held by none of its options
- **THEN** no option is marked on the server or in the browser, and as the page starts the select and the signal stay as they are (`rx/ref` `TestOptionValueRefMarksTheFirstMatch`; `browser` `boundSelect.test.mjs`, "as the page starts, a select whose options hold none of the value is left alone")

#### Scenario: Signal wins at start
- **WHEN** a select is bound to a signal holding `sky blue` and one of its options, with no `value`, has the text ` sky\n blue `, and the runtime starts
- **THEN** the runtime writes the select's value once, so the select shows that option (`browser` `boundSelect.test.mjs`, "as the page starts, a select whose options hold none of the value is left alone")

#### Scenario: Written after the start
- **WHEN** the runtime has started and the signal's value becomes one no option holds
- **THEN** the runtime writes it to the select (`browser` `boundSelect.test.mjs`, "after the start a value no option holds is written")

#### Scenario: Text area content
- **WHEN** a template writes `<textarea { Bind(note)... }></textarea>`, one with only white space between its tags, and one whose content is `{ note.Get() }`
- **THEN** the first two get the bound value as their content and the third keeps its own (`rx/ref` `TestBoundTextRef`; `browser` `boundSelect.test.mjs`, "a bound textarea's content is the value of its binding"; `internal/templgen` `TestGolden` case `boundselect`)

#### Scenario: A select with multiple
- **WHEN** a template writes `<select multiple { Bind(color)... }>` with an option that has `selected`
- **THEN** the select is left as written (`internal/templgen` `TestGolden` case `boundselect`)

#### Scenario: Kept in step after start
- **WHEN** the runtime has started on that page and the user chooses the option `c`
- **THEN** the select's signal holds `c` (`browser` `runtime.model.script.test.mjs`)

## ADDED Requirements

### Requirement: An option's value as a bound select reads it
The option a bound select marks SHALL be found by value. An option with a
`value` attribute, `value="text"` or `value={ v }` with `v` of type `string`
or `int` (or a type based on one), SHALL be compared exactly as written, with
no space stripped. An option without a `value` attribute SHALL be compared by
its text, stripped and collapsed as HTML does. An `int` SHALL compare by its
text form. When two options hold the value, the first SHALL be marked. The
generator SHALL rewrite the options it can see inside the bound select,
also through `if`, `for`, `switch`, `<optgroup>` and the children given to a
component, so a template writes plain options.

#### Scenario: A constant value as written
- **WHEN** a select is bound to `" a "` and its options are `value="a"`, `value=" a "`, `value="a b"` and `value=""`
- **THEN** only the option `value=" a "` is marked, and bound to `""` only `value=""` is (`rx/ref` `TestOptionSelectedRefIsExact`; `browser` `boundSelect.test.mjs`, "an option with a constant value compares it as written")

#### Scenario: A text as HTML reads it
- **WHEN** a select is bound to `sky blue` and an option without a `value` has the text `\n sky\n\t blue `
- **THEN** that option is marked, and `red` is not (`rx/ref` `TestOptionTextRef`; `browser` `boundSelect.test.mjs`)

#### Scenario: A number
- **WHEN** a select is bound to `2` and its options hold the `int` values `1` and `2`
- **THEN** the option `2` is marked (`rx/ref` `TestOptionValueRefOutsideABoundSelect`; `browser` `boundSelect.test.mjs`)

#### Scenario: A duplicate
- **WHEN** two options of a bound select hold the bound value
- **THEN** only the first is marked, on both sides (`rx/ref` `TestOptionValueRefMarksTheFirstMatch`; `browser` `boundSelect.test.mjs`; `internal/coherence/blocks` `TestBlocksCoherence`)

#### Scenario: Options in conditions and loops
- **WHEN** a bound select holds options in an `if`, a `for`, a `switch`, an `<optgroup>`, children given to a component, and `value={ n }` of an `int`
- **THEN** each is rewritten to mark itself (`internal/templgen` `TestGolden` case `boundselect`)

### Requirement: The author writes no selected on a bound select
An option of a select bound with `Bind`, `BindAt` or `BindField` that has a
`selected` of the author's, plain, `selected="selected"`, `selected?={ … }` or
inside a conditional attribute, SHALL fail generation with `remove selected
from this option: the binding of its select marks the option whose value the
select holds`. A select that is not bound, and a `<select multiple>`, SHALL
keep the `selected` the author writes. A `selected` that a spread
(`{ attrs... }`) brings cannot be seen by the generator and is not checked.

#### Scenario: Selected on a bound select
- **WHEN** an option of a bound select has `selected`, `selected?={ on }`, `selected="selected"` or `if on { selected }`
- **THEN** generation fails at each, with that message (`internal/templgen` `TestErrors` case `boundselect`)

#### Scenario: A select that is not bound
- **WHEN** an option of a select with no binding, or of a `<select multiple>`, has `selected` or `selected?={ … }`
- **THEN** the generated code keeps it as written (`internal/templgen` `TestGolden` case `boundselect`)

### Requirement: Options a component makes
`{ OptionValue(v)... }`, with `v` of type `string` or `int` (or a type based on
one), spread alone on an `<option>`, SHALL write `value` with `v`'s text form
and, inside a bound select whose value is `v` and when no option before it
held that value, `selected`. Outside a bound select it SHALL write `value`
only. The option SHALL NOT also write its own `value` or `selected`, and
`OptionValue` SHALL NOT be spread on another element. A component called
inside a select in a page the browser renders SHALL mark its options the same
way.

#### Scenario: Options of a component
- **WHEN** a component writes `<option { OptionValue(c)... }>{ c }</option>` for each choice and a bound select with the same choices places it
- **THEN** the first option that holds the bound value is marked, on the server and in a browser render, and one placed outside a select writes `value` alone (`rx/ref` `TestOptionValueRefOutsideABoundSelect`; `internal/templgen` `TestGolden` case `boundselect`; `internal/coherence/blocks` `TestBlocksCoherence`)

#### Scenario: Written beside its own attributes
- **WHEN** an option writes `OptionValue(c)` on a `<div>`, or beside `value="x"` or `selected`
- **THEN** generation fails, saying `OptionValue` is spread directly on an option, or that the option takes its value or its selected from `OptionValue` (`internal/templgen` `TestErrors` case `optionvalue`)

### Requirement: An option whose value the generator cannot follow
An option of a bound select SHALL write its value as `value="text"` or
`value={ expr }` of type `string` or `int`, once and outside a condition, or
else have no `value` and as content one text or one `{ expr }` that is safe to
evaluate twice (a variable, a field, a constant or an index of those) of such
a type. Anything else SHALL fail generation, an option with other content
asking for `value="text"` or `value={ … }`. A `value={ … }` that reads state
on an option outside a block SHALL be written once, and generation SHALL warn
that it does not follow the state and advise writing the options in a block
inside the select.

#### Scenario: Values and contents refused
- **WHEN** a bound select has `value?={ on }`, `if on { value="f" }`, `value={ price }` of a `float64`, `<option>h <b>bold</b></option>`, `<option>{ price }</option>`, `<option>{ next() }</option>` or `<option>{ xs[len(xs)-1] }</option>`
- **THEN** generation fails at each with its own message, and `<option>{ xs[i] }</option>` is accepted (`internal/templgen` `TestErrors` case `boundselect`)

#### Scenario: A reactive value
- **WHEN** an option outside a block of a bound select writes `value={ extra.Get() }`
- **THEN** generation warns that it reads state but is rendered once on the server, and that the options belong in a block inside the select (`internal/templgen` `TestWarnings` case `boundselect`)

### Requirement: Options of a block inside a bound select are not marked
An option made inside a block nested in a bound select (an `if` or a `for`
over state there) SHALL be marked on neither side, because the browser renders
the block again alone, where it sees no select; as the page starts the
binding shows the value. A select inside a block SHALL mark its own options.
Options that arrive later, from a block or a shard inside the select rendering
again, SHALL NOT make the binding write the select's value again.

#### Scenario: A block inside the select
- **WHEN** a bound select holds an option and, in a block, an option of the same value
- **THEN** the option outside the block is marked and the block's is not, on both sides, and a select written inside the block marks its own (`rx/ref` `TestOptionValueRefInABlock`; `browser` `boundSelect.test.mjs`, "an option of a block inside a bound select is not marked"; `internal/coherence/blocks` `TestBlocksCoherence`, case `BoundSelects` and view `BoundSelectBlocks`)
