# Proposal

## Why

Pages react in the browser, but nothing can reach the server after the first
render: no data can be saved and no markup can be rendered again from new
data. The framework's model, taken from Topcoat, has two tools for this and
no separate API layer: procedures and shards.

## What Changes

- Procedures: a Go function on the server that an event handler calls like a
  function. `var addTodo = ui.NewProc1("todos.add", func(cx *ui.Cx, text
  string) int { ... })`, used in a handler as `addTodo.Call(draft.Get())`.
  The browser sends the arguments, the server runs the function, the result
  comes back as a value of the reactive vocabulary.
- Shards: a templ component that the server renders again when a signal it
  was given changes. `var results = ui.NewShard1("hello.results", Results)`
  in Go, with `templ Results(query Signal[string])`, placed in a template
  with `@results.Component(query)`. The browser replaces the shard's content
  with the new HTML; state inside the shard keeps its values.
- Reactive expressions: a handler may call a procedure. A handler that does
  becomes asynchronous in the browser.
- Browser runtime: bindings get an owner, so a replaced part of the page
  releases what it had bound; shards and procedures use `fetch`.
- Signal identities become scoped, so signals created inside a shard get the
  same identity on every render of that shard.
- One endpoint handler for both, under `/_templstack/`, served by the handler that
  already serves the browser files.

Not in this change: reruns of a whole page, tracked signal reads, morphing
(a shard's content is replaced), streaming, error values from procedures.
Procedures take and return structs and slices through the typed values of
the change `add-composite-values`.

## Capabilities

### New Capabilities

- `procedures`: server functions callable from event handlers.
- `shards`: markup rendered again on the server when its signals change.

### Modified Capabilities

- `reactive-expressions`: procedure calls in handlers.
- `browser-runtime`: ownership of bindings.
- `page-rendering`: scoped signal identities.

## Impact

- Code: `ui` (procedures, shards, scopes, endpoint), `browser/runtime.js`,
  `internal/transpile`, the example.
- Public API: `ui.NewProc0`..`ui.NewProc3`, `ui.NewShard0`..`ui.NewShard3`
  with `Component(args...)`.
- Security: procedure arguments, shard arguments and signal values arrive
  from the browser and are user input. Requests must carry a header that a
  plain cross-site form cannot send.
