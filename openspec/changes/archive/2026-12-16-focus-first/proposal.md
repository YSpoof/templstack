# Proposal

## Why

An application that moved its context menus into templates kept a little
script: focusing the first visible item of a menu after it opens, which a
ref cannot name, as which item is first depends on a reactive `hidden`.
It also met traps worth naming: `toggle` arrives late, so a click handler
reads stale popover state; a `Style` empty at render reports no violation
under a strict style policy; the keyboard's context menu is one more
`contextmenu` event.

## What Changes

- `ref.FocusFirst(selector)` and `ref.FocusLast(selector)`: focus the first
  or last element inside the ref's element that matches a constant selector
  and can take the focus now.
- `e.Open()` in an `on.BeforeToggle` handler is the state the element goes
  to; documented as the way to track popover state for a click.
- Docs: a menu that takes the focus, with what still needs a script; a
  `Style` empty at render under a strict policy; the keyboard's context menu.
- Tests: a Chrome case for each of the last three.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `expression-translation`: translating FocusFirst and FocusLast.
- `client-reactivity`: what they do in the page; `e.Open()` on
  `beforetoggle`; `Style` empty at render.

## Impact

- Go: `rx/elementref.go`, `rx/event.go`, `internal/transpile` (`ref.go`,
  `dispatch.go`).
- Browser: `browser/refs.js`.
- Docs: `docs/refs.md`, `docs/expressions.md`, `docs/reactivity.md`.
