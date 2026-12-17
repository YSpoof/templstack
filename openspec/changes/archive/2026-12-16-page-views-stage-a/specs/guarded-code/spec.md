## MODIFIED Requirements

### Requirement: Code request recognition
`ui.CodeRequest(r)` SHALL be true exactly for a GET or HEAD whose path is a
code module's or a page view's address as the handler serves it, a name of
no module included, by the test the handler routes with.

#### Scenario: Module address
- **WHEN** a GET or HEAD of `/_templstack/runtime-HASH/code-ID.js` is asked about
- **THEN** it is true

#### Scenario: View module address
- **WHEN** a GET or HEAD of `/_templstack/runtime-HASH/view-X.js` is asked about
- **THEN** it is true; a POST or an escaped spelling is false

#### Scenario: Other framework paths
- **WHEN** a runtime file, `exprs.js`, `pages.js`, a call, a shard, a stream, the live path, the worker, the stylesheet, a form post, or another method on a module address is asked about
- **THEN** it is false
