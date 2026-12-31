## MODIFIED Requirements

### Requirement: Attributes of the html element
A navigation SHALL copy the attributes of the destination's `html` element
that differ to the current one and remove those the destination lacks,
except attributes starting with `data-ts-` or `on` and the runtime's own
marks, `data-templstack`, `data-templstack-pending`, `data-templstack-busy`,
`data-templstack-live`, `data-templstack-session` and
`data-templstack-navigation`, which SHALL be neither copied nor removed with
them. Bindings on the `html` element SHALL NOT
be supported.

#### Scenario: Language attribute
- **WHEN** a visitor navigates in place from a page with `<html lang="en">` to one with `<html lang="pt">`
- **THEN** the `html` element has `lang="pt"`

#### Scenario: Binding marker on the html element
- **WHEN** the destination's `html` element carries an attribute starting with `data-ts-`
- **THEN** that attribute is not copied to the current `html` element

#### Scenario: Pending mark during the swap
- **WHEN** a slow navigation set `data-templstack-pending` on the `html` element and the destination's `html` element lacks it
- **THEN** the swap leaves it, and the runtime removes it once the destination is shown

#### Scenario: Unchanged attributes
- **WHEN** both pages have `<html class="dark" onkeydown="k()">` and differ in `lang`
- **THEN** of the pages' attributes the swap writes `lang` only, beside the runtime's `data-templstack-navigation`

#### Scenario: The session mark during the swap
- **WHEN** the current `html` element has `data-templstack-session="gone"` and the destination's lacks it, or only the destination's has it
- **THEN** the swap neither removes it from the one nor copies it to the other (`browser/test/sessionGone.test.mjs`: `the swap of a navigation neither removes nor copies the mark`)
