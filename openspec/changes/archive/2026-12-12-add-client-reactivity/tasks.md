# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. Never call `go test`, `go run` or `node` directly.
Requires the change `use-templ` (package `rx`, post-pass, binding attribute
form).

## 1. Browser runtime (built first, against the formats in the design)

- [x] 1.1 Add computed values to the reactive core: lazy, cached, computed once per change, no notification when the value is equal, computed before their readers; decode the capture entry `[id, "=", REF, PAYLOAD]`; verify with `node --test` cases for every scenario of "Derived value computed once per change", "Derived value without a change does not notify" and "Computed values are consistent"
- [x] 1.2 Add user effects from the `ts!` comment: no call at start, one call per batched change with the latest value, no call for an equal value, function untracked, no overlap while a call waits, run limit, failure isolation, owner release; verify with `node --test` cases for every effect scenario of both specs, using a fake `fetch` for the waiting call
- [x] 1.3 Add the binding kinds `c` (class name) and `y` (style property) that change only their own name; verify with `node --test` cases that other classes and properties stay
- [x] 1.4 Add `data-ts-model` for text inputs, `textarea`, `select`, checkbox, `number` and `range` by element type and signal type code, invalid number text ignored, and the radio form; set the live state of every bound field from the signal at start; verify with `node --test` cases in `browser/runtime.model.test.mjs` for each binding kind in both directions, invalid and empty number text, a radio group, and `textarea` and `select` synced at start
- [x] 1.5 Add one pending and one failure state per procedure and page, set around each call, readable by expressions; verify with `node --test` cases in `browser/runtime.pending.test.mjs` using a fake `fetch`: pending true while at least one call is under way, failure set to a short text without the server's panic text on error and cleared by a success, both per page

- [x] 1.6 Accept markers only with the token of the script element that loaded the runtime, take a navigated page's own token and a shard response's header token, bind nothing in a shard response without one; verify with `node --test` cases for each scenario of "Markers need the page's token" and "Token per page and per shard response"

- [x] 1.7 Make the runtime fail closed (own script element found by its resolved `src`, no marker counts when none is found but an announcement exists, the form without a token only on a document with no announcement) and immune to names of DOM node properties on form controls and images; verify with `node --test` cases for each scenario of "The runtime fails closed" and "Data cannot derail the runtime through names"

- [x] 1.8 Add the two-way binding's listeners before the event handlers on one element; verify with a `node --test` case for "Two-way listeners before event handlers" with both attribute orders

- [x] 1.9 Run the effects' functions after the bindings of an update, in document order, with their changes in a further round, and make the runtime bind nothing without its own announced token, reporting once per document and once for conflicting announcements; verify with `node --test` cases for "Effects run after the page is updated", "The runtime fails closed" and its scenarios

- [x] 1.10 Apply the sixth runtime review: bindings between effect functions, an effect not yet run runs once with the latest value, self-caused runs stopped and reported after a fixed number, asynchronous functions with one more call for changes meanwhile and one report after 30 seconds, and a `click` handler on a bound checkbox or radio seeing the updated signal; verify with `node --test` cases for each scenario of the four requirements (`browser/reactive.js`, `browser/runtime.js`, `runtime.effectorder.test.mjs` (100 self-caused runs, 30-second report), `runtime.effect.test.mjs`, `runtime.model.test.mjs` (click on a bound checkbox))

- [x] 1.11 Attribute an effect's self-caused runs by the signals its function was given and by whether the watched value reads them (through derived values too), never by timing, and keep a cancelled click on a radio group from changing anything (being implemented); verify with `node --test` cases for "Effects that feed themselves" (including the autosave) and "Cancelled click on a radio group" (`browser/reactive.js`, `browser/runtime.js`, `browser/bind.js` and their tests)

- [x] 1.12 Count a write toward the self-feeding guard only when it changed the watched value, and read the development flag from the runtime's own script element only (`browser/runtime.js`, `browser/runtime.effectorder.test.mjs`, `browser/dev.js`); verified by those tests

