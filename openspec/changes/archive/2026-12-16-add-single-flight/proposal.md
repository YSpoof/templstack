# Proposal

## Why

A procedure or a form that changes data names the shards it made stale with
`cx.Refresh`; its answer carries their names, and the browser then sends one
shard request per instance on the page. Every mutation that refreshes a list
costs two round trips: the call, then the render. Next.js server actions,
SvelteKit form actions and Nuxt's refresh helpers answer a mutation with the
fresh data in the same response.

## What Changes

- `ui.Refreshes(shards...)`, an option of `NewProc0` to `NewProc3` and of
  `NewForm`, declares the shards whose render a mutation's answer may carry.
  The function still decides: only a declared shard it names with
  `cx.Refresh` comes back rendered.
- The browser sends a declared shard's instances with the call (a JSON body
  `{"args": [...], "shards": [...]}`) or the submission in place (one
  reserved pair `_shards`); the answer carries each rendered instance in a
  JSON envelope, and the instance shows it exactly as it shows its own
  answer. Without anything inline every body and answer stays as today.
- The server renders inline only when the shard's whole middleware chain ran
  for the mutation's request (the page placement rule) and refuses
  undeclared names, more than 16 instances and repeated instances with 400
  before the function runs. Any render failure leaves that instance out:
  the browser asks for it with its own request, as today.
- `ProcOption` (new) and `FormOption` (now an interface) type the options.
- Test helpers: `Client.Showing(placements...)` sends instances with the
  next call or submission in place; `Answer.Rendered(p)` reads an inline
  render.

## Capabilities

### New Capabilities

- `single-flight`: declaring the shards a mutation refreshes, the request
  and answer forms that carry them, the server's checks and rendering, the
  browser's handling, and the test helpers.

### Modified Capabilities

## Impact

- `ui`: `Refreshes`, `RefreshOption`, `ProcOption`, `FormOption` interface;
  call and form endpoints; shard answer split into a value.
- `internal/render`: payload entry of a procedure, form marker hook,
  `_shards` taken out of form values. `rx/ref`: form marker.
- Browser runtime: `shardRefresh.js` (rides and settling), `runtime.js`
  (`ride`), `shardTiming.js`, `procedure.js`, `form.js`, `policy.js`.
- `ui/uitest`, `ui/internal/link`. Docs, `examples/refresh`,
  `examples/forms`.
