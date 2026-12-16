# Design

The accepted design and build handover is `.templstack/design-single-flight.md`
of the work tree that built this change (not committed); this file keeps its
decisions.

## Decisions

1. One option, `ui.Refreshes(shards ...ui.Shard)`, of type `RefreshOption`,
   accepted by `NewProc0..3` (`...ProcOption`, which `CallPolicy` also
   implements) and `NewForm` (`...FormOption`, now an interface). Streams
   take `StreamOption`, so the compiler refuses it there.
2. The function decides: only a declared shard named with `cx.Refresh`
   renders inline. `cx.Refresh` of an undeclared shard works as before.
3. Inline only when `checkPlacement` admits the shard for the request the
   mutation's chain handed on; else the shard stays in
   `X-Templstack-Refresh` and the browser asks for it, behind its own
   middleware. A warning is logged once per (procedure or form, shard).
   No second chain ever runs inside a handler.
4. Every render failure leaves the instance out; the follow-up request
   gives the real outcome. The mutation stands.
5. Wire: a JSON envelope only when something is inline. Call body
   `{"args": ARGS, "shards": RIDERS}`, answer `{"result": RESULT, "shards":
   ENTRIES}`; a form carries RIDERS as the pair `_shards` and a stay with
   entries is 200 `application/json` `{"shards": ENTRIES}`.
6. Browser: each instance's ride goes through the instance's own `send`
   with a fetch override that resolves to the inline answer, so events,
   holds, transitions, morph, digest, state and supersession are reused.
7. Declared shards that refer to the declaring procedure (assigned in
   `init`) are passed by address, `ui.Refreshes(&list)`; names are read once
   at first use (`sync.OnceValue`), non-pointer shards at declaration.

## Wire limits

`maxRiders` 16 per mutation (`browser/testdata/shards.json`). The call body
stays under 1 MiB; a form's `_shards` counts toward its own limits and the
runtime sends the body without it when it would not fit.

## Risks

- A nested and a parent shard both declared both render; the nested render
  is wasted. Accepted.
- A request an instance starts during the call supersedes its ride; that
  instance is refreshed once more after the answer.
