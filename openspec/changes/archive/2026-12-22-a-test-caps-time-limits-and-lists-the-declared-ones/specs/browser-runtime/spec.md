## ADDED Requirements

### Requirement: A test's cap shortens the limit timers
When the page announces a cap ("The script element carries a test's time cap"
of `page-rendering`), the runtime SHALL make every limit timer of the requests
whose lapse the page sees as a `timeout` wait `min(limit, cap)`: procedure
calls, shard requests, resource reads, submissions in place (the upload stall,
re-armed by every progress, and the answer's wait once the body is sent),
direct-upload hooks and their parts' stall, and a shard answer's wait for its
code modules. A request that lapses SHALL fail as the uncapped one does: the
reason `timeout`, status 0, `templstack:error` with the kind, the name, status
0 and reason `timeout`, the request aborted. A declared limit below the cap
SHALL stay, `ui.NoLimit` SHALL stay unlimited and set no timer, and without
the option the default of 30 seconds and every declared limit SHALL hold. The
cap acts where a timer is armed and never on the wire: the limits the server
writes are not changed.

#### Scenario: A request without a declared limit fails at the cap
- **WHEN** a cap of 250 ms is on and a procedure call, a shard request, a resource read and a form submission without a declared limit are under way, each on a page of its own
- **THEN** each has one timer of 250 ms and none of 30 s, nothing happens at 249 ms, and at 250 ms its `templstack:error` event is `{ kind, name, status: 0, reason: "timeout" }` (`browser` `limit.cap.test.mjs`: `procedure: under a cap a request without a declared limit fails with timeout at 250 ms, not before`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: A longer declared limit is capped
- **WHEN** a cap of 250 ms is on and each of the four kinds declares a limit of 5000 ms
- **THEN** each fails with `timeout` at 250 ms, with one timer of 250 ms (`browser` `limit.cap.test.mjs`: `procedure: a declared limit of 5000 is capped to the cap`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: A shorter declared limit stays
- **WHEN** a cap of 250 ms is on and each of the four kinds declares a limit of 100 ms
- **THEN** each fails with `timeout` at 100 ms, not before, with one timer of 100 ms (`browser` `limit.cap.test.mjs`: `procedure: a declared limit of 100 under a cap still fails at 100 ms`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: No limit stays unlimited
- **WHEN** a cap of 250 ms is on and each of the four kinds declares `ui.NoLimit` and ten minutes pass
- **THEN** no limit timer was armed and no event was dispatched (`browser` `limit.cap.test.mjs`: `procedure: a declared no limit stays unlimited under a cap`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: Without the option the default holds
- **WHEN** no cap is announced and a request of each kind without a declared limit is under way
- **THEN** it has one timer of 30 s and fails with `timeout` at 30 s (`browser` `limit.cap.test.mjs`: `procedure: without the option the default 30 s holds`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: The largest cap
- **WHEN** the cap is 2^31-1 ms and a request has no declared limit
- **THEN** its timer is the default 30 s: a cap above every limit caps nothing (`browser` `limit.cap.test.mjs`: `the largest cap, 2^31-1, caps nothing a limit reaches`)

#### Scenario: A submission with files stalls at the cap
- **WHEN** a cap of 250 ms is on and a form that uploads files is submitted, with progress reported 150 ms in, and again with no progress at all
- **THEN** the stall timer is 250 ms, not 60 s, each progress arms 250 ms again, the submission fails with `timeout` 250 ms after the last progress (event kind `form`, the form's name) and its request is aborted (`browser` `limit.cap.test.mjs`: `files: a submission with no upload progress fails at the cap, and each progress restarts a capped timer`)

#### Scenario: The answer's wait after the body is sent is capped
- **WHEN** the same submission reports its body sent
- **THEN** the wait for the answer is one timer of 250 ms, not 30 s, and the submission fails with `timeout` at 250 ms (`browser` `limit.cap.test.mjs`: `files: the answer's wait once the body is sent is capped too`)

#### Scenario: A direct-upload hook that never answers
- **WHEN** a cap of 250 ms is on and the begin hook of a direct upload never answers
- **THEN** the hook has one timer of 250 ms and none of 30 s, the submission is pending at 249 ms, and at 250 ms it fails with `Failed()` `timeout` and the event `{ kind: "form", name: "post", status: 0, reason: "timeout" }` (`browser` `limit.cap.test.mjs`: `a direct-upload hook that never answers fails the submission with timeout at the cap`)

#### Scenario: A shard answer's wait for a code module
- **WHEN** a cap of 250 ms is on and a shard's answer names a code module whose import takes 1000 ms
- **THEN** the wait has one timer of 250 ms and none of the default code limit, the event's reason is `timeout` with status 0 at 250 ms, and the shard keeps its old content (`browser` `limit.cap.test.mjs`: `a shard answer's wait for a module that takes 1000 ms fails with timeout at the cap, its message naming it`)

#### Scenario: A shard answer's wait without the cap
- **WHEN** no cap is announced and the same answer's module never loads
- **THEN** the wait has one timer of the code limit (30 s) and the event's reason is `timeout` with status 0 at it (`browser` `limit.cap.test.mjs`: `a shard answer's wait without the cap is the 30 s`)

#### Scenario: A call without a limit in a real browser
- **WHEN** a page is rendered while `uitest.CapTimeLimits(t, 300*time.Millisecond)` is on, and a click calls a procedure declared without a limit whose handler waits for its context
- **THEN** after about 300 ms, well before 3 s, `Failed()` reads `timeout`, the one event is `{ kind: "procedure", name: "e2eCap.hang", status: 0, reason: "timeout" }` and the server saw its context cancelled (`browser/e2e` `TestCappedTimeLimitInTheBrowser`)

#### Scenario: A direct upload's part that makes no progress
- **WHEN** a cap of 250 ms is on and a part of a direct upload makes no upload progress, and in another run reports progress every 200 ms for 2 s
- **THEN** the part has one stall timer of 250 ms and none of 60 s, its request is aborted at 250 ms and not before, and it is tried again after the waits of 1000, 2000 and 4000 ms as an uncapped one is; after the fourth try's stall at 8000 ms the field fails with the upload's problem text, every try is aborted and the uploads begun are aborted at the server; with progress every 200 ms it is not aborted and each progress arms 250 ms again (`browser` `limit.cap.rest.test.mjs`: `a part without progress is aborted at the cap, not at 60 s, and tried again as uncapped`, `a part with progress every 200 ms is not aborted; the cap counts from its last progress`, `without a cap a part keeps its 60 s`)

#### Scenario: Nothing is sent again after a capped timeout
- **WHEN** a cap of 250 ms is on and a procedure call, a shard request, a resource read and a submission in place without a declared limit time out, each on a page of its own, and 60 seconds pass
- **THEN** each page sent its one request, the one `templstack:error` event is the `timeout` of its kind, and no request of it is sent again at the timeout nor in the next 60 s (`browser` `limit.cap.rest.test.mjs`: `procedure: after its capped timeout no request is sent again for the next 60 s`, and the same titles for `shard`, `resource` and `form`)

### Requirement: The runtime reads the cap once, and a malformed one caps nothing
At start-up the runtime SHALL read `data-templstack-timecap` once per
document, from its own script elements only, and the cap SHALL hold for the
life of the document. A value that is not whole milliseconds from 1 to 2^31-1
SHALL cap nothing and the runtime SHALL write one console error naming it, so
SHALL announcements that disagree, which the runtime reads as none (no console
error). No announcement SHALL cap nothing.

#### Scenario: A malformed cap
- **WHEN** the cap handed to `capLimits` is `0`, `-1`, `1.5`, `"200"` or 2^31, and a shard request without a declared limit is under way
- **THEN** one console error is written, the request has one timer of 30 s and fails with `timeout` at 30 s (`browser` `limit.cap.test.mjs`: `a malformed cap, 0, caps nothing and logs once`, and the same title for `-1`, `1.5`, `"200"` and `2147483648`)

#### Scenario: Start-up reads the page's option
- **WHEN** a page whose runtime script element carries `data-templstack-timecap="250"` starts and a code module of its start-up takes 1000 ms
- **THEN** no capped timer is armed, the start-up waits its own limit of 30 s, the page does not reload, and it binds when the module loads (`browser` `limit.cap.test.mjs`: `start-up reads the page's data-templstack-timecap once, and its module that takes 1000 ms still binds normally`)

#### Scenario: A missing or malformed attribute at start-up
- **WHEN** a page starts with no `data-templstack-timecap`, with `"abc"`, with `"0"` and with `"1.5"`
- **THEN** none caps anything and the console error count is 0 for the first and 1 for each of the others (`browser` `limit.cap.test.mjs`: `start-up with the attributes {} caps nothing and a malformed option logs once`, and the same title for `{"data-templstack-timecap":"abc"}`, `"0"` and `"1.5"`)

#### Scenario: Announcements that disagree
- **WHEN** a page's script elements with the runtime's own `src` carry `data-templstack-timecap` values that differ: `250` and `9` (in either order), none and `1`, or `250` in the head and `1` in an element injected into the body
- **THEN** the runtime reads none, nothing is capped (a shard request without a declared limit fails with `timeout` at 30 s, not at 250 ms) and no console error is written at start-up (`browser` `limit.cap.rest.test.mjs`: `announcements that disagree cap nothing and log nothing: ...`, one test for each case); the same elements with equal values read that value (`announcements that agree cap`)

#### Scenario: Elements that are not the runtime's own are not read
- **WHEN** an element that carries `data-templstack-timecap` is a `div` or a `link` with the runtime's `src`, a script without a `src`, a script of another file, or a script of the runtime's path on another origin or under another prefix (`bind.js` `ownScripts`: `script[src]` whose `src`, resolved against the document's address or its base and without its query, is the runtime's URL)
- **THEN** it does not disagree with the runtime's own element (`250` still caps) and it sets no cap beside one without the attribute; a script element of the runtime's `src` is read whatever its `type` and with a query on its `src` (`browser` `limit.cap.rest.test.mjs`: `not read, so it does not disagree with the runtime's 250: ...` and `not read, so it sets no cap either: ...`, one test for each element; `the runtime's src with a query counts as own: an element of it that disagrees caps nothing`, `the script's type is not looked at: a script of another type with the runtime's src counts as own`)

#### Scenario: The attribute's value
- **WHEN** the runtime's script element carries `data-templstack-timecap` with `""`, `"abc"`, `"1.5"`, `"0"`, `"-5"`, `" 250"`, `"250ms"` or `"2147483648"`, and with `"250"` or `"2147483647"`
- **THEN** the first group caps nothing and writes one console error, `templstack: the time-limit cap ... is not whole milliseconds from 1 to 2147483647; nothing is capped`, at start-up; the second caps, with no console error (`browser` `limit.cap.rest.test.mjs`: `data-templstack-timecap="..." caps nothing and logs one console error`, one test for each, and `data-templstack-timecap="250" caps, with no console error`, `"2147483647"`)

### Requirement: A navigation, the page refresh and start-up are never capped
The cap SHALL NOT shorten the wait of a navigation in place (its own limit,
`prepareLimit`), the page refresh's wait, nor start-up's wait for its code
modules, because their lapse is a document load or a reload and no `timeout`
the page sees. Each SHALL keep its own limit under a cap.

#### Scenario: A navigation slower than the cap
- **WHEN** a cap of 250 ms is on and a navigation's destination names a code module that takes 1000 ms
- **THEN** after 1000 ms the document is not loaded, the module loads and the destination is shown in place, and `prepareLimit` later loads nothing (`browser` `limit.cap.navigate.test.mjs`: `a navigation slower than the cap completes in place; only its own limit loads the document`)

#### Scenario: A navigation past its own limit
- **WHEN** the same cap is on and the module never loads
- **THEN** nothing is loaded at `prepareLimit - 1` ms and the document is loaded once at `prepareLimit` (`browser` `limit.cap.navigate.test.mjs`: `a navigation whose module never loads loads the document at its own limit, not the cap`)

#### Scenario: The page refresh
- **WHEN** a cap of 250 ms is on and a page refresh's answer takes 1000 ms, and another's never comes
- **THEN** the first has no capped timer, only the navigation's own, completes in place and loads no document, and the second loads the document asking (`{ ask: true }`) at `prepareLimit` (`browser` `limit.cap.test.mjs`: `a page refresh whose answer takes 1000 ms completes in place under the cap, and past navigation's own limit loads the document`)
