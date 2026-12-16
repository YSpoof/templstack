## MODIFIED Requirements

### Requirement: Typing is left alone
A handler with `notEditable` SHALL not run, and its `prevent` SHALL not
act, when the event's target, the first node of its composed path (inside
an open shadow root) or else its `target`, is an HTML `<input>` of a type
other than checkbox, radio, button, submit, reset, range, color, file and
image, a `<textarea>`, a `<select>`, or an element whose
`isContentEditable` is true. The members SHALL be read from the
prototypes, so an element named after one cannot change the answer.

#### Scenario: Space typed in a field
- **WHEN** the window has a `keydown` handler with `prevent,keys:space,notEditable` and the visitor types a space in a text input
- **THEN** the handler does not run and the input gets the space

#### Scenario: Space on the page
- **WHEN** the visitor presses space with the focus on the body
- **THEN** the handler runs and the page does not scroll

#### Scenario: Checkbox
- **WHEN** the visitor presses space on a focused checkbox
- **THEN** the handler runs

#### Scenario: Input of another namespace
- **WHEN** the event's target is an `input` element inside `<math>`
- **THEN** the handler runs and nothing is thrown
