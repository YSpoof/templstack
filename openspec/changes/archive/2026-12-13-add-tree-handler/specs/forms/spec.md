# Spec Delta

## MODIFIED Requirements

### Requirement: Forms are guarded by their package's middleware
A form SHALL be attributed, when it is created, to the middleware chain of
the package whose code created it, as a procedure is, attached packages
included. A submission whose request did not run every middleware of that
chain SHALL be answered 404 before its body is read, and the function SHALL
NOT run. `f.Attrs()` of such a form on a page whose request did not run that
chain SHALL fail the render.

#### Scenario: Guarded form posted elsewhere
- **WHEN** `POST /about?_form=admin.purge` arrives for a form created in the package of `/admin`, which has middleware, and `/about` has none
- **THEN** the answer is 404 and the function does not run

#### Scenario: Guarded form on its page
- **WHEN** the form is submitted on `/admin`, with or without the runtime
- **THEN** it runs behind the middleware, whose redirect or refusal is the answer otherwise

#### Scenario: Form of an unguarded package
- **WHEN** a form created in a package of the tree without middleware is submitted on any page of the tree
- **THEN** it runs

#### Scenario: Form of an attached package
- **WHEN** `admin` attaches `features/ban`, which declares form `ban.reason`, and it is submitted on `/about`, which has no middleware
- **THEN** the answer is 404 and the function does not run
