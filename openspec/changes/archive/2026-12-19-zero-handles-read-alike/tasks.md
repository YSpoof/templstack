# Tasks

- [x] 1.1 A binding over a zero shard, a zero form, a zero procedure and a zero resource beside a set procedure binds, reads false, follows the set procedure and logs nothing (`browser` `wire.zeroHandles.test.mjs`)
- [x] 1.2 Each state read of each kind of zero handle reads what the server renders (`browser` `wire.zeroHandles.test.mjs`; `ui` `TestZeroHandleStateReads`)
- [x] 1.3 Acting on a zero handle throws, naming the method and the handle; a zero form's `Reset` and `Cancel` do nothing; `""` stays refused (`browser` `wire.zeroHandles.test.mjs`, `runtime.policy.test.mjs`; `ui` `TestZeroHandleActsOnTheServer`)
- [x] 1.4 The server writes every zero handle `null`, inline and in a render that keeps a signal table, where a zero form adds no entry (`ui` `TestZeroHandlePayload`; `internal/render` `TestResourcePayload`)
- [x] 2.1 A shared component with an options struct whose shard and resource are unset renders on the server with `null` in its marker, and a block placing a component with set and zero handles renders in the browser byte for byte as on the server (`internal/coherence/blocks` `TestZeroHandleBlocksCoherence`)
- [x] 3.1 The docs give both shapes of an optional pending state, with their costs (`docs/templates.md`)
