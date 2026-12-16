## ADDED Requirements

### Requirement: A block publishes only what it reads
A block SHALL stop, rendered once on the server with a warning, when a value
it captures that is not state holds, at any depth, a struct with an exported
field that the block never reads: no selector of the field in the block or
in the same-file components it calls with the value, and no use of the
struct as a whole value. The warning SHALL name the value, the unread fields
and the remedies: a view type, the value kept in state, or
`//templstack:static`.

#### Scenario: Users with emails
- **WHEN** a block over state ranges `users`, a slice of `User{Name, Email}` that is not state, and shows only `u.Name`
- **THEN** generation warns that the block reads users, whose field User.Email it does not show, and the page holds no email

#### Scenario: A view type
- **WHEN** the block ranges a slice of `Card{Name}` and shows the name
- **THEN** it is a block

#### Scenario: Through a component
- **WHEN** the block passes each user to a component of the file that shows only the name
- **THEN** generation warns as for the loop itself

#### Scenario: State
- **WHEN** the block ranges `list.Get()`, a signal of users
- **THEN** it is a block

### Requirement: State in a component of a row
State declared in a component that a block's row calls SHALL be kept by the
key of the element the component starts with; without such a key the block
SHALL stop as a row with state and no key. A block in a shard SHALL stop at
every call of a component that declares state.

#### Scenario: Reversed component rows
- **WHEN** rows call `@counted(id)` whose `<li id>` declares `State` and the rows are reversed
- **THEN** each row keeps its count

### Requirement: No block in SVG or MathML
A block whose nearest enclosing element is `<svg>` or `<math>` or inside one,
outside a `foreignObject`, SHALL stop. The browser SHALL bind one that a
component brings there as the server wrote it and report it. The development
check SHALL compare element namespaces.

#### Scenario: A block in a drawing
- **WHEN** `if n.Get() > 0 { <circle/> }` stands inside `<svg>`
- **THEN** generation warns that it is inside <svg>

### Requirement: A block changes only its own Go
The generator SHALL change no Go outside a block's statement for the block;
a component whose float product would need a conversion SHALL stop a block
that calls it.

#### Scenario: A component with a float product
- **WHEN** a block calls a component that writes `{ x*x + 1 }` with `x` a float64
- **THEN** generation warns that it calls the component, which multiplies floating-point values, and the component's Go is unchanged

### Requirement: Script and style in any case
`<script>` and `<style>` SHALL stop a block whatever the case of their name.

#### Scenario: Mixed case
- **WHEN** a block's body holds `<sCRIPT>x()</sCRIPT>`
- **THEN** generation warns that its body writes a <script> element
