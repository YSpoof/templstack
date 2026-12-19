# Tasks

- [x] 1.1 A poll that came due during a debounced wait is owed: the change undone sends the waiting request, and polling goes on at the interval after it (`browser/test/coveredOwed.test.mjs` "1: a poll skipped for a debounced wait is sent when the change is undone")
- [x] 1.2 A hidden poll shown during a debounced wait is owed alike (`browser/test/coveredOwed.test.mjs` "1: a hidden poll shown during a debounced wait is sent when the change is undone")
- [x] 1.3 A live frame during a debounced wait is owed alike (`browser/test/coveredOwed.test.mjs` "2: a live frame skipped for a debounced wait is sent when the change is undone")
- [x] 2.1 A request aborted by one too large to send no longer covers its values (`browser/test/coveredOwed.test.mjs` "3: a request aborted by one too large to send no longer covers its values")
- [x] 2.2 A late answer of an aborted retry is not shown and remembers nothing (`browser/test/retryTurn.shard.test.mjs` "A1: a retry's answer that arrives after a change aborted it is not shown and covers nothing")
- [x] 3.1 A frame sent in a resting retry's place takes over the follow-up an earlier frame asked for (`browser/test/coveredOwed.test.mjs` "4: a frame sent in a resting retry's place takes the follow-up an earlier frame asked for")
- [x] 3.2 A frame while a debounced shard's retry waits is sent at once, without the delay (`browser/test/coveredOwed.test.mjs` "a frame while a debounced shard's retry waits is sent at once, without the debounce")
- [x] 4.1 `Refresh()` while a shard's try is in flight aborts it and sends at once (`browser/test/retryTurn.shard.test.mjs` "A4: a Refresh() while a retry is under way aborts it and sends at once")
- [x] 4.2 `Refresh()` while a resource read's try is in flight keeps it and ignores its answer (`browser/test/retryTurn.reads.test.mjs` "G A4: a Refresh() while a read's retry is under way reads at once; the retry's answer is ignored")
- [x] 4.3 A handler's read and a forced read that nothing shows keep their retry (`browser/test/retryTurn.reads.test.mjs` "G: a handler's read that nothing shows keeps its retry", "G: a forced read that nothing shows keeps its retry")
- [x] 5.1 A cross-site unsafe request to another spelling of a path and to a path a redirect rule matches, behind `ui.Rules`, gets the one 403 before any redirect (`ui/uitest` `TestCrossSiteRefusalIsOneAnswer`: "rules, other spelling", "rules, redirect rule"); the route tree's own 307 is the "other spelling" address of the same test
- [x] 5.2 `docs/securityanswers.md`
