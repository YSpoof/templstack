## MODIFIED Requirements

### Requirement: Page data and views in tests
`c.PageData(path, uitest.Read(res, args...)...)` SHALL send the page data
request of the page at path and return its answer, whose `Item(i)` reads
read i as `Resource`'s answer does; `c.HasView(pattern)` SHALL report
whether that page has a view, and `c.RendersInBrowser(pattern)` whether the
browser renders it on navigation, both in the route tree the client's handler
hands an address of that page to, so that with two trees that both have the
pattern each tree's client answers for its own. Both SHALL fail the test for a
pattern that tree does not have. Both SHALL find the tree by a request the
tree's handler ends at once, answered `400`, before any middleware or page of
the tree runs and without a panic, so that no recovering middleware around the
client's handler is entered and a guard's answer does not matter.

#### Scenario: Items
- **WHEN** a test reads a page's resource through `PageData`
- **THEN** `uitest.Value` of its item equals `uitest.Embedded` of the first load

#### Scenario: Unknown pattern
- **WHEN** `HasView` gets a pattern no route tree has
- **THEN** the test fails

#### Scenario: The root page
- **WHEN** `HasView` gets `/` or `/{$}` for a root page with a view
- **THEN** both are true

#### Scenario: Two trees with one pattern
- **WHEN** two route trees of one binary both have the pages `/` and `/members`, the second with views, and a client of each tree's handler asks `HasView` and `RendersInBrowser`
- **THEN** the first tree's client gets false for both patterns, the second's true, and each tree's `pages.js` names no view of the other

#### Scenario: The tree is found without a panic
- **WHEN** a client of a handler wrapped in a recovering middleware (which recovers, logs and answers 500) asks `HasView` and `RendersInBrowser` for a page with a view, a marked page, a guarded one, the pages of a slash tree, a pattern the tree lacks and a malformed one
- **THEN** the middleware never recovers anything, each answer equals the bare handler's client's, and the two failures are those of the bare client (`ui/uitest` `TestViewProbeEntersNoRecover`)

#### Scenario: The probe runs no middleware
- **WHEN** the handler gets the probe's request for the guarded page `/data/guarded`, which answers 403 without its cookie
- **THEN** the tree is learned and the answer is the mux's 400, and the same page without the probe answers 403 (`ui/uitest` `TestViewProbeRunsNoMiddleware`)

### Requirement: Listing the resources a handler serves
`Client.Resources()` SHALL return the resources the client's handler serves,
sorted by name: those created at package level in the packages of its route
tree, as its endpoint answers them, and no procedure, shard, form or stream.
Each SHALL be a `uitest.ResourceInfo`: `Name`, the registered name; `Args`, the
Go type of each argument as text; `Live`, set for a resource made with
`ui.Live`; and `ZeroArgs()`, the zero value of each argument. A client of
another tree SHALL list that tree's resources only, and a client of a handler that
reaches no route tree SHALL fail the test, naming `uitest.Resources`.

#### Scenario: A tree's list
- **WHEN** a test lists the resources of the fixture handler
- **THEN** it gets exactly `data.posts`, `data.where`, `fixture.mine`, `fixture.posts`, `fixture.visits`, `guarded.secret`, `guarded.tally` and `share.files`; `fixture.posts` has `Args` `["int"]`, `data.where` none, `share.files` has `ZeroArgs()` `[""]`, and `fixture.visits`, `guarded.tally` and `fixture.mine` are live (`ui/uitest` `TestResourcesListTheTree`)

#### Scenario: Two trees
- **WHEN** one test binary holds a client of the fixture and one of a slash tree
- **THEN** each lists its own resources and reaches none of the other's (`ui/uitest` `TestResourcesTwoTrees`)

#### Scenario: A handler without a route tree
- **WHEN** a client of a handler that reaches no route tree lists the resources or reads one by name
- **THEN** the test fails, naming `uitest.Resources` and saying `the client's handler reaches no route tree at /` (`ui/uitest` `TestResourcesNoRouteTree`)

#### Scenario: Slice, struct, bool and float arguments
- **WHEN** a tree has resources that take a `[]int`, an `args.Point`, a `bool` and a `float64`
- **THEN** `Args` holds `[]int`, `args.Point`, `bool` and `float64` as Go writes them, and `ZeroArgs()` gives `[]int(nil)`, `args.Point{}`, `false` and `0.0` (`ui/uitest` `TestResourcesOfOtherArgumentTypes`)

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

#### Scenario: Arguments of a slice, a struct, a bool and a float
- **WHEN** a resource that takes a `[]int` is read by name with `[]int{1, 2, 3}`, one that takes an `args.Point` with `{X: 3, Y: 4}`, one that takes a `bool` with `true` and one that takes a `float64` with `1.5`, and each listed resource is read with its `ZeroArgs()`
- **THEN** the answers are `6`, `3,4`, `flag true` and `3`, and every zero-argument read is answered 200 (`ui/uitest` `TestResourcesOfOtherArgumentTypes`)

#### Scenario: An argument of another type
- **WHEN** the `bool` resource is read by name with `"yes"`
- **THEN** the test fails, naming `uitest.ResourceByName` and the type `string`, as a call is refused (`ui/uitest` `TestResourcesOfOtherArgumentTypes`)

#### Scenario: A handler without a route tree
- **WHEN** a client of a handler that reaches no route tree reads `fixture.posts` by name
- **THEN** the test fails, naming `uitest.Resources` and saying the handler reaches no route tree (`ui/uitest` `TestResourcesNoRouteTree`)
