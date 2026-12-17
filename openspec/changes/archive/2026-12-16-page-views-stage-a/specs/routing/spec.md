## ADDED Requirements

### Requirement: Server-only pages
`//templstack:server` in a page's doc comment, beside `//templstack:page`,
SHALL keep that page server-only; above a package clause it SHALL cover
the pages of that directory, not those below. It SHALL take no words.

#### Scenario: On a page
- **WHEN** a qualifying page carries `//templstack:server`
- **THEN** its verdict is `server: //templstack:server`

#### Scenario: Words after it
- **WHEN** `//templstack:server x` is written
- **THEN** generation fails with `//templstack:server takes no arguments`

#### Scenario: Misplaced
- **WHEN** it stands in the doc comment of a function without a page directive
- **THEN** generation fails with `//templstack:server marks a page: put it beside //templstack:page`
