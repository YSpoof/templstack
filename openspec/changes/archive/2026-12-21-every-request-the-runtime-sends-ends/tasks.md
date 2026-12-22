# Tasks

## 1. Declaration and wire

- [x] 1.1 `ui.TimeLimit` is an option of shards, resources and forms; the words of a limited shard are `debounce`, `every`, `limit` (`limit=0` for `ui.NoLimit`) and it is polled as before (`ui` `TestShardTimeLimitWord`)
- [x] 1.2 A resource's entry carries `limit=MS` between `debounce` and `live` (`ui` `TestResourceTimeLimitWord`; `browser/test/limit.wire.test.mjs`: `a resource's entry takes the limit word between debounce and live`)
- [x] 1.3 A form's marker and descriptor carry the limit as the eighth member, in ms or `-1`, nothing for the default (`ui` `TestFormTimeLimitMember`; `internal/render` `TestFormDescriptorTimeLimit`; `browser/test/limit.wire.test.mjs`: `a form's marker carries its limit last, with every list before it`, `a form descriptor of eight members holds a time limit`, `a form marker whose limit is 0 is malformed and skipped: 0 is no form's limit, -1 is none`)
- [x] 1.4 A limit out of range, a second `ui.TimeLimit` and a nil option panic at declaration naming the kind and register nothing (`ui` `TestTimeLimitKindsRefused`)
- [x] 1.5 `ui.TimeLimit` is an option of every kind, `ui.Debounce`, `ui.Every` and `ui.Live` of neither a procedure nor a form (`ui` `TestShardOptionsNotOfProceduresOrForms`)
- [x] 1.6 The shard marker word `limit=MS` is read in its place and range, and the shared table pins its starts and malformed forms (`browser/test/limit.wire.test.mjs`: `a shard's limit word reads in its place and range`, `a limit word's milliseconds: the default without it, none for 0`; `internal/render` `TestShardStartsSharedTable`)

## 2. Generation

- [x] 2.1 A constant `ui.TimeLimit` of a shard declared in `init` is written `limit=MS` between `every` and `live`, `limit=0` for `ui.NoLimit`; one that is not constant stops the view (`internal/templgen` `TestShardInit`)
- [x] 2.2 The development check keeps a shard's `limit=MS` word in the islands' comments (`browser/test/blockIsland.check.test.mjs`: `islandsAside keeps a shard's time limit: a limit the two renders write differently is a difference`)

## 3. Shard requests

- [x] 3.1 A deferred shard without an answer fails `timeout` at 30 s, once, never sent again (`browser/test/shard.limit.test.mjs`: `a deferred shard without an answer fails with timeout at 30 s, once, and is not sent again`)
- [x] 3.2 An answer before the limit wins and clears the timer; a body that never ends times out with status 0 (`shard.limit.test.mjs`: `an answer just before the limit wins and leaves no timer`, `an answer whose body never ends times out`)
- [x] 3.3 A release and a newer request are silent, the newer has its own limit (`shard.limit.test.mjs`: `a release during the wait is silent, also after the limit's moment`, `a request replaced by a newer one is silent; the newer has its own limit`)
- [x] 3.4 `limit=300` and `limit=0` (`shard.limit.test.mjs`: `a declared limit of 300 ms fails then; limit=0 sets no timer`)
- [x] 3.5 A polled shard keeps polling with its backoff (`shard.limit.test.mjs`: `a polled shard whose poll hangs times out and polls again after the backoff`)
- [x] 3.6 Resends count inside the one limit; a request refused as too large arms no timer; no listener is left (`shard.limit.test.mjs`: `resends of a request without an answer count inside its one limit`, `a request over the server's limits, not sent, leaves no timer and no listener`, `no abort listener is left after 50 requests`)
- [x] 3.7 A ride under a call without a limit sets no timer, its code module is still bounded (`browser/test/shard.rideLimit.test.mjs`)

## 4. Code modules

