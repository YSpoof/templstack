## ADDED Requirements

### Requirement: Translating FocusFirst and FocusLast
A call of `FocusFirst(selector)` or `FocusLast(selector)` on an element
reference or on `ElementByID(id)` SHALL translate to the decoded ref's
`focusFirst` or `focusLast` with the selector, under the placement rules of
the other ref methods. A selector that is not a constant string that is not
empty SHALL be refused.

#### Scenario: FocusFirst on a ref
- **WHEN** `func() { menu.FocusFirst("[role=menuitem]") }` is translated
- **THEN** the output calls `menu.focusFirst("[role=menuitem]")`

#### Scenario: FocusLast on a ref
- **WHEN** `func() { menu.FocusLast("[role=menuitem]") }` is translated
- **THEN** the output calls `menu.focusLast("[role=menuitem]")`

#### Scenario: FocusFirst by id
- **WHEN** `func() { ElementByID("menu").FocusFirst("a, button") }` is translated
- **THEN** the output calls `$.byID("menu").focusFirst("a, button")`

#### Scenario: Selector in a variable
- **WHEN** a handler calls `menu.FocusFirst(s)` with a variable `s`
- **THEN** generation fails, saying the selector is a constant string that is not empty

#### Scenario: Empty selector
- **WHEN** a handler calls `menu.FocusLast("")`
- **THEN** generation fails, saying the selector is a constant string that is not empty
