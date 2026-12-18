## ADDED Requirements

### Requirement: Listing the resources a handler serves
`Client.Resources()` SHALL return the resources the client's handler serves,
sorted by name: those created at package level in the packages of its route
tree, as its endpoint answers them, and no procedure, shard, form or stream.
Each SHALL be a `uitest.ResourceInfo`: `Name`, the registered name; `Args`, the
Go type of each argument as text; `Live`, set for a resource made with
`ui.Live`; and `ZeroArgs()`, the zero value of each argument. A client of
another tree SHALL list that tree's resources only.

#### Scenario: A tree's list
- **WHEN** a test lists the resources of the fixture handler
- **THEN** it gets exactly `data.posts`, `data.where`, `fixture.mine`, `fixture.posts`, `fixture.visits`, `guarded.secret`, `guarded.tally` and `share.files`; `fixture.posts` has `Args` `["int"]`, `data.where` none, `share.files` has `ZeroArgs()` `[""]`, and `fixture.visits`, `guarded.tally` and `fixture.mine` are live (`ui/uitest` `TestResourcesListTheTree`)

#### Scenario: Two trees
- **WHEN** one test binary holds a client of the fixture and one of a slash tree
- **THEN** each lists its own resources and reaches none of the other's (`ui/uitest` `TestResourcesTwoTrees`)

### Requirement: Reading a resource by name
`Client.ResourceByName(name, args...)` SHALL read the resource `name`, one of
`Resources()`, as `Resource` does and return the same answer; the arguments
SHALL be checked against the resource's parameters as a call is checked
(`ResourceInfo.ZeroArgs()` gives zero values). It SHALL fail the test for a name
the handler does not serve, also one of another tree, and for a wrong number of
arguments. Its answer SHALL show what the resource's middleware does before
the arguments are read: a resource of a guarded directory refuses an anonymous
visitor whatever the arguments, so a test that sends every resource its zero
arguments proves that a guard refuses, and an answer other than 200 for a
resource without a guard may be the function failing for zero values
(`cx.Fail(404)`), not a rule.

#### Scenario: Guarded and open resources
- **WHEN** an anonymous client reads `guarded.secret`, `guarded.tally` and `data.where` by name, then as a visitor with the cookie `member` of `1`
- **THEN** the first two answer 403 and `data.where` 200 with a text; the member reads `guarded.secret` as `the members' secret` (`ui/uitest` `TestResourceByNameAnonymous`)

#### Scenario: Arguments
- **WHEN** `fixture.posts` is read by name with `1`, and with `0`, and every listed resource is read with its `ZeroArgs()`
- **THEN** the first equals `Resource` by handle, `0` answers 404, and every read gets an answer (`ui/uitest` `TestResourceByNameArguments`)

#### Scenario: Misuse
- **WHEN** a test reads `nothing.here`, `slashed.notes` (a resource of another tree) or `fixture.posts` without its argument
- **THEN** the test fails with `serves no resource "NAME"` for the first two and `takes 1 argument, got 0` for the third (`ui/uitest` `TestResourceByNameMisuse`)

#### Scenario: Every resource refuses an anonymous visitor
- **WHEN** a test reads each listed resource with its zero arguments as an anonymous client and fails for any answered 200 that is not listed as open
- **THEN** it passes for the fixture (`ui/uitest` `TestResourcesRefuseAnonymous`)
