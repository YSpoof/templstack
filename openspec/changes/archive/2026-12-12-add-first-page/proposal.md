# Proposal

## Status

The change `use-templ` replaced the project's own template language with
templ before this change was archived. The parts of "What Changes" about
`.templstack` files, markup syntax, the generator and `ui.View` are history; the
specifications of this change describe pages on templ. The capabilities
`template-language` and `code-generation` were withdrawn.

## Why

The expression translator proves that one Go expression can run on both sides.
Nothing uses it yet: there is no way to write a page. This change adds the
shortest path from a template file to a working interactive page in a browser,
so the framework can be tried for real.

## What Changes

- Template files (`.templstack`): ordinary Go source in which a markup expression
  may stand wherever a Go expression may. A component is a normal Go function
  that returns `ui.View`.
- Markup: elements, bare text, `{expr}` for a server value, `$(expr)` for a
  reactive expression, `{if ...}` and `{for ...}` blocks, attributes as
  `name="text"`, `name={expr}` and `name=$(expr)`. An `on<event>=$(func...)`
  attribute is an event handler. A component is used by calling it:
  `{Card(cx, "Title", <p>body</p>)}`.
- Generator: command `templstack generate` writes `name_templstack.go` beside each
  `name.templstack`. The output is committed, so building an app needs only
  `go build`. Errors point into the template file.
- Server rendering in package `ui`: a render context `*ui.Cx`, `ui.View`,
  escaping by context, an HTTP handler for a page and one for the framework's
  browser files.
- **BREAKING**: `ui.NewSignal(initial)` becomes `ui.NewSignal(cx, initial)`.
  A signal belongs to one render and gets its identity from it.
- Browser runtime: finds the bindings in the server HTML, creates the signals
  with their initial values, and updates text and attributes when a signal
  changes. Plain JavaScript modules, no build step, no dependencies.
- Reactive expressions gain two things a page needs: a text form for each
  value that is identical on both sides, and `ui.Event` for handlers that
  read an input's value.
- An example application inside the repository, used as the end-to-end test.

Not in this change: routing, layouts, shards, procedures, client-side
navigation, streaming, a watch mode for the generator, editor support, a tag
syntax for components with named properties, and the floating-point
multiply-add rewrite recorded in `docs/context.md`.

## Capabilities

### New Capabilities

The capabilities `template-language` and `code-generation` were part of this
change; they were superseded by the change `use-templ` before archiving and
withdrawn from it.

- `page-rendering`: rendering a view to HTML on the server, escaping, the
  form in which bindings and signals are written into the HTML, and the HTTP
  handlers.
- `browser-runtime`: signals and bindings in the browser.

### Modified Capabilities

- `reactive-expressions`: adds the text form of values and the event
  parameter of handlers.

## Impact

- Code: new `internal/template`, `internal/generate`, `cmd/templstack`,
  `examples/hello`, `browser/runtime.js`; larger `ui`; changes in
  `internal/transpile`, `internal/coherence`, `internal/gosrc`,
  `browser/expr.js`.
- Public API: `ui` grows (`Cx`, `View`, `Writer`, `Page`, `Assets`,
  `Scripts`, `Text`, `Event`); `NewSignal` changes its parameters.
- Dependencies: none added. The end-to-end test needs Google Chrome.
