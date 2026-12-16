## MODIFIED Requirements

### Requirement: Attributes of the html element
A navigation SHALL copy the attributes of the destination's `html` element
that differ to the current one and remove those the destination lacks,
except attributes starting with `data-ts-` or `on` and the runtime's own
marks, `data-templstack` and `data-templstack-pending`, which SHALL be
neither copied nor removed. Bindings on the `html` element SHALL NOT be
supported.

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
- **THEN** the swap writes `lang` only

## ADDED Requirements

### Requirement: Inline handlers of the html element
A destination whose `html` element has other inline event handler
attributes (names starting with `on`, in no namespace, or their values) than
the current one SHALL load as a document, decided before anything of the
current page changes: writing a handler is a Trusted Types sink.

#### Scenario: Other handler on the html element
- **WHEN** the destination has `<html onkeydown="k(2)">`, and the current page `<html onkeydown="k(1)">`, `<html>`, or the reverse
- **THEN** the destination loads as a document and the current page is not changed first

#### Scenario: Same handler on the html element
- **WHEN** both pages have `<html onkeydown="k()">`
- **THEN** the destination is shown in place
