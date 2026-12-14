# Spec Delta

## ADDED Requirements

### Requirement: Ref checks at generation
The generator SHALL refuse two `Attr()` spreads of one ref in a template
(also in the two branches of an `if`), an `Attr()` of a ref that is not
spread directly on an element, and an `Attr()` inside a loop that does not
declare the ref.

#### Scenario: Two elements
- **WHEN** a template writes `<input { r.Attr()... }/>` and `<p { r.Attr()... }></p>` with one ref `r`
- **THEN** generation fails at the second, saying a ref names one element

#### Scenario: Ref declared outside a loop
- **WHEN** a template writes `{{ row := Ref(ctx) }}` and spreads `row.Attr()` inside `for _, it := range items`
- **THEN** generation fails at the spread, saying to declare the ref inside the loop

#### Scenario: Ref declared inside a loop
- **WHEN** the ref is declared inside the loop and the page is rendered with two items
- **THEN** each item's element has a ref of its own
