## 1. A row bound anew does not stop its Effect's run

Every Node test named is in `browser/test/runtime.rowEffectAwait.test.mjs`
and runs for a row the server rendered and one the block rendered.

- [x] 1.1 A function awaiting a procedure runs to its end, nothing sent again ("a function awaiting a call as its row is bound anew runs to its end, and nothing is called again")
- [x] 1.2 The call owed to the new binding starts after the old one ended ("a signal changed after the row was bound anew calls once, after the call under way, and its result stays")
- [x] 1.3 Bound anew again during the same run and its next call ("a function whose row is bound anew twice during one call, and once during its next, ends once")
- [x] 1.4 A clipboard write awaited goes on ("a function awaiting ui.CopyText goes on as its row is bound anew")
- [x] 1.5 The slowdown of own changes goes on across the bindings ("an Effect that changes its signal after a call, its row bound anew during each, is slowed")

## 2. A row or page gone still stops it

- [x] 2.1 A row removed, bound anew before or not ("a function awaiting a call stops there when its row is removed", "... is removed, bound anew before")
- [x] 2.2 A page left, bound anew before or not ("a function awaiting a call stops there when its row leaves with its page", "... leaves with its page, bound anew before")
- [x] 2.3 A row removed during a clipboard write ("a function awaiting ui.CopyText stops as its row is removed")

## 3. Timers and streams follow the row

- [x] 3.1 A timer reached after the awaited call runs ("ui.After reached after the call runs in a row bound anew during it", the same of ui.AfterKeyed)
- [x] 3.2 A pending timer runs once, and not once its row is gone ("a pending ui.After runs once though its row is bound anew twice, and not once the row is gone", the same of ui.AfterKeyed)
- [x] 3.3 The same site or key replaces across a re-bind ("a call of the row bound anew restarts a pending ui.After of the one before", the same of ui.AfterKeyed; "two Effects of a row share the key of ui.AfterKeyed, also after the row was bound anew")
- [x] 3.4 A stream goes on with one request ("a stream read reached after a call as the row is bound anew goes on, with one request", "a stream read under way ...")
- [x] 3.5 A row removed or a page left aborts it ("a stream read of a row removed, bound anew before, is aborted and stops the function", "... released with its page ...")
- [x] 3.6 A shard around the list rendered again stops the function ("a function awaiting a call stops there when the shard around its list is rendered again")
- [x] 3.7 A keyed row of a block rendered whole goes on ("a function awaiting a call as its row is bound anew, its block rendered whole, runs to its end, and nothing is called again")
- [x] 3.8 A call owed during an open stream waits for its end ("a signal changed while a stream is open calls once, after its end, with the row bound anew")

## 4. Elsewhere in a block it stops

- [x] 4.1 A row without a key, or whose key repeats ("a function awaiting a call stops there when a row without a key is bound anew", "... a row without a key that stays in its place ...", "... a row without a key, in a block rendered whole, ...", "... a row whose list repeats a key ...")
- [x] 4.2 A panel closed: timers ("a pending timer of a panel's Effect does not fire once another panel shows")
- [x] 4.3 A panel closed: call and stream ("a panel's Effect stops at its await once another panel shows, whose own is not held back by its stream")
- [x] 4.4 Known limit, two branches with one component in a keyed row ("known limit: in one keyed row, a branch with the same component goes on for the one that replaces it")
- [x] 4.5 A function still running dispatches from where its element was (`browser/test/dispatch.replaced.test.mjs`, "an Effect whose element was replaced during the await dispatches from its old parent", which swaps the DOM by hand)

## 5. Docs

- [x] 5.1 `docs/reactivity.md`, `docs/browsercalls.md`: no test, read against the code
