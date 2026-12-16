## ADDED Requirements

### Requirement: BindGroup owns the value and checked attributes
`templstack generate` SHALL refuse a `value` or `checked` attribute on an
element with `BindGroup`, which writes both, with an error naming the
attribute to remove.

#### Scenario: A value beside BindGroup
- **WHEN** a template writes `<input type="radio" value="m" { BindGroup(size, "m")... }/>`
- **THEN** generation fails with "the element takes its value from BindGroup: remove the value attribute"

#### Scenario: A checked beside BindGroup
- **WHEN** a template writes `<input type="radio" checked { BindGroup(size, "m")... }/>`
- **THEN** generation fails with "the element takes its checked from BindGroup: remove the checked attribute"
