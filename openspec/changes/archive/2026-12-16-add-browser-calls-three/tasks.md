# Tasks

## 1. TargetData

- [x] 1.1 Transpile case and refusals (tests fail first)
- [x] 1.2 `rx.Event.TargetData`, the event view's `targetData` sharing the walk of `targetMatches`; Node tests
- [x] 1.3 Chrome case; docs/expressions.md

## 2. Pointer facts

- [x] 2.1 Transpile case (fails first); `PointerType`, `Button`, `Buttons`; Node test
- [x] 2.2 Docs with the long press pattern, tested as a transpile case

## 3. Anchored popover

- [x] 3.1 Transpile case (fails first); `ShowPopoverAt`; Node tests (anchored, no anchor element, TypeError fallback)
- [x] 3.2 Chrome case; docs/refs.md

## 4. ScrollToChild options

- [x] 4.1 Transpile cases and refusals (fail first); runtime alignment; Node tests
- [x] 4.2 Chrome case: panel scrolls, page does not, child centred; docs

## 5. Reduced motion

- [x] 5.1 Node tests (fail first); `Smooth` reads the media query; Chrome case; docs

## 6. Style under a strict policy

- [x] 6.1 Node tests (fail first): write at bind, cssText restore, morph through cssText
- [x] 6.2 Chrome case under `style-src 'self'`; docs/reactivity.md

## 7. Warning for per-row state

- [x] 7.1 Transpile report of late writes; generator warning with golden cases (fail first); docs

## 8. Keyed timer

- [x] 8.1 Transpile case and refusals, `ui.AfterKeyed`, `$.afterKeyed`; Node tests; docs

## 9. Docs and example

- [x] 9.1 Docs only: dropped call order, dialog fullscreen, exit while pending
- [x] 9.2 examples/carousel: TargetData, anchored popover, centred panel scroll; README, tests
