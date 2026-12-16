# Proposal

## Why

An application ported to the framework still keeps script code for a few
browser abilities, and met traps the framework could name: a delegated list
handler cannot read which row matched, a handler cannot tell a pen from a
mouse, a menu popover cannot anchor to its button, a line cannot be centred
inside its panel without moving the page, `Smooth` ignores reduced motion,
reactive `Style` is blocked under a strict style policy, a write to per-row
state after an awaited call lands on another row when the list shifts, and
one `ui.After` timer cannot be shared by several handlers.

## What Changes

- `e.TargetData(selector, name)`: the `data-NAME` attribute of the element
  `e.TargetMatches(selector)` matched, "" without one.
- `e.PointerType()`, `e.Button()`, `e.Buttons()` on `Event`.
- `ref.ShowPopoverAt(anchor)`: `showPopover({ source })`, unanchored where
  the browser lacks the option or the anchor is not in the page.
- `ref.ScrollToChild(i, options...)` takes `ScrollIntoView`'s options and
  scrolls only its element.
- `Smooth` is instant for a visitor who prefers reduced motion.
- `Style` applies its properties through the style object at bind too, and
  the morph writes a kept element's `style` through the style object, so a
  policy without `style-src-attr 'unsafe-inline'` does not block them.
- Generation warning: a handler that writes a signal declared inside a loop
  of the template after it waited for a call.
- `ui.AfterKeyed(key, d, fn)`: one timer per key, shared by the handlers of
  a page.
- Docs: a dropped call still ran the statements before it; a `<dialog>` is
  no fullscreen element; leaving fullscreen while a request is pending.
- `examples/carousel` shows `TargetData`, an anchored popover and a centred
  scroll inside a panel.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `expression-translation`: the new event reads, ref methods and options,
  `ui.AfterKeyed`.
- `client-reactivity`: what they do in the page; `Style` at bind; reduced
  motion.
- `browser-runtime`: the morph writes `style` through the style object.
- `templ-integration`: the warning for per-row state written after a wait.

## Impact

- Go: `rx/event.go`, `rx/elementref.go`, `ui/device.go`,
  `internal/transpile` (`call.go`, `dispatch.go`, `ref.go`, `device.go`,
  `transpile.go`), `internal/templgen` (`handlers.go`, a new `rowstate.go`).
- Browser: `browser/handlers.js`, `browser/refs.js`, `browser/device.js`,
  `browser/bind.js`, `browser/morph.js`.
- Docs: `docs/expressions.md`, `docs/refs.md`, `docs/browsercalls.md`,
  `docs/reactivity.md`, `docs/templates.md`.
