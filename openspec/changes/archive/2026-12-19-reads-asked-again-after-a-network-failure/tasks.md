# Tasks

- [x] 1.1 A shard request that fails without an answer is sent again after 100 ms with the same body; `Pending()` stays true and nothing is reported (`browser` `networkChange.shard.test.mjs`)
- [x] 1.2 After the five retries (100, 200, 400, 800, 1600 ms) the failure is as before: `network`, one console line, one `templstack:error`, nothing more sent (`browser` `networkChange.shard.test.mjs`)
- [x] 1.3 A release or a newer request drops a waiting retry, and an aborted request is not sent again (`browser` `networkChange.shard.test.mjs`)
- [x] 1.4 An answer of 500, 404 or 412 is not sent again (`browser` `networkChange.shard.test.mjs`)
- [x] 1.5 A deferred or lazy shard's first load is sent again; a poll is sent again and the polls keep their interval (`browser` `networkChange.shard.test.mjs`)
- [x] 2.1 A resource read, and a batch of sets, that fails without an answer is sent again as one request; a refresh drops the retry; after the retries it fails as before (`browser` `networkChange.reads.test.mjs`)
- [x] 3.1 A live refresh that fails without an answer is healed by its retry with the connection untouched; after the retries a failed live shard asks again on `online`, once (`browser` `networkChange.live.test.mjs`)
- [x] 4.1 A procedure call and a form post that fail without an answer are not sent again (`browser` `networkChange.reads.test.mjs`)
- [x] 5.1 A keepalive leave call that fails is sent once; a call of 70 KiB, and the second of two of 40 KiB, go without keepalive and once; an ordinary call that fails is sent once (`browser` `navigate.leaveKeepalive.test.mjs`)
- [x] 5.2 A leave call over 64 KiB is sent without keepalive and not again (`browser` `navigate.leave.more.test.mjs`)
- [x] 6.1 The docs describe the retries and the one-send rule (`docs/server.md`, `docs/shards.md`, `docs/resources.md`, `docs/navigation.md`)
