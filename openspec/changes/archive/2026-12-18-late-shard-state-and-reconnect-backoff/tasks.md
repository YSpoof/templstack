# Tasks

- [x] 1.1 A `Pending()` bound after its island's load started shows busy, then idle when the loads end, with two placements of one shard (`browser` `blockIsland.lateState.test.mjs`: `a Pending() bound after its island's load started shows busy, then idle when the loads end`)
- [x] 1.2 On a server page, a `Pending()` after a deferred shard shows busy while it loads (`browser` `blockIsland.lateState.test.mjs`: `on a server page, a Pending() after a deferred shard shows busy while it loads`)
- [x] 1.3 A block that opens after the island loaded shows idle; a refresh then turns it busy and back (`browser` `blockIsland.lateState.test.mjs`: `a block that opens after the island loaded shows idle; a refresh then turns it busy and back`)
- [x] 1.4 A block that opens after a failed load shows `Failed()` and idle (`browser` `blockIsland.lateState.test.mjs`: `a block that opens after a failed load shows Failed() and idle`)
- [x] 1.5 A block that opens after a refresh started shows busy, then idle when it ends (`browser` `blockIsland.lateState.test.mjs`: `a block that opens after a refresh started shows busy, then idle when it ends`)
- [x] 2.1 The first `["reconnect"]` connects at once and consecutive ones wait doubling to the bound (`browser` `live.reconnectLoop.test.mjs`: `consecutive reconnect frames wait doubling to the bound, the first at once`)
- [x] 2.2 A faulty server's reconnect frames after each open frame do not make a connection per round trip (`browser` `live.reconnectLoop.test.mjs`: `reconnect frames right after each open do not make a connection per round trip`)
- [x] 2.3 A frame after the open one makes the next reconnect immediate again (`browser` `live.reconnectLoop.test.mjs`: `a frame after the open one makes the next reconnect frame immediate again`)
