## MODIFIED Requirements

### Requirement: An option's value as a bound select reads it
The option a bound select marks SHALL be found by value. An option with a
`value` attribute, `value="text"` or `value={ v }` with `v` of type `string`
or `int` (or a type based on one), SHALL be compared exactly as written, with
no space stripped. The text of a constant `value` SHALL be read as the
browser reads an attribute's character references, on the server's mark, in
the browser's block and in the control alike: a reference complete with its
`;` is decoded, and a legacy named reference without the `;` (`&copy`) is
decoded unless an ASCII letter, a digit or `=` follows it, in which case it
stays as written (`value="?a=1&copy=2&amp;b"` is the text `?a=1&copy=2&b`). An option without a `value` attribute SHALL be compared by
its text, stripped and collapsed as HTML does. An `int` SHALL compare by its
text form. When two options hold the value, the first SHALL be marked. The
generator SHALL rewrite the options it can see inside the bound select,
also through `if`, `for`, `switch`, `<optgroup>` and the children given to a
component, so a template writes plain options.

#### Scenario: A constant value as written
- **WHEN** a select is bound to `" a "` and its options are `value="a"`, `value=" a "`, `value="a b"` and `value=""`
- **THEN** only the option `value=" a "` is marked, and bound to `""` only `value=""` is (`rx/ref` `TestOptionSelectedRefIsExact`; `browser` `boundSelect.test.mjs`, "an option with a constant value compares it as written")

#### Scenario: A reference in a constant value
- **WHEN** a select is bound to `?a=1&copy=2&b` and an option writes `value="?a=1&copy=2&amp;b"`
- **THEN** that option is marked on the server and in the browser's block, and the text read is `?a=1&copy=2&b`; `&copy=2` and `&copy2` stay as written, `&copy;` and `&copy ` give `©`, `&amp;=` gives `&=`, `&notit;` stays and `&not;it` gives `¬it` (`internal/templgen` `TestBoundSelectAttrValue`, `TestGolden` case `boundselect`, the option `legacy`; `internal/coherence/blocks` `TestBlocksCoherence`, case `BoundSelects`, the value `?a=1&copy=2&b`)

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

