# Spec Delta

## MODIFIED Requirements

### Requirement: Warning about published fields
The generator SHALL warn, once per resource and file, when the result of
a followed read holds an exported field the file never reads, and SHALL
generate the page all the same. A field that a binding names by a constant,
`BindField(s, "F")` or `BindAt(rows, key, "F")` (and `Key`, which `BindAt` binds
by), SHALL count as read: the browser reads and writes it. A name that is not a
constant counts nothing.

#### Scenario: An unread field
- **WHEN** a template shows `account.Get(ctx).Name` and nothing reads `Account.Email`
- **THEN** the generator warns that `Account.Email` is read nowhere in this file

#### Scenario: A field read in a handler
- **WHEN** a template shows `profile.Get(ctx).Name` and a handler reads `profile.Get(ctx).Bio`
- **THEN** the generator does not warn

#### Scenario: A field a binding names
- **WHEN** a page binds `BindField(n, "Text")` of a `Note` with `Text` and `Extra`, and another binds `BindAt(rows, t.Key, "Done")` of a `Task`
- **THEN** the generator warns only that `Note.Extra` is read nowhere in this file, and not of `Note.Text`, `Task.Done` or `Task.Key` (`internal/templgen` `TestBindingsReadFields`)
