# Spec Delta

## ADDED Requirements

### Requirement: The browser reads a slash tree's addresses as the server does
For the pages of a slash tree whose views the browser renders, the address
the browser sends a navigation to SHALL be the one the route handler's form
step answers without a redirect, and the path parameters the browser reads at
it SHALL be those the handler's mux gives the page: a `{...}` value joined
by slashes, never holding the final `/`. `browser/testdata/slashpaths.json`
SHALL hold the cases, read by the browser's tests and by the Go tests of the
examples, so that neither side changes alone.

#### Scenario: The shared table
- **WHEN** every row of the table with an address is run through the browser's address and parameter reading, and through the form step and a mux of the rows' pages
- **THEN** the browser's address is the form step's, and the parameters agree, for the root, a page, one and two parameters, an escaped value, a name with a dot in an earlier segment, a rest with a tail and without

#### Scenario: A file's address
- **WHEN** a row's page is `/feed.xml`
- **THEN** the table has no address for it, in either form, and the server decides

#### Scenario: Outside a slash tree
- **WHEN** the same rows are read for a tree whose addresses end without a slash
- **THEN** the address is the path without its final slash, the root's aside, and the parameters read are the same
