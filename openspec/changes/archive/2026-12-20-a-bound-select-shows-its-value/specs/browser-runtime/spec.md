## MODIFIED Requirements

### Requirement: Form field bindings start from the signal
On start the runtime SHALL set the live state of every field bound with
`Bind` from its signal (`value`, `checked`, or the selected option, for
inputs, `textarea` and `select` alike), without rewriting the server's
attributes, so a field the browser restored from an earlier visit shows the
signal's value. A `select` whose options hold none of the signal's value SHALL
be left alone at the start, keeping the option the server marked (its first),
and the signal SHALL stay as it is.

#### Scenario: Restored field
- **WHEN** the browser restores a bound text input with the text `old` and the signal holds `new`
- **THEN** after start the field shows `new`

#### Scenario: A select that holds no option of the value
- **WHEN** a select is bound to a signal holding `z` and its options hold `a` and `b`, and the runtime starts
- **THEN** the select's value is not written and the signal still holds `z`; an option without a `value` counts by its text, stripped and collapsed (`browser` `boundSelect.test.mjs`, "as the page starts, a select whose options hold none of the value is left alone")
