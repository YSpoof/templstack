# Spec Delta

## MODIFIED Requirements

### Requirement: The marker module loads on demand
`blockMarkers.js` SHALL load only with a module of generated code that calls
`b.bindField`, `b.bindAt` or `b.guard`, after `formRender.js` when both are
needed, and once; a table of expressions without these calls SHALL not import
it. Before it loads the builder SHALL have none of its methods, and once it
did, the builder SHALL have `bindField`, `bindAt` and `guard`. The generator
writes these calls for `BindField`, `BindAt` and `ConfirmLeave` in a block or a
view, and so the import.

#### Scenario: Where it is imported
- **WHEN** a module's source calls `b.bindField`, `b.bindAt` or `b.guard`
- **THEN** it imports `./blockMarkers.js`, after `./formRender.js` when it calls `b.formAttrs` too

#### Scenario: Where it is not
- **WHEN** a module's source calls `b.bind`, `b.on` or a method named `guard` of another object, or a table has no such call
- **THEN** it imports nothing of `blockMarkers.js`; and a table with a guard imports it once

#### Scenario: The builder's methods
- **WHEN** `blockMarkers.js` has not been imported, and when it has
- **THEN** the builder has none of its three methods, and has all three

#### Scenario: Generated code
- **WHEN** the view of a page that binds fields and guards the page is generated, and the view of a page that does not
- **THEN** the first module imports `./blockMarkers.js` once and calls `b.bindField(`, the second imports nothing of it
