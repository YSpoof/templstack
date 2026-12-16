## ADDED Requirements

### Requirement: Code files by their content names
The runtime SHALL import `exprs.js` and `pages.js` under the name its own
script elements announce in `data-templstack-exprs` and
`data-templstack-pages`, through the code module import, only when one
value is announced and it matches `^exprs-[0-9a-f]{24}\.js$` or
`^pages-[0-9a-f]{24}\.js$`; otherwise by the plain literal import.

#### Scenario: Announced names
- **WHEN** the page announces `exprs-X.js` and `pages-Y.js`
- **THEN** the runtime imports those two names beside itself, and no plain file

#### Scenario: Value of another form
- **WHEN** an announced value has the wrong length, upper-case digits, a path separator, `..`, a query, a fragment, a scheme, or the other file's stem
- **THEN** the runtime imports the plain file, and the code module import never sees the value

#### Scenario: Name no longer served
- **WHEN** the server answers 404 for the announced names at start
- **THEN** the document reloads once, as for a start-up module that fails to load
