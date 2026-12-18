# Spec Delta

## MODIFIED Requirements

### Requirement: Server-only pages
`//templstack:server` in a page's doc comment, beside `//templstack:page`,
SHALL keep that page server-only; above a package clause it SHALL cover
the pages of that directory, not those below. It SHALL take free words after it
on the same line, its reason. The route tree's page SHALL carry whether the
page is kept on the server (`Server`), the reason as written (`Reason`) and the
place of its function's name (`File`, `Line`, `Col`). A `//templstack:server`
in the doc comment of any function declaration SHALL be accepted (in a
component's it keeps the component out of the browser's renders, which the
template generator reads); one that stands in neither a function's doc comment
nor above a package clause SHALL be refused.

#### Scenario: On a page
- **WHEN** a qualifying page carries `//templstack:server`
- **THEN** its verdict is `SSR: //templstack:server`

#### Scenario: Words after it
- **WHEN** `//templstack:server reads the session` is written in a page's doc comment, and `//templstack:server todo: goPage` above a package clause
- **THEN** the page carries the reason `reads the session`, the pages of the package `todo: goPage`, and a page marked with no words an empty reason (`internal/routes` `TestPagesServerMarks`)

#### Scenario: Misplaced
- **WHEN** it stands neither in the doc comment of a function nor above a package clause
- **THEN** generation fails with `//templstack:server marks a page or a component: put it in the doc comment of one, or above the package clause` (`internal/routes` `TestErrors`, `testdata/errors/server`)
