## 1. A shard's answer waits for a held pointer

Chrome cases are in `browser/e2e` `shardpress_e2e_test.go`, which pages run no
script that holds anything.

- [x] 1.1 A taller answer and one without the pressed button wait, and the click runs its handler once; a release outside applies the answer too (`TestShardAnswerWaitsForAPressInTheBrowser`: `moved`, `gone`, `released outside`; Node `runtime.shardhold.press.test.mjs`, "the answer waits, pending, for the release of a press inside the shard, and comes after its click")
- [x] 1.2 A press never released holds the answer for the limit (`TestShardAnswerOfAPressNeverReleasedInTheBrowser`; Node "a press never let go holds an answer for 5 seconds")
- [x] 1.3 A dragged range keeps updating its shard (`TestRangeDraggedInItsShardInTheBrowser`)
- [x] 1.4 A prevented click on a bound checkbox keeps its state (`TestPressRefusedOverAnAnswerInTheBrowser`)
- [x] 1.5 A touch tap over a live frame: the click first, then one request more (`TestTouchTapOverALiveFrameInTheBrowser`)
- [x] 1.6 Nested shards and presses elsewhere (Node "a press in an inner shard holds the answer of the shard around it", "a press outside the shard holds nothing", "a press in the shard around it holds nothing")
- [x] 1.7 The limits shared with listeners and later presses (Node "a press holds no answer 10 seconds after it began", "a press begun while the answer waits is waited for too, within the same 5 seconds", "a listener's hold and a press share the 5 seconds, and each is waited for")
- [x] 1.8 What does not wait and what is dropped (Node "a pressed element that left the page holds nothing", "a click that writes the argument drops the held answer for its own", "an answer equal to the last, and one of an instance that left the page, wait for nothing")
- [x] 1.9 What starts and ends a press, and its limits (Node `press.test.mjs`, the whole file)
- [x] 1.10 Other buttons and Ctrl hold nothing in Chrome, and a script's hold still works (`browser/e2e` `TestShardHoldInTheBrowser`, unchanged)
- [x] 1.11 A script's click does not end the wait for a finger's (Node `press.test.mjs`, "a script's click while a finger's is waited for does not end the wait")

## 2. The render after a write of a render key

Node cases of `urlState.renderWriteHeld.test.mjs`, run as `history` and `api`.

- [x] 2.1 Another field's change does not end the wait ("another field's change does not end the wait for a pointer")
- [x] 2.2 The render comes after the click of the release ("the answer comes after the click of the release, not in a microtask of it")
- [x] 2.3 A wait leaves no listener behind (`urlState.renderWriteListeners.test.mjs`, "what a render waited for leaves no listener behind")

## 3. Docs

- [x] 3.1 `docs/reference.md`, `docs/shardstate.md`, `examples/runtime_events` (`README.md`, `events.js`): no test, read against the code
