## ADDED Requirements

### Requirement: Statements, loops and class in a view
A page's view SHALL write the statements, initializers, loops and `class`
items of "Statements in a body", "Initializers of if and switch", "Loops that are
not a range over a slice" and "class with a list of items", as a block does,
and the browser's render SHALL equal the server's. The verdict of a page
SHALL name the first of them that stops, with the translator's message.

#### Scenario: A statement that writes nothing
- **WHEN** a page's body has `{{ _ = greeting }}`
- **THEN** the view writes nothing for it and the page has a view

#### Scenario: A statement with several values
- **WHEN** a page's body has a statement that assigns several values
- **THEN** its stop is `has a {{ }} statement the browser cannot run: ... assigns several values in one statement: write one assignment per statement (at FILE:L:C)`, class `stmt`

### Requirement: Reads that statements assign
A page's reads SHALL be known before rendering only when their arguments
are: a read whose argument is a local that a statement assigns after its
declaration SHALL make the page's view navigate through the server, with
`reads R with an argument that depends on NAME, which only rendering gives`
(at the read); a statement that assigns a local no read depends on SHALL
leave the view navigating in the browser.

#### Scenario: An assigned argument
- **WHEN** a page declares `query := "a"`, then `query += "!"`, and reads `listRows.Get(ctx, query)`
- **THEN** its navigation is `reads listRows with an argument that depends on query, which only rendering gives (at assigned.templ:13:24)`

#### Scenario: An assigned local no read depends on
- **WHEN** a page declares `n := 1`, writes `n++`, and reads `listRows.Get(ctx, "a")`
- **THEN** its view navigates in the browser

### Requirement: Keep in a view
A page's view SHALL write an element that `Keep` keeps as the server does,
and after a navigation in place the browser's render SHALL keep the same
node as the server's navigation does; a kept element brings the token of the
render it came with in both.

#### Scenario: A kept panel
- **WHEN** a page writes `<aside id="panel" { Keep()... }>kept</aside>` and
  the visitor navigates in place to another page that writes it
- **THEN** the page has a view, and the panel on screen is the same node
  after a server navigation and after one the browser renders

### Requirement: Explain says a slash tree's pages navigate through the server
For a page with a view in a tree whose addresses end in a slash
(`//templstack:slash`), `templstack generate -explain` SHALL print `view;
server navigation: the tree's addresses end in a slash (//templstack:slash),
and the browser renders no view of such a tree`, and count it as a view with
server navigation; a page that stops keeps its stop.

#### Scenario: The pages of a slash tree
- **WHEN** `-explain` and `-explain=all` run over the examples, which hold a slash tree with a page
- **THEN** its pages print the verdict above, as the pinned goldens have it
