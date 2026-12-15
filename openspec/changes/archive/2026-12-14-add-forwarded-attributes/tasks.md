# Tasks

## 1. Runtime

- [x] 1.1 `rx.Join` in package rx, the name in rx/exported_test.go; tests: order, nil part, two refs panic naming both (`scripts/test.sh` with `PKGS=./rx/...`)
- [x] 1.2 Render tests in internal/templgen/pagetest (generated templates needed): the marker a component writes equals the direct spread's; caller and component handlers on one element both written, in spread order; a never-spread parameter renders; a signal of another render still fails

## 2. Generator

- [x] 2.1 Placement: a forwarded check beside `r.spread` in rewrite.go, used by handlers.go, triggers.go and refs.go; messages name the new place
- [x] 2.2 Golden `forwarded`: a handler, a wrapped handler, a trigger, a ref and a `Join` as component arguments, a component of another package, a component passing its parameter on; existing goldens unchanged
- [x] 2.3 Error cases `forwarded`: a variable, a `Join` in a variable, a `Join` inside a `Join`, a function that is no component, `Bind`, `Class`, `ConfirmLeave`, `Keep` as arguments, each with its message

## 3. Example, docs, end to end

- [x] 3.1 examples/components: `Button` and `Dialog` components; regenerated; README and examples/README.md updated; Go test of the markers
- [x] 3.2 Chrome test in examples/components: forwarded `on.Click` changes the caller's signal; the caller's ref opens the `Dialog`; closing runs the caller's `on.Close` (`scripts/e2e.sh -run TestForwarded`)
- [x] 3.3 docs/templates.md: the new rule, the example, what stays refused and why, the render-time behaviours; docs/reference.md name list
- [x] 3.4 `openspec validate --all --strict` and `scripts/test.sh -count=1` pass

## 4. Review fixes

- [x] 4.1 A handler's or trigger's marker, and `Join`'s list, built when the spread renders: a never-spread forwarded handler writes no signal table entry (pagetest `TestForwardedNotSpread`); the capture check stays at the call
- [x] 4.2 Generator warning on an element that spreads a ref's `Attr()` next to a spread that is no marker call (golden `ownref`, `TestWarnings`)
