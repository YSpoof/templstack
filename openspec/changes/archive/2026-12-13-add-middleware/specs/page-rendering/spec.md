## ADDED Requirements

### Requirement: The render's request is the one middleware handed on
A page render SHALL derive its render context from the request that reaches
the page handler, so the values a wrapper around it put in the request's
context SHALL be in the `ctx` of every component and in the request
`ui.Request(ctx)` returns. This SHALL hold for the route tree's middleware
and for any handler a program wraps around `ui.Page` or `Handler()`.

#### Scenario: Wrapper around ui.Page
- **WHEN** a program serves `auth(ui.Page(page))` and `auth` hands on a request whose context holds `u` under its key
- **THEN** a component of the page reads `u` from `ctx`, and `ui.Request(ctx).Context()` holds it too

#### Scenario: Render outside HTTP
- **WHEN** a component is rendered with `ui.NewContext(context.Background())`
- **THEN** `ui.Request(ctx)` is nil and no value of a middleware is present
