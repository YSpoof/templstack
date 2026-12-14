# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`.

## 1. Rules, package on and the server form

- [x] 1.1 Add `render.ValidTrigger`, the key `triggers` and the kind `t` of `browser/testdata/markers.json`; verify with the shared-table tests on both sides
- [x] 1.2 Add `on.Visible`, `on.SizeChange`, `on.Interval` and `ref.TriggerRef`; verify with `on/on_test.go` and an `rx/ref` test of the exact marker bytes

## 2. Generator and translator

- [x] 2.1 Rewrite the triggers, refusing a wrapper, options a trigger does not take and an interval out of range; verify with `testdata/golden/triggers` and `testdata/errors/triggers`
- [x] 2.2 Verify a `func(int, int)` handler with a translator case and a coherence case

## 3. Runtime

- [x] 3.1 Add `browser/triggers.js` and bind kind `t`; verify with node tests with fake observers and fake timers (`browser/runtime.triggers.test.mjs`): visible with and without once, size with the first observation and a debounce, interval paused while hidden and not overlapping, disposal, forged and malformed markers
- [x] 3.2 Verify in headless Chrome: visible on scroll, interval pausing while hidden (`browser/triggers_e2e_test.go`)

## 4. Documentation

- [x] 4.1 Add "Triggers" to `docs/reactivity.md` and `docs/templates.md`, the names to `docs/reference.md`

## 5. Integration

- [x] 5.1 Run `scripts/test.sh -count=1` and `scripts/e2e.sh`; verify both pass

## 6. Example

- [x] 6.1 Add `/triggers` to `examples/hello` (a clock with `on.Interval`, a resizable box with `on.SizeChange`, a line seen once with `on.Visible`), linked from the home page; verify with `TestHandlerAndTriggerPages` and the real-time Chrome test `TestTriggersInTheBrowser`
