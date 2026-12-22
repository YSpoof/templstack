# Tasks

## 1. Arrival and leaving

- [x] 1.1 A page whose only shard is plain opens no connection (`browser/test/live.arrives.test.mjs`: `a page whose only shard is a plain one opens no live connection`)
- [x] 1.2 An answer that brings a live shard opens the connection once, listing it (`live.arrives.test.mjs`: `an answer that brings a live shard opens the connection once, listing it`)
- [x] 1.3 The next answer without it closes the connection and leaves nothing pending (`live.arrives.test.mjs`: `the next answer without the live shard closes the connection and leaves nothing pending`)
- [x] 1.4 An answer that brings it again opens a connection again, once (`live.arrives.test.mjs`: `an answer that brings it again opens a connection again, once`)
- [x] 1.5 With another live shard on the page the arrival and the leaving are names updates (`live.arrives.test.mjs`: `with another live shard on the page the arrival and the leaving are names updates`)
- [x] 1.6 A frame of the arrived shard asks again and one after it left is ignored (`live.arrives.test.mjs`: `a frame of the arrived shard asks again; a frame after it left is ignored`)
- [x] 1.7 A live shard that renders nothing holds the connection (`live.arrives.test.mjs`: `a live shard with empty content holds the connection open`)

## 2. Docs

- [x] 2.1 `docs/liveshards.md` (after "Names changed in place") says the same: no test, read against the code
- [x] 2.2 The sentence that the connection closes only when no server event is heard and no restarting stream runs is the existing requirement "Live names of a page" and `liveConnection.js` `decide`: no scenario of this change tests it
