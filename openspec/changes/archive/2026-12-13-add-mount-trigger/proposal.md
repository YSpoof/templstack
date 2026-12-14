# Proposal

## Why

A shard rendered again binds every element its morph keeps anew, so a
trigger meant to run once for an element, such as `on.Visible(..., on.Once)`
moving focus to a new row's heading, runs again after each render and takes
focus back. An `Effect` does not run when content binds. Templates need a
trigger that runs once per element.

## What Changes

- `on.Mount(func() { ... })`, a trigger spread on an element like the
  others, with the marker name `mount` and no options: each option is
  refused at generation, as are `on.Window` and `on.Document` around it and
  a function with an event parameter.
- The runtime runs it once per element and mount handler, in a microtask
  after the binding pass that first binds the element; a pass that binds a
  kept element anew (a shard's morph) does not run it again, a new element
  does. An element released or removed before the run does not run it.
- `on.Visible`, `on.SizeChange`, `on.Interval`, `on.Leave` and `on.Once`
  keep their behavior; the docs say that a once-trigger runs again on a kept
  element after a shard renders again.
- `examples/triggers` gains a field that takes focus with `on.Mount`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `templ-integration`: the triggers of package `on` include `on.Mount`,
  which takes no options.
- `client-reactivity`: a mount handler runs once per element in the browser.
- `browser-runtime`: the `mount` trigger marker, its timing and how a kept
  element is told from a new one.

## Impact

`on/triggers.go`, `internal/templgen/triggers.go`, `internal/render/options.go`,
`rx/ref/forms.go`, `browser/triggers.js`, `browser/options.js`, the shared
marker table `browser/testdata/markers.json`, generator test data, node and
end-to-end tests, `docs/` and `examples/triggers`. No new dependency.
