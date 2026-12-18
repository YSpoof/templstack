# Spec Delta

## ADDED Requirements

### Requirement: A csr=false page and the handles of its components
A `csr=false` page SHALL accept a component that reads a procedure, a form or a
resource of its package as a hidden handle when nothing the component does with
it needs the runtime: `Pending()`, `Error`, a form's `Attrs` and `Field` render
on the server. A handler of the component that calls the procedure SHALL be
an error at the handler, `csr=false page: on.Click needs the browser runtime,
which this page does not load`.

#### Scenario: Rendered by the server alone
- **WHEN** a `csr=false` page calls a component whose form reads `signup.Attrs()`, `signup.Field("Name")` and `save.Pending()`
- **THEN** generation reports no error and the page's verdict is `csr=false: the page loads no runtime`

#### Scenario: A handler that calls the procedure
- **WHEN** a `csr=false` page calls a component whose button has `on.Click(func() { _ = save.Call() })`
- **THEN** generation fails at `on.Click` with `csr=false page: on.Click needs the browser runtime, which this page does not load`
