## MODIFIED Requirements

### Requirement: A redirect answer is never dropped
Before the navigation module is installed, and for good when it fails to
load, `go` SHALL load every destination as a document, with the same
destination check, the leave guard's question for `ui.Go` and none for a
redirect. A redirect answer of a form, a procedure or a shard SHALL end on its
destination, in place or as a document, but for one that "What only another tab's news makes a tab ask never navigates it"
(capability `live-shards`) does not follow; under the Navigation API with
precommit handlers one aborted before its address was committed, for a
navigation the visitor then refused at a leave guard, is not made again ("A
navigation the runtime cancels takes no one's place"). An aborted navigation the runtime
started SHALL leave no promise unhandled. `data-templstack="ready"` SHALL be
set only after the module was installed or failed.

#### Scenario: Form submitted before the page is ready
- **WHEN** a form whose function redirects to `/done` is submitted in place while the navigation module is still loading
- **THEN** `/done` loads as a document, the function ran once, and nothing is reported in the console

#### Scenario: Navigation module fails to load
- **WHEN** the navigation module fails to load and a procedure answers with a redirect to `/account`
- **THEN** `/account` loads as a document

#### Scenario: Destination without the runtime
- **WHEN** a form's redirect in place goes to a listed page that has no `@ui.Scripts()`
- **THEN** the page loads as a document and no unhandled rejection reaches the console

#### Scenario: A redirect that is not followed
- **WHEN** a live shard asked again for another tab's sign-out is answered with a redirect
- **THEN** it ends on no destination (`browser/test/sessionNews.redirect.test.mjs`: `a live shard asked again for another tab's sign-out does not take the page to the login`)
