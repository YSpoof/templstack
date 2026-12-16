## MODIFIED Requirements

### Requirement: Toggles trust the server at start
Class and style toggles SHALL NOT rewrite what the server wrote on their
first run. An element with a `Style` marker whose style object is empty at
bind SHALL get the declarations of its attribute, when in the server's form,
through the style object before any of its style toggles applies.

#### Scenario: First run
- **WHEN** the runtime starts on a page with a class toggle
- **THEN** the element's `class` attribute is unchanged until a signal changes

#### Scenario: Style attribute not applied
- **WHEN** the page's policy blocked the `style` attribute of an element with a style toggle of `left` `40px`
- **THEN** the element's `left` is `40px` once the page is bound

#### Scenario: First run reads a stored value
- **WHEN** the policy blocked `display:grid;width:10px;` and the `width` toggle reads a stored `30px`
- **THEN** the element is a grid `30px` wide once the page is bound

### Requirement: Empty style value
A style value of the empty string SHALL remove the property and set again
the static declarations of that property or its shorthand, so the element
shows what the server renders for the same state.

#### Scenario: Value becomes empty
- **WHEN** a reactive `width` changes from `40%` to the empty string
- **THEN** the element has no `width` property of its own

#### Scenario: Static value comes back
- **WHEN** `Style("color: red", "color", c.Get())` has `c` change from `blue` to the empty string
- **THEN** the element is red
