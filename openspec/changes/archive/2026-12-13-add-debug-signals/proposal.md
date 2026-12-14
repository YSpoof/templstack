# Proposal

## Why

While a page is developed, its state lives in signals that only the browser
holds; seeing their values means reading them through handlers or the
browser's debugger. A list of the page's signals and their current values,
on the page itself, shortens that loop.

## What Changes

- `@debug.Signals()` of the new package `github.com/yspoof/templstack/rx/debug`
  renders, in development mode only (`TEMPLSTACK_DEV=1`), a
  `<pre class="templstack-debug">` that the browser fills with one line per
  signal and derived value of the page: its identity, its type and its
  current value, kept up to date. Outside development mode it renders
  nothing.
- The browser code is a module of its own, `browser/debug.js`, loaded only
  when a development page carries the marker: a production page never loads
  it, and a forged marker cannot (markers need the render's token, and the
  page must announce development mode on the framework's own script).
- Values are shown as text, never as HTML.
- Protocol: the marker `data-ts-debug="TOKEN signals"`.
- Development mode is read in one place, `render.Dev`, which `ui` and
  `rx/debug` both use.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-reactivity`: the debug list.
- `browser-runtime`: the debug marker and module.
- `templ-integration`: the component and when it renders.

## Impact

`rx/debug` (new), `internal/render` (`Dev`), `ui/dev.go` (reads it),
`browser/debug.js` (new), `browser/bind.js` (the marker),
`browser/embed.go`, node and Chrome tests, `docs/`.
