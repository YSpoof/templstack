# Tasks

## 1. Package on and the shared markers

Owner: `on/on.go`, `on/triggers.go`, `on/*_test.go`, `rx/ref/forms.go`,
`internal/render/options.go`, `browser/options.js`,
`browser/testdata/markers.json`.

- [x] 1.1 `on.Flash(handler func(FlashMessage), options ...Option)`, `on.Failure(handler func(RequestFailure), options ...Option)` and the types `FlashMessage { Kind, Text string }` and `RequestFailure { Kind, Name string; Status int; Reason string }` in `on/triggers.go`, with doc comments: when each runs (after the bookkeeping and the document's listeners), no options, never through the DOM event, calls they make do not run them again. Verify: `PKGS=./on/... scripts/test.sh` passes; `rx/exported_test.go` unchanged.
- [x] 1.2 Package comment of `on` (`on/on.go`): "A handler takes nothing or one rx.Event" names the triggers' parameters too (`on.SizeChange`'s two ints, the values of `on.Flash` and `on.Failure`); comment of `TriggerRef` (`rx/ref/forms.go`) lists `flash` and `failure`. Verify: `go doc ./on` and `go doc ./rx/ref TriggerRef` read right.
- [x] 1.3 Triggers `flash` and `failure`, no option, in `internal/render/options.go` and `browser/options.js`; rows in `browser/testdata/markers.json` for `t flash`, `t failure`, `t flash/once` and `t failure/debounce:100` (refused). Verify: the `internal/render` shared-table test and `browser/test/shared.test.mjs` pass.

## 2. Translator

Owner: `internal/transpile/**` and its testdata. Needs group 1.

- [x] 2.1 An option of the translator's entry point that marks the root literal as the function of `on.Flash` or `on.Failure`; `isHandler` (`dispatch.go`) is true for it, so `Reset` and `Cancel` (`form.go`) translate there; `Dispatch` there fails with "rx.Dispatch needs the event of an element; on.Flash and on.Failure have none". Verify: `internal/transpile` tests: `Reset` and `Cancel` in a marked root pass; the same literal unmarked (an `Effect` function of `func(on.FlashMessage)`) fails with "belongs in a handler"; the `Dispatch` message; `PKGS=./internal/transpile/... scripts/test.sh` passes.
- [x] 2.2 `docs/expressions.md` (Events): the two value types and their fields, `Reset` and `Cancel` allowed, the `Dispatch` message. Verify: quoted messages match the tests.

## 3. Generator

Owner: `internal/templgen/triggers.go`, `handlers.go`, `events.go`, `value.go`, their tests and `internal/templgen/testdata/{golden,errors}/frameworkevents`. Needs groups 1 and 2.

- [x] 3.1 `Flash` and `Failure` in the trigger table with "takes no options" messages, translated with the option of 2.1 (`triggers.go`, `value.go`); in `wrapper` (`handlers.go`) a message for both inside `on.Window` or `on.Document`: they need no wrapper, spread on the element. Verify: new golden `frameworkevents` (a flash handler writing a signal and calling `signUp.Reset()`, a failure handler reading `Status` and calling a procedure, an unnamed parameter); errors `frameworkevents` (option on each, each inside both wrappers, an `rx.Event` parameter, `Dispatch` in each with its message).
  Built: the `rx.Event` parameter cases stand in `errors/frameworkeventtypes`, since a type error stops generation before the other errors are found; `errors/frameworkevents` also holds an `Effect` of `func(on.FlashMessage)` refused at `Reset`.
- [x] 3.2 Warnings in `customEventProblem` (`events.go`) for `on.Event` names starting with `templstack:` in any case: outside `on.Document` (element, `on.Window`) the event never arrives; `flash` and `error` name `on.Flash` and `on.Failure`; an unknown name lists the five; `navigate`, `leave`, `shard` under `on.Document` get none. Verify: golden `frameworkevents` holds the cases with their warnings; its generated Go for them equals what the base commit generates from the same template (compared once, by hand); no other golden tree changes (`git status`).
  Built: the `on.Event` cases stand in `golden/frameworkevents/names.templ`, whose golden was written by the base generator before this change and stayed byte-identical after it; warnings pinned in `TestWarnings` and `TestFrameworkEventWarnings`. No existing template or example uses a `templstack:` name.
