## MODIFIED Requirements

### Requirement: A runtime that fails to load reloads once
A page written with `ui.Scripts()` SHALL reload once when its runtime's module
script fails to load, under the loop stop of a start-up module that fails,
when the page is shown. A page answering a request that is not GET or HEAD, or
whose runtime started, SHALL NOT reload this way. `recover.js` SHALL read the
document's members it uses (`currentScript`, `documentElement`,
`visibilityState`, `addEventListener`, `removeEventListener`) from the
document's prototypes, so that no named element of the markup, such as `<img
name="currentScript">`, turns the reload off or misleads it.

#### Scenario: A module fails while the page loads
- **WHEN** a module of the runtime's static graph fails to fetch on the first document load only
- **THEN** the page reloads once and its runtime is ready after it

#### Scenario: A module that always fails
- **WHEN** a module of the runtime's static graph fails to fetch on every load
- **THEN** the page reloads once, then stays plain HTML: two document requests

#### Scenario: Hidden page
- **WHEN** the runtime fails to load while the page is hidden
- **THEN** the page reloads once it is shown, not before

#### Scenario: Without sessionStorage
- **WHEN** the runtime fails to load and `sessionStorage` throws
- **THEN** the page does not reload

#### Scenario: Answer to a form's submission
- **WHEN** a page is rendered for a POST
- **THEN** it carries no `recover.js` element, and its head digest equals the GET answer's

#### Scenario: Markup that shadows the document's members
- **WHEN** an element of the page is named like one of those members and the runtime fails to load while the page is hidden
- **THEN** nothing reloads until the page is shown, which reloads it once and removes the listener (`browser/test/recover.test.mjs`: `an element named X hides nothing from the recovery`, one test for each member)