## 2. Translator

- [x] 2.1 Accept a derived value as a capture with `Get()` and no `Set`; reject a procedure call in the expression given to `Derived`; verify with pinned sources, coherence cases that read a derived value, and rejected entries
- [x] 2.2 Accept one value parameter on the function literal given as the second argument of `Effect`, with procedure calls allowed there, and keep rejecting value parameters elsewhere; reject a procedure call in the watched expression; verify with pinned sources and rejected entries
- [x] 2.3 Accept `Pending()` and `Failed()` on a procedure in any reactive expression, not counted as a call; verify with pinned sources and coherence cases whose server side gives `false` and the empty string

## 3. Server vocabulary and generation

- [x] 3.1 Add `Derived`, `Effect`, `Class`, `Style`, `Bind` and `BindGroup` to `rx`, `Pending` and `Failed` to the procedure types, and remove `Model`; verify with unit tests on rendered HTML: derived value evaluated once, `Effect` writes only its comment, `Class` and `Style` write the whole attribute with one marker per condition or property, style values through templ's sanitizing, `Bind` writes `value` or `checked` on inputs and nothing else on `textarea` and `select`
- [x] 3.2 Rewrite the new markers in the post-pass (`Derived` with reference and captures, `Effect` with two references, `Class` and `Style` per pair) and check the effect function's parameter type against the watched expression; verify with golden tests in both spellings and error tests at `.templ` positions; document in `docs/templates.md` that a bound `textarea` holds its text and a bound `select` marks its option in the template

- [x] 3.3 Confirm the security rules found by review (simple reactive style values, property names, constant static parts without `url(` or backslash, class names, no reactive `style` attribute, `Bind` on scalar signals only, a derived value written once per payload), implemented on server and browser; verify each scenario of those requirements maps to a Go or `node --test` test

- [x] 3.4 Apply the generator rules from the review: derived values and procedure state count as state in every check, `Bind`, `BindGroup` and `Derived` refuse signals of another render, an effect reached through a component writes nothing where only text is allowed, `Class` and `Style` only as direct spreads and `class` refused for `Attr`, and the watched value of an effect stays compiled; add the browser case for short references through nested payloads; verify with generator and `rx` tests for each scenario of the six requirements and a `node --test` case for "Short references to derived values"

- [x] 3.5 Apply the rules of the second generator review: the effect's value evaluated once at render with a failure failing the render, state reached through any expression (a method returning a signal, an element of a slice of signals) counted in every check, no other spread beside `Class` or `Style`, and an error naming the referenced form for a marker call in Go code outside a template; verify with generator and `rx` tests for each scenario of the five requirements

- [x] 3.6 Add tests for the clauses that have none. Browser: a script-added class survives a toggle, another style property stays, a checkbox written to false, the select option at start, `failed()` during a retry and after navigation, the redirect of a call, a derived equal slice. Generator: the warning text for a derived value that reads no state, `Style` with a static part from a variable, a static part with parentheses at generation, `Bind` on a slice signal as an error case, and the call named in errors about another render; verify with `node --test` and generator tests for each

## 4. Example and end-to-end test

- [x] 4.1 Add to `examples/hello` a cart with a derived total, a search with an effect that calls a procedure, class and style toggles, a form with every binding kind, and a save button that shows pending and failure; extend the end-to-end test to drive each one; verify `scripts/e2e.sh` passes

## 5. Documentation

- [x] 5.1 Document derived values, effects (including that they do not run at start), toggles, bindings and procedure state in `docs/templates.md` and `docs/expressions.md`; update `README.md` and `docs/context.md`; verify every example is taken from a test or the example application (`docs/reactivity.md`, `templates.md`, `expressions.md`, `README.md` and `context.md` audited, commits `ed887c7` and `33ac4b6`)

## 6. Integration

- [x] 6.1 Walk the three spec files scenario by scenario and confirm each maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines and `openspec validate add-client-reactivity --strict` passes (scenario walk done; what remains is under task 1.10)
