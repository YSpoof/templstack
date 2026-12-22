## ADDED Requirements

### Requirement: An error page of an example shows fixed words
The error page of each example (`examples/layouts`, `examples/params`,
`examples/routing`, `examples/statuses`) and each error page the docs show
(`docs/errorpage.md`) SHALL write words of its own and never text taken from
the request: not the path and the query, which any link can write, nor a
header, which any client can send, since shown there it is a message of the
visitor's under the application's own layout and menu. The framework SHALL
still let an error page read the request (`ui.Request(ctx)`).

#### Scenario: The layouts example
- **WHEN** `GET /nowhere` is requested of `examples/layouts`
- **THEN** the answer is 404 with `<p>Nothing lives at this address.</p>` inside the root layout (`examples/layouts` `TestLayouts`)

#### Scenario: The params example
- **WHEN** `GET /users` is requested of `examples/params`
- **THEN** the answer is 404 with `<p>No page answers this address.</p>` inside the layout (`examples/params` `TestParameters`)

#### Scenario: The routing example
- **WHEN** `GET /books/two` and `GET /nowhere` are requested of `examples/routing`
- **THEN** each answer is 404 with `<p>Nothing lives at this address.</p>` inside the layout (`examples/routing` `TestRoutes`)

#### Scenario: The statuses example refuses a visitor
- **WHEN** `GET /staff?as=ada` is requested of `examples/statuses` as a document and as a navigation in place
- **THEN** each answer is 403 with `<p>Only the lead of the team may enter this page.</p>` and the page header (`examples/statuses` `TestStaffRoom`)

#### Scenario: The statuses example names nothing
- **WHEN** `GET /nowhere` is requested of `examples/statuses`
- **THEN** the answer is 404 with `<p>Nothing lives at this address.</p>` inside the layout, and the page does not hold `nowhere` (`examples/statuses` `TestChosenStatuses`)

#### Scenario: An error page may read the request
- **WHEN** a fixture error page of `internal/integration` writes `ui.Request(ctx).URL.Path` and `GET /missing` and `GET /posts/missing` are requested
- **THEN** each answer is 404 with `Nothing lives at <code>` followed by the escaped path and `</code>.` (`internal/integration` `TestRoutes`)
