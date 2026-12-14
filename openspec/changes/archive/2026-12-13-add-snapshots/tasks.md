# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The tasks assume the recommended answers to the open
questions of `design.md`. This change starts after `add-url-state` groups 1
and 3 (key rule, `signalBindings`, strict fourth member) are merged. Group 1
(Go) and group 2 (storage module) run in parallel; group 3 edits the drivers
after `add-url-state` group 4; group 4 needs 1 to 3.

## 1. Go: declaration

- [x] 1.1 Add `Snapshot` (`rx/snapshot.go`): key rule, panics for a repeated key and inside a shard; write the fourth member `["s", KEY]` in every entry of the signal (`internal/render/payload.go`); verify with Go unit tests for "Declaring snapshot state" and "Where snapshot state is declared" and a golden page
- [x] 1.2 Generator checks: constant key by the rule, refusal in shard components (`internal/templgen/check.go`, `internal/templgen/shards.go`); verify with `internal/templgen/testdata/errors/snapshot` and `golden/snapshot`

## 2. Browser: records

- [x] 2.1 Add `snapshotBytes: 65536` and `snapshotEntries: 50` to `browser/testdata/limits.json` and the table `browser/testdata/snapshots.json` (record text, declared keys and types, build, URL, values applied or ignored); verify the existing readers pass
- [x] 2.2 Read the snapshot signals of the page from `add-url-state`'s registry (kind `s`, `browser/urlState.js`; `wire.js` unchanged); verify with `node --test` cases for "Snapshot bindings are checked strictly"
- [x] 2.3 Add `browser/snapshot.js`: `store(entryKey, url, signals)`, `restore(entryKey, url, signals)`, `drop(entryKey)`, index and eviction, limits, quota retry, memory fallback, strict decoding by the table; verify with `node --test browser/snapshot.test.mjs` with a fake storage for "Stored values are decoded strictly" and "Storage of snapshots"

## 3. Browser: drivers and boot

- [x] 3.1 Track the entry key of the page on screen in both drivers; store the real values (`value()`) before `swapPage` in `show` and on `pagehide`; restore after `startPage` for traversals; nothing for URL-state and fragment moves (`browser/navigatePage.js`, `browser/navigateApi.js`, `browser/navigateHistory.js`); verify with `node --test browser/navigate.snapshot.test.mjs` under both fakes for "Values stored when the page is left", "Values restored on back and forward" and "Fresh visits start from the server"
- [x] 3.2 Where navigation installs (`createPages`, after `boot` bound the page), restore for navigation type `back_forward` and drop on `reload` (`browser/navigatePage.js`; `runtime.js` unchanged); verify with `node --test` cases with a fake `performance` under both fakes

## 4. Docs, example, end-to-end

- [x] 4.1 Document `Snapshot` in `docs/reactivity.md`, `docs/navigation.md` (stored, restored, not after reload), `docs/security.md` (session storage, never a secret) and `docs/reference.md`; verify the text against the spec
- [x] 4.2 Add `examples/snapshots` after the pattern of `examples/README.md` (a comment box with `Snapshot`), its line in the index; verify with its server test on `Handler()`
- [x] 4.3 Add a headless Chrome test of its own in `browser/`, once per driver: type, link, back shows the draft, forward and back again, reload clears it, back from another origin restores it; verify `scripts/e2e.sh` passes for both drivers

## 5. Integration

- [x] 5.1 Walk each scenario of the delta spec and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-snapshots --strict` passes