- [x] 3.3 `docs/reactivity.md` (Triggers): `on.Flash`, `on.Failure`, when they run, that scripts cannot reach them, the loop rule and what it does not cover (an `Effect` woken by the handler; a shard refreshed by the handler's call; a shard whose argument the handler writes), `Dispatch` refused, kept elements; the messages quoted from `testdata/errors/frameworkevents/errors`. Verify: every quoted message matches the errors file.

## 4. Coherence

Owner: `internal/coherence/cases/event.go`. Needs groups 1 and 2.

- [x] 4.1 Cases `flashFields` (`func(f on.FlashMessage, last rx.Signal[string])` joining `Kind` and `Text`), `failureStatus` (`Status / 100` and `Format(f.Status)`), `flashAppend` (a struct built from the fields appended to a slice signal), `flashAssign` (`f.Text = "x"` then read). The harness accepts a struct beside a signal (`compositeSignalStruct`, `eventValue`); a struct of another package (`on`) is not yet covered: first check the harness builds its values, else extend it. Verify: the coherence suite passes, Go and browser alike.
  Built: a struct of package `on` needed nothing; the harness got the constructor of `rx.Signal[[]cases.Toast]` for `flashAppend`; `failureStatus` also joins `Kind`, `Name` and `Reason`.

## 5. Runtime

Owner: `browser/appEvents.js`, `browser/triggers.js`, `browser/bind.js`, `browser/procedure.js`, `browser/test/frameworkEvents.test.mjs` (new), the node tests that pin the moment of a procedure's flash and emitted events. Needs group 1.

- [x] 5.1 Registry per document in `appEvents.js`: entries added by the `flash` and `failure` triggers (`triggers.js`) and removed with their owner; `announceFlash` and `announceFailure` read the values, dispatch the DOM event as today, then call the entries registered at that moment, alive, in order, each with a fresh copy, through `withRun` and `reportFailure`. Verify in `browser/test/frameworkEvents.test.mjs`: value shapes and `Status` a BigInt; a script's own `templstack:flash` runs no handler; a replayed runtime event runs none; a script listener that mutates `e.detail` and calls `stopImmediatePropagation` changes nothing for the handler; script listeners (added before and after the trigger bound) run before every handler; a handler that changes its value does not change the next one's; a throwing handler does not stop the next; released element runs nothing; a shard rendered again three times leaves one entry.
  Built: the tests stand in `browser/test/frameworkEvents.test.mjs` (registry, values, scripts), `frameworkEvents.loop.test.mjs` (loop rule), `frameworkEvents.page.test.mjs` (forms, redirect, navigation, kept elements), helpers in `frameworkEventsFake.mjs`; the document gets a real `EventTarget` (`realEvents`) so `stopImmediatePropagation` and a kept event's dispatch behave as in a browser. Registry: `addAnnounced`, `quietOwner` in `appEvents.js`.
- [x] 5.2 Owner mark: `bind.js` gives `flash` and `failure` triggers a marked child owner; `procedure.js` passes the call's owner, and a marked owner's flash or failure skips the registry, not the DOM event. Verify in `browser/test/frameworkEvents.test.mjs`: a failure handler whose call fails runs once, `Failed()` set, script gets the event; a flash handler whose call answers with a flash runs once; an unrelated failure while it awaits runs it again; an `Effect` woken by the handler whose call fails runs the handlers again (not covered); a refresh of the handler's call whose shard request fails runs them again (not covered); each guarded test fails with the mark removed.
  Built: also a stream read and a second call after an await; removing the mark fails the four guarded tests (checked once by hand).
- [x] 5.3 A procedure's flash and emitted events move to `finally`, after the call's count, policy turn and busy mark ended, on success only, flash first (`procedure.js`). Verify in `browser/test/frameworkEvents.test.mjs`: a listener and a flash handler read not pending; a window listener of an emitted event of a `drop` procedure calls it again and the call is sent; the awaiting code resumes after both; the node tests that pinned the old moment are updated, and no other test changes.
  Built: no node test asserted the old moment; the comment and message of `flash.test.mjs` that described it are updated. Moving the flash back into `try` fails both order tests (checked once by hand).
- [x] 5.4 Kept elements across a navigation in place: a flash handler on a `Keep("class")` element runs once after the navigation; one inside `Keep()` is never registered and development mode reports it once. Verify: a test in `browser/test/frameworkEvents.test.mjs` (or beside `browser/test/navigate.keep.test.mjs`) with both.
  Built: in `frameworkEvents.page.test.mjs`, under the History driver only.
- [x] 5.5 `docs/reference.md` (Events: handlers after the listeners, the new moment of a procedure's flash and events; triggers list), `docs/server.md` (emitted events after the bookkeeping), `docs/sessions.md` (flash in place without a script). Verify: `scripts/test.sh -count=1` passes, `browser/test/embed.test.mjs` included.

## 6. Examples and end-to-end

Owner: `examples/toasts/**` (new), `examples/forms/**`, `examples/README.md`. Needs groups 3 and 5.

- [x] 6.1 `examples/toasts`: a layout holding the toast stack of `design.md` (decision 9), a page with a form that stays with a flash, a button whose procedure fails, and a form that redirects with a flash; no `<script>` other than `ui.Scripts()`. Verify: `templstack generate` writes it with no warning; `PKGS=./examples/toasts/... scripts/test.sh` passes, with a test that the page holds no other script and that a redirect's flash is in the first render.
  Built: `examples/toasts/app.templ` (layout, `Toasts`, page `Home`), `toasts.go` (the stack's functions, forms `toasts.note` and `toasts.publish`, procedure `toasts.broken` answering 503); tests `TestNoScriptOfItsOwn`, `TestRedirectFlashInFirstRender`, `TestStack`.
- [x] 6.2 `examples/toasts/toasts_e2e_test.go` with `testdata/e2eDriver.js`, which proves the scenario "Flash on a stay" (client-reactivity, no script of the page's own): a flash on a stay adds a toast; a failed call adds the generic toast; a toast goes by a click and another after its seconds. Verify: `scripts/e2e.sh -run TestToastsInTheBrowser` passes, and fails with `on.Flash` removed from the layout.
  Built: the page has no script to carry the driver, so the test server puts it in the head (`withDriver`); the driver waits as `e2eReady` of package `browser` does, which an example cannot import. The console holds one line, the click handler's reported failure, which the test pins. With `on.Flash` removed from the layout the test failed (checked once by hand).
- [x] 6.3 `examples/forms`: `flash.js` replaced by the `on.Flash` form of `design.md` (decision 10), the test server's `/flash.js` route and the script tag removed, CSS keyed on `data-kind`. Verify: `PKGS=./examples/forms/... scripts/test.sh` and `scripts/e2e.sh -run TestFormsInTheBrowser` pass with unchanged expectations.
  Built: the e2e server puts the driver in the head (`withDriver`), and the driver reads the toast a task after `templstack:flash`, since `on.Flash` runs after the listener; the expectations are unchanged. The example has no CSS: `data-kind` replaces the class `flash-KIND`. `TestDialogStays` checks the toast's markup and its trigger instead of `/flash.js`.
- [x] 6.4 Rows in `examples/README.md`; `docs/reactivity.md` links `examples/toasts`, and `examples/runtimeevents` stays the example of the events for scripts. Verify: the links resolve.

## 7. Integration

- [x] 7.1 Whole suite. Verify: `scripts/test.sh -count=1` passes; `git status` shows no changed golden output outside `frameworkevents`; `openspec validate add-framework-event-handlers --strict` passes.
  Built: `docs/reactivity.md` kept at 800 lines, the section written tight; the touched Go packages pass under `-count=2 -shuffle=on`.

## 8. Review fixes

- [x] 8.1 A shard refused as too large is announced once when it goes over the limits, again after a request fitted (`browser/runtime.js`), so a failure handler writing its argument does not feed itself; test "a shard over the limits runs the failure handlers once each time it goes over". A form's `too large` needs a submit, which no handler can make; a procedure has none.
- [x] 8.2 Docs scoped to what holds: through the DOM events a script cannot forge, replay, change or stop what a handler receives.
- [x] 8.3 `on.Flash` and `on.Failure` take a function literal only, refused with its own message (`errors/frameworkevents`).
- [x] 8.4 Whole `Keep()` of a toast stack warned against (`examples/toasts/README.md`, `docs/sessions.md`); the single polite region is stated as a choice.
- [x] 8.5 End-to-end redirect step in `TestToastsInTheBrowser`; the kept-element test runs under both drivers.

## 9. On the second round's line

- [x] 9.1 Rebased onto `on.Mount`, lasting streams and shared handler functions: the triggers `flash` and `failure` after `mount` in every table; a restarting stream's failure announcement carries the call's owner, so the loop rule holds there too.
- [x] 9.2 A shared function in a flash or failure handler: `TestSharedInValueHandlers` (Reset through it; `Dispatch` through it refused), a `push` line in `golden/frameworkevents`; the loop guard through it: "a failure handler whose shared function's call fails runs once". `on.Flash(name)` stays refused before the shared-handler path.
- [x] 9.3 A restarting stream: one failure handler run per run of failures, none for a quiet restart (`browser/test/frameworkEvents.stream.test.mjs`).
- [x] 9.4 `docs/reactivity.md` was over 800 lines on the integration line: its Triggers section, `on.Mount` and the flash and failure handlers with it, moved to `docs/triggers.md`; links updated.

