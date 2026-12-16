## ADDED Requirements

### Requirement: Focusing a match inside an element
`focusFirst(selector)` SHALL focus the first element below the ref's element,
in document order, that matches the selector and can take the focus when
the call runs; `focusLast` SHALL focus the last. An element that is hidden,
disabled, or inert, or inside one that is, SHALL NOT take it. When none
can, nothing SHALL happen.

#### Scenario: First visible item
- **WHEN** a menu's first item is hidden and `focusFirst` runs
- **THEN** the second item has the focus

#### Scenario: Disabled and inert items
- **WHEN** the first matches are disabled or inside an inert element
- **THEN** the first match outside both has the focus

#### Scenario: Last item
- **WHEN** `focusLast` runs and the last match is hidden
- **THEN** the last match that is not hidden has the focus

#### Scenario: No match
- **WHEN** no match can take the focus
- **THEN** the focus stays where it was

#### Scenario: Match outside the element
- **WHEN** an element outside the ref's element matches
- **THEN** it does not take the focus

#### Scenario: Selector the browser cannot parse
- **WHEN** `focusFirst` runs with such a selector
- **THEN** the call fails and development mode logs it once

### Requirement: Open state before the toggle
`e.Open()` in an `on.BeforeToggle` handler SHALL be the state the element
goes to, true for open, as the event's `newState` says.

#### Scenario: Popover shown
- **WHEN** a popover is shown and its beforetoggle handler reads `e.Open()`
- **THEN** it is true, and false when the popover is hidden

### Requirement: Style empty at render
A `Style` without static declarations whose values are all empty SHALL
write no `style` attribute, so a strict style policy reports no violation
for it, nor for a value a handler sets later.

#### Scenario: Empty at render, set by a handler
- **WHEN** such an element's handler sets a value under a strict policy
- **THEN** the element shows it and the browser reports no violation
