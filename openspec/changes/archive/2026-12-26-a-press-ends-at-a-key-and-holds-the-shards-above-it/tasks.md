## 1. A press also ends at a key and at a move without a button

- [x] 1.1 Answers after a press without a release, ended by a key or a move; a scrollbar let go (`browser/e2e` `TestShardAnswerAfterAPressWithoutAReleaseInTheBrowser`)
- [x] 1.2 A modifier keeps the click (`browser/e2e` `TestShiftClickOverAnAnswerInTheBrowser`)
- [x] 1.3 What ends and what leaves a press (Node `press.test.mjs`, "the key Tab ends a press, after the timers its handlers set" (also `CapsLock`, `Process`), "the repeat of a key held down leaves the press", "... alone leaves the press", "a move of the pressed pointer without a button ends the press at once: its release was not told", "a move with the button down leaves the press", "a move of another pointer leaves the press", "a key or a move while a finger's click is waited for does not end the wait")

## 2. An answer of a shard above the press waits

- [x] 2.1 A shard above waits and the click is kept (`browser/e2e` `TestShardAnswerWaitsForAPressInTheBrowser`, case `in a shard above`)
- [x] 2.2 A shard below does not wait (`browser/e2e` `TestShardAnswerBelowAPressInTheBrowser`)
- [x] 2.3 Contains, precedes, follows, and the order of answers (Node `press.test.mjs`, "a part without an end holds what it contains and what comes after its start, not what comes before", "the answers of a shard above the press and of its own come after it, as they came; a shard below waits for nothing")
- [x] 2.4 The shard hold's other cases still pass with the new range (Node `runtime.shardhold.press.test.mjs`, `runtime.shardhold.test.mjs`)

- [x] 2.5 A press after a shard holds its answer; one before it does not (Node "a press after the shard, which its answer would move, holds the answer", "a press before the shard holds nothing", "a press in the shard around it, before it, holds nothing")
- [x] 2.6 A tap over a live frame: one request more (`browser/e2e` `TestTouchTapOverALiveFrameInTheBrowser`)
- [x] 2.7 A headed Chrome's select closed by a key (`browser/e2e` `TestSelectClosedByAKeyInAHeadedBrowser`, run with `TEMPLSTACK_HEADED=1`)

## 3. Docs

- [x] 3.1 `docs/reference.md`, `docs/shardstate.md`, `examples/runtime_events/README.md`: no test, read against the code
