## MODIFIED Requirements

### Requirement: Warning about published fields
The generator SHALL warn, once per resource and file, when the result of
a followed read holds an exported field the file never reads, and SHALL
generate the page all the same. A field that a binding names by a constant,
`BindField(s, "F")` or `BindAt(rows, key, "F")` (and `Key`, which `BindAt` binds
by), SHALL count as read: the browser reads and writes it. A name that is not a
constant counts nothing.
A struct passed to a component counts as read by what that component reads:
a component the generator can read (of the file's package or of another package
of the module) adds the fields its form reads, through the components it
renders; anything else (a Go function, a component value, a component of
another module, a component marked `//templstack:server`, a shard placement)
counts every field of the struct, since the whole value travels. A call of
`rx`, `on` or `templ` counts nothing. A field that no one reads SHALL still
warn.

#### Scenario: An unread field
- **WHEN** a template shows `account.Get(ctx).Name` and nothing reads `Account.Email`
- **THEN** the generator warns that `Account.Email` is read nowhere in this file

#### Scenario: A field read in a handler
- **WHEN** a template shows `profile.Get(ctx).Name` and a handler reads `profile.Get(ctx).Bio`
- **THEN** the generator does not warn

#### Scenario: A field a binding names
- **WHEN** a page binds `BindField(n, "Text")` of a `Note` with `Text` and `Extra`, and another binds `BindAt(rows, t.Key, "Done")` of a `Task`
- **THEN** the generator warns only that `Note.Extra` is read nowhere in this file, and not of `Note.Text`, `Task.Done` or `Task.Key` (`internal/templgen` `TestBindingsReadFields`)

#### Scenario: A struct passed to components
- **WHEN** a page ranges the followed `cards` and passes each `Card` to `kit.ItemCard`, which shows `Title` and passes the card on to `kit.Badge`, which shows `Kind`, and `Extra` is read by no component
- **THEN** the generator warns only that `Card.Extra` is read nowhere in this file, and not of `Card.Title`, `Card.Kind` or `Card.ID` (`internal/templgen` `TestPassedReadsCountTheCallee`, page `Cards`)

#### Scenario: A field of struct type passed on
- **WHEN** a page reads `shelf.Get(ctx)`, shows `s.Name` and passes `s.Top`, a struct, to `kit.Row`, which shows its `Name` and `Length`
- **THEN** the generator does not warn (`internal/templgen` `TestPassedReadsCountTheCallee`, page `Tracks`)

#### Scenario: A struct the generator cannot read
- **WHEN** a page passes a followed result whole to a shard placement, `@dealShard.Component(d)`, or to a component marked `//templstack:server`, `@kit.Vault(s)`
- **THEN** every field of the struct counts as read, and the generator does not warn (`internal/templgen` `TestPassedReadsCountTheCallee`, pages `Deals`, `Followed`)
