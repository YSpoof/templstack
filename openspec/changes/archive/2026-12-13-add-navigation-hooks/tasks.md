# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The tasks assume the recommended answers to the open
questions of `design.md`. Group 1 (Go) and group 2's first task can start at
once. Groups 2 and 3 both edit the drivers: one owner builds them in order,
after the browser groups of `add-redirects` and `add-pending-state` (whose
`begin`/`end` clear the guard's suspension) and after group 1 of
`add-prefetch-triggers` (which moves prefetch out of `navigatePage.js`).
Group 4 needs 1 to 3.

## 1. Go: the guard attribute

- [x] 1.1 Add kind `g` to `kinds` in `browser/testdata/markers.json`; verify the Go and node tests that read the table pass
- [x] 1.2 Add `ConfirmLeave(condition bool, message string) templ.Attributes` (`rx/leave.go`, unrewritten form that fails the render naming `templstack generate`) and `ConfirmLeaveRef` writing `data-ts-REF="TOKEN g leave PAYLOAD"` with the message as the payload's last entry (`rx/ref/toggle.go` or a new `rx/ref/leave.go`); verify with Go unit tests (marker form, token, message escaping, `rx/ref/kinds_test.go`)
- [x] 1.3 Rewrite and check `ConfirmLeave` in the generator: direct spread only, `bool` condition, message reading no state (`internal/templgen/check.go`, `internal/templgen/rewrite.go`, `internal/transpile`); verify with golden cases in `internal/templgen/testdata/golden/leave` and `internal/templgen/testdata/errors/leave` for each scenario of "Leave guard checked by the generator"

## 2. Browser: the guard

- [x] 2.1 Add `browser/guard.js`: a page-wide registry of guards (owned, read untracked, document order), `asks()` returning the message or null, `suspend()`/`resume()`, a `beforeunload` listener present only while a guard is true and not suspended; bind kind `g` in `browser/bind.js` with its own payload parser (the message last); verify with `node --test browser/guard.test.mjs` (fake DOM: add and remove of the listener, order of messages, release with the owner, forged marker ignored)
- [x] 2.2 One helper in `createPages` that suspends the guard and then assigns, replaces or reloads, used by every document load and reload of both drivers; the suspension lifted by `begin()` and on `pageshow` with `persisted`; the option `redirect: true` of `go`/`follow`, passed by the procedure redirect (`browser/wire.js`) and the shard redirect (`browser/runtime.js`), never asked (`browser/navigatePage.js`, `browser/expr.js` docs); verify with node cases under both fakes
- [x] 2.3 Ask in the Navigation API driver, before `begin()`: push and replace before `intercept`, traversals when `event.cancelable` (also before the `reload` handler of an unknown entry), suspension for redirects and for document loads after the address moved (`browser/navigateApi.js`); verify with cases in `browser/navigate.api.test.mjs` and a new `browser/navigate.guard.test.mjs` for each row of design decision 2
- [x] 2.4 Ask in the History driver, before `begin()`: click, `go` and submit before `preventDefault`; never in `popstate`; the same suspensions (`browser/navigateHistory.js`); verify with the same `browser/navigate.guard.test.mjs` cases run under the History fake, scenario by scenario of "Leave guard on navigations in place", "Leave guard on back and forward" and "What the leave guard never asks"

## 3. Browser: link options and GET forms

- [x] 3.1 Add `data-templstack-replace` and `data-templstack-noscroll` to `attributes` in `browser/testdata/protocol.json`; read both in `linkOf` (`browser/navigatePage.js`) and honor them in both drivers (`history: "replace"` and no `event.scroll()`; `replace` and no `scrollTo`; `location.replace` on fallback); verify with `node --test` cases under both fakes for "Replacing links" and "Links that keep the scroll position"
- [x] 3.2 Add `browser/getForm.js` (`getFormDestination(form, submitter, location, patterns)`) and the table `browser/testdata/getforms.json` (methods, `formmethod`, targets, base target, reload attribute, action forms, file fields, fragment, verdict, URL); verify with `node --test browser/getForm.test.mjs` reading every entry
- [x] 3.3 Follow GET forms in place in both drivers (submit listener on the document after the application's, recorded submit for the Navigation API, `preventDefault` and `navigate` for History; guard, replace and noscroll apply; the pending mark on the form element) (`browser/navigateApi.js`, `browser/navigateHistory.js`); verify with `node --test browser/navigate.forms.test.mjs` under both fakes for "GET forms followed in place" and "Forms left to the browser"

## 4. Docs, example, end-to-end

- [x] 4.1 Document the guard (form, table of what is asked, what cannot be cancelled, `beforeunload` and the back-forward cache), the two attributes and GET forms in `docs/navigation.md`; replace the `beforeunload` line in `docs/reactivity.md`; `docs/reference.md`; verify the text against the specs scenario by scenario
- [x] 4.2 Add to `examples/hello` an edit page with `ConfirmLeave`, a tab bar with `data-templstack-replace` and a GET search form; verify with the example's server test (markers, no guard on other pages)
- [x] 4.3 Extend the headless Chrome tests once per driver (`browser/navigate_e2e_test.go`, `browser/navigateE2e.js`): dirty form, link, refuse then accept; back with a user activation under the Navigation API (asked) and under History (not asked); GET form in place; replace tab bar; noscroll pager; verify `scripts/e2e.sh` passes for both drivers

## 5. Integration

- [x] 5.1 Walk each scenario of both delta specs and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-navigation-hooks --strict` passes