- [x] 4.1 A limited wait fails for itself only and a later one waits again; a navigation's load stays pending and works when the import settles; navigation's loads set no timer; a view's module loads late (`browser/test/code.limit.test.mjs`: `a limited wait fails at its limit for itself only; a later one waits again, and the import serves it once it settles`, `a limited lapse leaves a navigation's load of the same module pending and usable`, `a navigation's loads set no timer: loadPageCode and loadCode with false`; `browser/test/navigate.viewLoad.test.mjs`: `a view's code module that loads past 30 s does not fail the view: navigation's own bound only, no code limit`)
- [x] 4.2 A settled import leaves no timer, a rejected one stays rejected, a shard whose answer names a hung module fails `timeout` with status 0 (`code.limit.test.mjs`: `an import that settles leaves no timer; a rejected one stays rejected`, `a shard whose answer names a hung module fails with timeout at 30 s, also without a limit of its own`, `the limit of an import is 30 s`)

## 5. Resources

- [x] 5.1 A read without an answer fails `timeout`, once, never sent again; an answer before the limit wins; a body that never ends times out (`browser/test/resource.limit.test.mjs`: `a request without an answer fails with timeout at 30 s, once, and is not sent again`, `an answer just before the limit wins and leaves no timer`, `an answer whose body never ends times out`)
- [x] 5.2 A release is silent and clears the timer, also when the fetch ignores the abort; a superseded request reports nothing (`resource.limit.test.mjs`: `a release during the wait is silent, also after the limit's moment`, `no timer outlives its page, also when the fetch ignores the abort`, `a request superseded when its limit passes reports nothing`)
- [x] 5.3 `limit=300` and `limit=0`; a handler awaiting the read rejects; resends count inside the limit; no listener is left (`resource.limit.test.mjs`: `a declared limit of 300 ms fails then; limit=0 sets no timer`, `a handler awaiting the read rejects with timeout, as with a network failure`, `resends of a request without an answer count inside its one limit`, `no abort listener is left after 50 requests`)

## 6. Forms and direct uploads

- [x] 6.1 A submission without an answer fails `timeout`, can be sent again by the visitor only; an answer before the limit wins; a body that never ends times out with status 0; a network failure while the body is read keeps the headers' status (`browser/test/form.limit.test.mjs`: `a submission without an answer fails with timeout at 30 s; a second submit is sent`, `an answer just before the limit wins and leaves no timer`, `an answer whose body never ends times out`, `a network failure while the body is read reports the headers' status`)
- [x] 6.2 A release or a cancel is silent; the marker's `300` and `-1` (`form.limit.test.mjs`: `a release or a cancel during the wait is silent, also after the limit's moment`, `a marker's limit of 300 ms fails then; -1 sets no timer`)
- [x] 6.3 With files: 60 s without progress, then the answer's limit, a body that never reports, through `XMLHttpRequest`, no listener left (`form.limit.test.mjs`: `files: upload progress keeps a submission going past 60 s; 60 s without progress ends it`, `files: once the body is sent the answer has 30 s, the marker's limit`, `files: a body that never reports progress or its end is bounded by 60 s, also under a shorter answer limit`, `files: a submission through XMLHttpRequest that times out is aborted and never sent again`, `no abort listener is left on the page after 50 submissions`; `browser/test/upload.test.mjs`: `onSent is called once the body is sent whole, before the answer`)
- [x] 6.4 The hooks `begin`, `sign`, `complete` fail the submission `timeout` at 30 s, never sent again; a read-ahead sign waits for its part; a release is silent and the abort hook has no limit (`browser/test/formDirect.limit.test.mjs`)

## 7. Page refresh

- [x] 7.1 A refresh whose fetch or parse hangs loads the page as a document at navigation's limit; one in time is shown; one aborted is silent; no listener is left (`browser/test/navigateRefresh.limit.test.mjs`)

## 8. Docs

- [x] 8.1 `docs/timelimits.md` says the same: no test, read against the code
- [x] 8.2 The Chrome case `TestShardAndFormTimeLimitsInTheBrowser` (`browser/e2e/limits_e2e_test.go`) is written and NOT RUN yet: no scenario cites it
