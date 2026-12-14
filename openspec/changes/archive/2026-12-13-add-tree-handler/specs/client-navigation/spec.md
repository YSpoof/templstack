# Spec Delta

## MODIFIED Requirements

### Requirement: The build value
BUILD SHALL be 24 hexadecimal characters of a hash over the runtime modules,
every expression module and page list the program serves, each tree's too,
and a SHA-256 of the running executable. It SHALL be the same for every page
of one build, whichever tree's handler served it, and across restarts, and
SHALL change when any of them changes. A registration made after pages were
served SHALL change it. The framework's script element SHALL carry
`data-templstack-build="BUILD"`.

#### Scenario: Restart of the same build
- **WHEN** the same program is restarted and a visitor on an open page follows a link
- **THEN** the build values match and the destination is shown in place

#### Scenario: Changed expression table
- **WHEN** a template change alters the expression table and the program is rebuilt
- **THEN** its pages carry a different build value

#### Scenario: Late registration
- **WHEN** `ui.RegisterPages` is called after pages were served
- **THEN** the pages rendered afterwards carry a different build value

#### Scenario: Page moved between trees
- **WHEN** a page moves from one route tree to another of the same program and the program is rebuilt, the executable's digest being unavailable
- **THEN** its pages carry a different build value

#### Scenario: Two handlers of one program
- **WHEN** the handlers of two trees of one program serve pages
- **THEN** the pages of both carry the same build value

### Requirement: The page list
The browser SHALL learn the application's pages from the module
`/_templstack/pages.js` of the handler that served the page, whose patterns
and registration the `routing` capability specifies (requirement "Page list
for client navigation"). A link SHALL be a page of the application when its
path matches a pattern; a parameter segment SHALL match any non-empty
segment.

#### Scenario: Parameter value the server refuses
- **WHEN** `/posts/{}` is in the list and a visitor clicks a link to `/posts/abc` for a page with an integer parameter
- **THEN** the destination is fetched and the server's not-found page is shown in place

#### Scenario: Unknown path
- **WHEN** a visitor clicks a link to `/nothing-here`, which matches no pattern
- **THEN** the browser loads it as a document and shows the server's not-found page

#### Scenario: Page of another tree
- **WHEN** a page served by `lan.Handler()` links to `/admin`, a page of another tree, and the visitor hovers and clicks it
- **THEN** nothing is prefetched or fetched in place, and `/admin` loads as a document
