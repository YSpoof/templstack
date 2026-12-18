## MODIFIED Requirements

### Requirement: An ARIA state written without a value is warned
An attribute whose name starts with `aria-`, in any letter case, written
`aria-NAME?={ ... }` SHALL be a warning at the position of its name, also
inside a conditional attribute: `aria-NAME?={ ... } writes aria-NAME with no
value, which assistive technology reads as false: write aria-NAME={
strconv.FormatBool(...) }`. One written bare SHALL be a warning at its name
too: `aria-NAME is written with no value, which assistive technology reads as
false: write aria-NAME="true"`. A `templ.Attributes` literal written in the
template, in a spread or as an argument of a component call, whose key is an
`aria-*` name and whose value is `true`, `false` or an expression that is a bool by its operator (`!`, a comparison, `&&` or `||`, also parenthesised) SHALL be a warning at the key: for `true`, `"aria-NAME":
true writes aria-NAME with no value, which assistive technology reads as
false: write "aria-NAME": "true"`; for `false`, `"aria-NAME": false writes no
aria-NAME, which assistive technology reads as unset: write "aria-NAME":
"false"`; for the expression `X`, `"aria-NAME": X writes aria-NAME with no
value when it holds and no aria-NAME when it does not, which assistive
technology reads as false: write "aria-NAME": strconv.FormatBool(X)`.
Generation SHALL still succeed. An `aria-*` attribute written with a value,
and a boolean HTML attribute written with `?=` or bare, SHALL NOT be warned.
A `templ.Attributes` the template does not build in place (a variable, a
function's result), a literal's value that is a string, a variable or a call,
a key that is not an `aria-*` constant and a computed key SHALL NOT be read. A string concatenation, a call and a variable as the value SHALL NOT warn, whatever their type, which is unknown before the Go is checked. The literal SHALL be read wherever it is written in the Go of the spread or the call: as the argument of a component, in a field of a struct, in an element of a slice, as the value of a key of another attributes literal, each key at its own position; a `map[string]any` converted to `templ.Attributes` SHALL NOT be read.
#### Scenario: Attributes written with ?=
- **WHEN** a template writes `<p aria-busy?={ true }>`, or `<p aria-current?={ true } aria-hidden?={ false }>`, or `<p ARIA-Disabled?={ true }>`, or `aria-expanded?={ true }` inside an `if` of the opening tag
- **THEN** generation succeeds with one warning per attribute at its name, as `page.templ:8:5: aria-busy?={ ... } writes aria-busy with no value, which assistive technology reads as false: write aria-busy={ strconv.FormatBool(...) }`, the second of two at its own column (`internal/templgen` `TestAriaStateWithoutValue`)

#### Scenario: A value, and a boolean attribute
- **WHEN** a template writes `aria-busy={ strconv.FormatBool(true) }`, `aria-current="page"`, `hidden?={ true }` and `disabled?={ false }`
- **THEN** generation gives no warning (`TestAriaStateWithoutValue`)

#### Scenario: In a page's view
- **WHEN** a page writes `<b aria-busy?={ results.Pending() }>` beside bindings of `aria-current` and `aria-busy` with a value
- **THEN** generation succeeds with the warning at the `?=` attribute alone, and the other attributes are bindings (`internal/templgen` `TestAriaStates`)

#### Scenario: Written bare
- **WHEN** a template writes `<p aria-hidden>`, `<p ARIA-Hidden>`, `<p aria-label="x" aria-busy>`, or `aria-expanded` bare inside an `if` of the opening tag
- **THEN** generation succeeds with one warning per attribute at its name, as `page.templ:8:5: aria-hidden is written with no value, which assistive technology reads as false: write aria-hidden="true"`, the second of two at its own column, and the case of the name as written (`internal/templgen` `TestAriaStateBare`)

#### Scenario: Another attribute bare
- **WHEN** a template writes `<p hidden data-x>`
- **THEN** generation gives no warning (`TestAriaStateBare`)

#### Scenario: A literal spread or passed to a component
- **WHEN** a template writes `<p { templ.Attributes{"aria-busy": true}... }>`, the same with `false`, with `busy == true` or `!busy`, with the key `"ARIA-Busy"`, as the second key of the literal, as the argument `@Card(templ.Attributes{"aria-busy": true})`, or inside an `if`
- **THEN** generation succeeds with one warning at the key, as `page.templ:8:24: "aria-busy": true writes aria-busy with no value, which assistive technology reads as false: write "aria-busy": "true"`, `"aria-busy": false writes no aria-busy, which assistive technology reads as unset: write "aria-busy": "false"` and `"aria-busy": busy == true writes aria-busy with no value when it holds and no aria-busy when it does not, which assistive technology reads as false: write "aria-busy": strconv.FormatBool(busy == true)` (`internal/templgen` `TestAriaStateLiteral`)

#### Scenario: A literal of other names and values
- **WHEN** a literal has the key `"data-busy"` with `true`, or `"aria-busy"` with the string `"true"`
- **THEN** generation gives no warning (`TestAriaStateLiteral`)

#### Scenario: Known limit: other ways to write a state without a value
- **WHEN** a template spreads a variable `attrs...` or a call `built()...`, or writes `templ.Attributes{"aria-busy": busy}` or `{"aria-busy": built()}` (a variable, a call), `{"aria-busy": "true"}`, `{"data-busy": true, "hidden": true}`, `{key: true}` (a computed key), `data-x hidden` bare, or `aria-label="x" aria-busy=""`
- **THEN** generation succeeds with no warning: the warnings read the template as written, before the types of its Go are known. This limit is pinned, not promised: a test fails the day a warning lifts it (`internal/templgen` `TestAriaStateKnownLimits`)

#### Scenario: The value is read by what is written
- **WHEN** a literal's `aria-busy` value is `a && b`, `a || b`, `(len(name) > 1)` or `!f()`
- **THEN** each warns at the key as a value that is a bool by its operator, the message naming the expression without its parentheses; `name + "x"`, `f()`, `g()` and a variable `a` do not (`internal/templgen` `TestAriaStateLiteralValues`)

#### Scenario: Where the literal is written
- **WHEN** the literal is the argument `@Card(templ.Attributes{...})`, a field `@Wrap(Props{Attrs: templ.Attributes{...}})`, the second element of `[]templ.Attributes{...}`, the value of a key of another attributes literal, or has two `aria-busy` keys at two levels
- **THEN** each key whose value is a bool by its operator warns at its own position, and a variable value does not (`TestAriaStateLiteralValues`)

#### Scenario: A map converted to attributes
- **WHEN** a template writes `@Card(templ.Attributes(map[string]any{"aria-busy": true}))`
- **THEN** generation gives no warning (`TestAriaStateLiteralValues`)

