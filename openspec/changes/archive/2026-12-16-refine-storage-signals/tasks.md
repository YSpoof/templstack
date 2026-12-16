# Tasks

## 1. Numbers written by other scripts

- [x] 1.1 Tests in `browser/test/storageState.test.mjs`: `1` for an int reads 1 and `Set(0)` removes the key; `1.5` and `9007199254740993` for an int read `initial`; `1.5` for a float64; `[1,2]` for `[]int`; a struct field; `"1"` still reads 1; a number for a string reads `initial` (fail before, pass after; the wire tests unchanged)
- [x] 1.2 `storedNumbers` pre-pass in `browser/storageState.js` before `decodeValue`; `docs/storedstate.md` "The format"

## 2. Keys computed at render

- [x] 2.1 Tests: golden case of `LocalStorage(ctx, "lead:sent:"+id, false)` (fails before), the error case keeps a bad constant key and loses the non-constant one; `rx/storage_test.go` computed key that breaks the rule panics with the message, a computed key equal to a constant one with another type fails; Node test of two entries of one key sharing one signal
- [x] 2.2 `internal/templgen/query.go` checks constant keys only; `rx/storage.go` doc comment; `docs/storedstate.md` key rule and the warning on keys from the request
- [x] 2.3 `examples/stored`: a "seen" flag per card with a computed key and its Go test row, regenerated
- [x] 2.4 A panic prints at most 80 runes of a key (`TestStorageLongKeyMessage`); a shard answer that declares an identity of its scope without the storage binding it had gets a plain signal (`browser/wire.js`, Node test)
- [x] 2.5 A shard answer that declares a storage signal again gets a new own signal, mapped by area and key: another initial is reported once and asks once, a State that becomes a storage signal takes its initial (Node tests)

## 3. Verification

- [x] 3.1 `openspec validate --all --strict`, `scripts/test.sh -count=1`, the race run of `./rx/... ./ui/... ./internal/render/... ./internal/templgen/...`, `scripts/e2e.sh -run 'TestStored' -count=3`
