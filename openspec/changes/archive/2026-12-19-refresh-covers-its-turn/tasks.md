# Tasks

- [x] 1.1 An effect's or a handler's argument change and `Refresh()` of one turn, in either order, send one request with the new values and none after the delay; a Refresh() during a wait, a change alone, two refreshes, and a change in a later task keep their requests; a change undone during the wait sends nothing; a failed request is asked again when its values come back (`browser/test/shard.refreshTurn.test.mjs`)
- [x] 1.2 A debounced resource's change and `Refresh()` of one turn send one request (`browser/test/resource.refresh.test.mjs` "a debounced resource sends ... of one turn once")
- [x] 1.3 `docs/shardoptions.md`, `docs/resources.md`
