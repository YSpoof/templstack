# Spec Delta

## ADDED Requirements

### Requirement: A start-up module that fails to load reloads once
When the import of `exprs.js`, `pages.js` or the navigation module fails
while the runtime starts, the runtime SHALL reload the document once,
through the leave guard and a loop stop of one such reload a minute,
none without `sessionStorage`. When the stop refuses, the runtime SHALL go
on as before this change, with the failure's own report. A failed import
of `dev.js`, `debug.js` or `workerRegister.js` SHALL NOT reload.

#### Scenario: Navigation module of a gone runtime
- **WHEN** a page's `runtime.js` and its static imports loaded, and `navigate.js` of the same runtime directory then answers 404
- **THEN** the document reloads once

#### Scenario: Expressions missing
- **WHEN** the import of `exprs.js` fails at start
- **THEN** the document reloads once, and the console does not report `templstack: start failed` before the page goes

#### Scenario: Reload refused by the loop stop
- **WHEN** the tab already reloaded once within the last 60 seconds for a start-up module that failed, and the navigation module fails again
- **THEN** no reload happens, the console reports `templstack: navigation is not available` once, the page's bindings work and links load documents

#### Scenario: Hidden page
- **WHEN** the navigation module fails while the page is hidden
- **THEN** the page reloads once it is shown, not before

#### Scenario: Document load under way
- **WHEN** the navigation module fails after a redirect answer started loading its destination as a document
- **THEN** the page does not reload

#### Scenario: Visitor keeps the page
- **WHEN** a leave guard asks before the reload and the visitor keeps the page
- **THEN** the page stays, and the failure is reported as before this change

#### Scenario: On-demand module fails
- **WHEN** the import of `workerRegister.js` or, in development mode, `dev.js` fails
- **THEN** no reload happens and the console reports the failure, as before this change

#### Scenario: Static import fails
- **WHEN** `runtime.js` or a module it imports statically answers 404
- **THEN** no runtime code runs, nothing reloads, and the page stays plain HTML
