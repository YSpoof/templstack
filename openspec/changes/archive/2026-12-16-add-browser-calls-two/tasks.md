# Tasks

## 1. Pointer position

- [x] 1.1 Transpile case for the four pointer methods, also in a window handler (test fails first)
- [x] 1.2 `rx.Event` methods, `eventMethods`, the event view's lazy pointer read; Node test (rounded, read once, 0 for a keyboard event)
- [x] 1.3 Docs: docs/expressions.md events table

## 2. NotEditable

- [x] 2.1 `on.NotEditable`, `notEditable` in the option order of both sides, markers.json cases; generator golden or error case (tests fail first)
- [x] 2.2 The filter in browser/handlers.js; Node tests (text input, checkbox, textarea, select, contenteditable, a shadowed member, composedPath)
- [x] 2.3 Docs: docs/expressions.md or docs/reactivity.md handler options

## 3. ScrollIntoView options

- [x] 3.1 `rx.ScrollOption` and its variables; transpile cases and refusals (tests fail first)
- [x] 3.2 The ref method with block and behavior; Node test of the arguments
- [x] 3.3 Docs: docs/refs.md

## 4. Fullscreen

- [x] 4.1 `RequestFullscreen` ref method, a rejected promise of a ref method handled; Node test with a rejecting fake
- [x] 4.2 `ui.ExitFullscreen`, transpile case and refusal, `$.exitFullscreen` with Node tests (no fullscreen, rejecting)
- [x] 4.3 Docs: docs/refs.md, docs/browsercalls.md (the state kept with `on.FullscreenChange`)

## 5. Dispatch from an Effect

- [x] 5.1 Transpile cases: Effect function and `on.SizeChange` handler; reactive value still refused (tests fail first)
- [x] 5.2 The run's target in browser/effectMarker.js and browser/triggers.js; Node tests (dispatch from the effect's element, the loop case)
- [x] 5.3 Docs: docs/reactivity.md, rx/dispatch.go

## 6. Example and docs only

- [x] 6.1 examples/carousel: context menu at the pointer, centred smooth scroll, fullscreen button, window space shortcut with `on.NotEditable`; README, server test, Chrome test
- [x] 6.2 docs/reactivity.md: an Effect does not run at start; docs/middleware.md: a plain redirect is the navigation's answer

## 7. TargetMatches

- [x] 7.1 Transpile case and refusals (variable, empty) (tests fail first)
- [x] 7.2 `rx.Event.TargetMatches`, the event view's `targetMatches` with the origin node read at the event; Node tests (inside, the element itself, a text node, window handler, invalid selector, shadowed members)
- [x] 7.3 Docs: docs/expressions.md

## 8. ui.BackOr

- [x] 8.1 Transpile cases and refusals (tests fail first)
- [x] 8.2 `$.backOr` and `canGoBack` of the three navigations; Node tests
- [x] 8.3 Docs: docs/navigation.md or docs/expressions.md

## 9. templstack:ready

- [x] 9.1 Node test, then the dispatch next to the attribute; docs/files.md; the event list of docs/reference.md (hot file)

## 10. A Dispatch detail over the limit

- [x] 10.1 Find what is reported today; Node test of a long non-ASCII detail

## 11. Docs

- [x] 11.1 docs/reactivity.md slider over a stream; docs/templates.md range clamp; docs/refs.md dialog with confirm, cancel and Escape

## 12. Wrap-up

- [x] 12.1 Hot-file edits in `.templstack/hotfile-edits.md`; `openspec validate --all --strict`; whole repository tests; browser tests of the touched parts
