## MODIFIED Requirements

### Requirement: A block publishes only what it reads
A block SHALL stop, rendered once on the server with a warning, when a value
it captures that is not state holds, at any depth, a struct with an exported
field that the block never reads. Only a field selector SHALL count as a
read: in the block, in the same-file components it calls, and in the bodies
of the functions of the package they call, followed transitively; a function
of another package SHALL read nothing. A struct SHALL count as read whole
only when a handler or effect function of the block hands it to a call. The
warning SHALL name the value, the unread fields and the remedies: a view
type, the value kept in state, or `//templstack:static`.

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

#### Scenario: A helper that takes the length
- **WHEN** the block shows `{ names(users) }` and `names` returns `len(list)`
- **THEN** generation warns that the block reads users, whose fields it does not show

#### Scenario: A helper that reads a field
- **WHEN** the block shows `{ o.Name } { contact(o) }` and `contact` of the package returns `o.Email`
- **THEN** it is a block

#### Scenario: Handed to state in a handler
- **WHEN** a row's handler writes `picked.Set(o)`
- **THEN** every field of `o`'s type counts as read
