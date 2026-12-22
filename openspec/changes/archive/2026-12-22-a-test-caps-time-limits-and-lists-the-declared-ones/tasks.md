# Tasks

## 1. The page announces a test's cap

- [x] 1.1 A page carries `data-templstack-timecap="MS"` on the runtime's script element while `CapTimeLimits` is on, the last call wins, in whole milliseconds rounded down, and after the test's cleanup the page is what it was (`ui/uitest` `TestCapTimeLimitsAnnouncesTheCapOnPages`)
- [x] 1.2 An application's error page carries the option, and none after the cleanup (`ui/uitest` `TestCapTimeLimitsOnAnErrorPage`)
- [x] 1.3 A page rendered for a navigation in place carries the option (`ui/uitest` `TestCapTimeLimitsOnANavigation`)

## 2. `uitest.CapTimeLimits`

- [x] 2.1 The range 1 ms to 2^31-1 ms: the others fail the test naming the function and the range and change nothing (`ui/uitest` `TestCapTimeLimitsRange`)
- [x] 2.2 A subtest's call restores its parent's cap, the parent's call restores none (`ui/uitest` `TestCapTimeLimitsNested`)
- [x] 2.3 A navigation in place from a page served under another cap, or before the cap, loads the document; under a steady cap it stays in place (`ui/uitest` `TestCapTimeLimitsAndNavigationInPlace`)
- [x] 2.4 `CapTimeLimitsForProcess(d)` sets the cap without a test, 0 lifts it, a value outside the range panics and changes nothing (`ui/uitest` `TestCapTimeLimitsForProcess`)

## 3. `uitest.DeclaredTimeLimits`

- [x] 3.1 Every kind, with a limit and with `ui.NoLimit`, a limit in whole milliseconds, no declaration without a limit, sorted (`ui/uitest` `TestDeclaredTimeLimits`)
- [x] 3.2 The whole list of the binary is sorted by kind, then name (`ui/uitest` `TestDeclaredTimeLimitsAreSorted`)

## 4. The runtime's cap

- [x] 4.1 A procedure call, a shard request, a resource read and a form submission without a declared limit fail with `timeout` at the cap, not before (`browser` `limit.cap.test.mjs`: `procedure: under a cap a request without a declared limit fails with timeout at 250 ms, not before`, and `shard: ...`, `resource: ...`, `form: ...`)
- [x] 4.2 A declared limit of 5000 is capped (`limit.cap.test.mjs`: `procedure: a declared limit of 5000 is capped to the cap`, and the three others)
- [x] 4.3 A declared limit of 100 stays (`limit.cap.test.mjs`: `procedure: a declared limit of 100 under a cap still fails at 100 ms`, and the three others)
- [x] 4.4 A declared no limit stays unlimited (`limit.cap.test.mjs`: `procedure: a declared no limit stays unlimited under a cap`, and the three others)
- [x] 4.5 Without the option the default 30 s holds (`limit.cap.test.mjs`: `procedure: without the option the default 30 s holds`, and the three others)
- [x] 4.6 The largest cap caps nothing a limit reaches (`limit.cap.test.mjs`: `the largest cap, 2^31-1, caps nothing a limit reaches`)
- [x] 4.7 A submission with files stalls at the cap and each progress arms it again; the answer's wait after the body is capped (`limit.cap.test.mjs`: `files: a submission with no upload progress fails at the cap, and each progress restarts a capped timer`, `files: the answer's wait once the body is sent is capped too`)
- [x] 4.8 A direct-upload hook that never answers fails at the cap (`limit.cap.test.mjs`: `a direct-upload hook that never answers fails the submission with timeout at the cap`)
- [x] 4.9 A shard answer's wait for a code module is capped, and 30 s without the cap (`limit.cap.test.mjs`: `a shard answer's wait for a module that takes 1000 ms fails with timeout at the cap, its message naming it`, `a shard answer's wait without the cap is the 30 s`)
- [x] 4.10 In a real browser a call without a limit fails after 300 ms and the server's context is cancelled (`browser/e2e` `TestCappedTimeLimitInTheBrowser`)

## 5. Reading the cap, and what it never caps

- [x] 5.1 A malformed cap caps nothing and logs once (`limit.cap.test.mjs`: `a malformed cap, 0, caps nothing and logs once`, and `-1`, `1.5`, `"200"`, `2147483648`)
- [x] 5.2 Start-up reads the page's option once and its own code module wait is not capped (`limit.cap.test.mjs`: `start-up reads the page's data-templstack-timecap once, and its module that takes 1000 ms still binds normally`)
- [x] 5.3 A missing or malformed attribute at start-up caps nothing, one console error for each malformed one (`limit.cap.test.mjs`: `start-up with the attributes {} caps nothing and a malformed option logs once`, and the three malformed)
- [x] 5.4 A navigation slower than the cap completes in place, and loads the document only past its own limit (`browser` `limit.cap.navigate.test.mjs`: `a navigation slower than the cap completes in place; only its own limit loads the document`, `a navigation whose module never loads loads the document at its own limit, not the cap`)
- [x] 5.5 The page refresh is not capped (`limit.cap.test.mjs`: `a page refresh whose answer takes 1000 ms completes in place under the cap, and past navigation's own limit loads the document`)

## 6. The rest of the cap's pins

- [x] 6.1 A direct upload's part that makes no progress is aborted at the cap and tried again as an uncapped one, progress arms the cap again, and it keeps its 60 s without the cap (`browser` `limit.cap.rest.test.mjs`: `a part without progress is aborted at the cap, not at 60 s, and tried again as uncapped`, `a part with progress every 200 ms is not aborted; the cap counts from its last progress`, `without a cap a part keeps its 60 s`)
- [x] 6.2 Announcements that disagree cap nothing and log nothing; only script elements with the runtime's own `src` are read (`limit.cap.rest.test.mjs`: `announcements that disagree cap nothing and log nothing: ...`, `not read, so it does not disagree with the runtime's 250: ...`, `not read, so it sets no cap either: ...`)
- [x] 6.3 A malformed attribute caps nothing and logs one console error; a value that is not digits alone (`" 250"`, `"250ms"`) is malformed (`limit.cap.rest.test.mjs`: `data-templstack-timecap="..." caps nothing and logs one console error`, one test for each)
- [x] 6.4 After a capped timeout no request of a procedure call, a shard, a resource or a submission is sent again (`limit.cap.rest.test.mjs`: `procedure: after its capped timeout no request is sent again for the next 60 s`, and `shard`, `resource`, `form`)
