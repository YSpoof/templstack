## MODIFIED Requirements

### Requirement: Rows rendered again alone
A `for` of a block's own body, not inside another `for`, whose row is one
element with no space between rows, SHALL render its rows again alone: only
rows whose markup or captured values changed, and new rows, SHALL be parsed,
in the context of the list's parent, morphed and bound; a removed row's
bindings SHALL stop; an unchanged or moved row SHALL keep its element and
bindings, also when the markup around the rows changes. Anything else SHALL
render the block whole.

#### Scenario: One row changes
- **WHEN** one row of 1000 changes its text
- **THEN** only that row is parsed and bound again, and the others keep their elements and bindings

#### Scenario: A captured value that is not shown
- **WHEN** a row's handler captures a field that changes but is not shown
- **THEN** the row is bound again, and its handler acts on the new value

#### Scenario: Equal data in a new slice
- **WHEN** the list is set to a new slice with equal rows
- **THEN** no row is parsed or bound again

#### Scenario: Repeated keys
- **WHEN** two rows of a list have the same key
- **THEN** the block renders whole, as before, and the next render with unique keys reports nothing

#### Scenario: Rows in SVG
- **WHEN** an HTML block holds `<svg>` with a list of `<circle>` rows and a point is added
- **THEN** every circle is an SVG element

#### Scenario: A list inside Keep
- **WHEN** a block holds a list inside an element kept whole and another list after it
- **THEN** the block renders whole, and the other list's handlers act on its own rows

#### Scenario: A value changed during the bind
- **WHEN** a control before the block corrects a value the rows show while the page binds
- **THEN** the next change renders the block whole, and every row shows the corrected value

#### Scenario: A count beside the rows
- **WHEN** a block shows `{ len(items.Get()) } left` beside its rows and a row is added
- **THEN** the count and the new row alone are parsed, and the other rows keep their bindings
