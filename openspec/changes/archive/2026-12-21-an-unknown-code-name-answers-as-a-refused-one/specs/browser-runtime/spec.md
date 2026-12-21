## MODIFIED Requirements

### Requirement: A start-up module that fails to load reloads once
When the import of `exprs.js`, `pages.js` or the navigation module fails
while the runtime starts, the runtime SHALL reload the document once,
through the leave guard and a loop stop of one such reload a minute,
none without `sessionStorage`. When the stop refuses, the runtime SHALL go
on as before this change, with the failure's own report. A failed import
of `dev.js`, `debug.js` or `workerRegister.js` SHALL NOT reload.

A code module the page names that fails to import at start-up, while
`exprs.js` loaded, SHALL be probed before the reload, with a `HEAD` each
(`cache: "no-store"`, `redirect: "manual"`, `credentials: "same-origin"`).
First the code name the server reserves for this question in the page's own
runtime directory (`code-` and 24 zeros), which no module has and which the
framework alone answers 404 before any lookup and any middleware, with the
server's build in `X-Templstack-Page` (every other unknown name answers without
the build, as a refused module does): no answer, another build than the page's
or no build header SHALL reload as before, and nothing more is probed. Only when that build is the page's, the module's own address, through
its chain: a 2xx (a transient failure), a 5xx (a middleware that failed) or no
answer SHALL reload as before; any other answer, a 4xx or a redirect, means the
middleware refused the module, and the runtime SHALL NOT reload: the page
stays unbound, and the start fails with one error that names the module, says
that a page that needs no code is served with `csr=false`, and points to
`docs/middlewarecode.md`. When `exprs.js` failed too, the page SHALL reload as
before and nothing is probed. A code module that fails after start-up (a
navigation's or a shard's) SHALL send no probe and behave as before.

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

#### Scenario: A build probe that tells nothing
- **WHEN** a code module of the page fails to import at start-up and the build probe gets no answer, or a 404 naming another build, or a 404 without a build header
- **THEN** the document reloads once, and the only request is the build probe, a `HEAD` of `code-000000000000000000000000.js` (`browser/test/runtime.gone.test.mjs`: `a code module that fails at start-up: the build probe gets no answer`, `...: the build probe names another build`, `...: the build probe names no build`)

#### Scenario: A module that answers a success or a failure of the server
- **WHEN** the build probe names the page's build and the `HEAD` of the module's own address answers 200, answers 503, or gets no answer
- **THEN** the document reloads once after both probes (`browser/test/runtime.gone.test.mjs`: `a code module that fails at start-up: the module answers 200: a transient failure`, `...: the module answers 503: a failing gate`, `...: the module's probe gets no answer`)

#### Scenario: A module its middleware refused
- **WHEN** the build probe names the page's build and the `HEAD` of the module's own address answers 401, 403 or 404, or is a redirect
- **THEN** the document does not reload, `data-templstack` is not set, the failure of the start names the module and holds `refused`, `csr=false` and `docs/middlewarecode.md`, and nothing is reported to the console before it (`browser/test/runtime.gone.test.mjs`: `a code module that fails at start-up: the module answers 401`, `...: the module answers 403`, `...: the module answers 404`, `...: the module's address redirects`)

#### Scenario: The server's own answers
- **WHEN** a code module fails to import at start-up and the server answers the reserved name with the page's build and the module's address, refused by its guard with `ui.ErrorPage(w, r, 404)`, with a plain 404 (`Cache-Control: no-store`, no build); or answers the reserved name with no build
- **THEN** in the first case the runtime reports the module refused after both probes; in the second the document reloads after the build probe alone (`browser/test/code.test.mjs`: `refusedCode: the probe names the page's build, the guard refuses`, `refusedCode: the probe names no build`)

#### Scenario: Expressions failed beside a refused module
- **WHEN** `exprs.js` fails to import beside a code module that its middleware would refuse
- **THEN** the document reloads once and no probe is sent (`browser/test/runtime.gone.test.mjs`: `exprs.js failing beside a refused code module reloads without a probe`)

#### Scenario: A module that fails after start-up
- **WHEN** a code module fails to load after start-up, for a navigation or a shard
- **THEN** no probe is sent and the page does not reload (`browser/test/runtime.gone.test.mjs`: `a code module that fails after start-up, for a navigation or a shard, sends no probe`)

