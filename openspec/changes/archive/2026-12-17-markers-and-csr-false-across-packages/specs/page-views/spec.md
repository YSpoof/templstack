# Spec Delta

## ADDED Requirements

### Requirement: Field bindings, the leave guard and the leave triggers in a view
A page's view SHALL build with the constructs of "Field bindings, the leave guard and the leave triggers in a block", at page level and in a block, with the rules and the stop of that requirement; the browser's render of the page region SHALL equal the server's. A view whose module writes them SHALL import `blockMarkers.js` once, and a view that does not SHALL NOT.

#### Scenario: The markers page
- **WHEN** a page binds the fields of a struct state and of keyed rows (every control kind) at page level and in a block, guards the page with a condition over state, and spreads `on.Leave`, `on.Flash` and `on.Failure`
- **THEN** it has a view, and the browser's render equals the server's (`/markers` of the pages suite)

#### Scenario: The module imports what it uses
- **WHEN** the view modules of `/markers`, `/refs` and `/blocks` are read
- **THEN** only `/markers`'s imports `./blockMarkers.js`, once, and writes `b.bindField(`; the tree's expression table imports it once
