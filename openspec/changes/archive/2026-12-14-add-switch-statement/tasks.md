# Tasks

## 1. Translation

- [x] 1.1 Translate the expression switch in `internal/transpile` (tag, init, cases, default, break) and refuse `fallthrough` and the type switch with their rewrites; check each case value as its own unit in the order check. Verify: `PKGS=./internal/transpile/... scripts/test.sh`.
- [x] 1.2 Translation tests for each form (tagged, tagless, init, default in the middle, float and named tags, struct tag) and each refusal with its message, under `internal/transpile/testdata/api` and `testdata/rejected`. Verify: the same command.

## 2. Coherence and generator

- [x] 2.1 Coherence cases in `internal/coherence/cases/switch.go`: string tag with several values and a default in the middle, tagless, int tag, named string tag, counted side effects, `break` and `continue` in a `for`, return from a package function. Verify: `PKGS=./internal/coherence/... scripts/test.sh`.
- [x] 2.2 A templgen golden with a switch in a handler and in a package function, and an error case for `fallthrough` and the type switch. Verify: `PKGS=./internal/templgen/... scripts/test.sh`, no existing golden changed.

## 3. Example and docs

- [x] 3.1 Use a `switch` in a handler or package function of one example and regenerate it. Verify: the example's generated file changes only there.
- [x] 3.2 Add `switch` and its limits to `docs/expressions.md` and `docs/functions.md`. Verify: `wc -l` under 800.
- [x] 3.3 Whole suite. Verify: `nice -n 19 ionice -c3 scripts/test.sh -count=1` and `openspec validate --all --strict` pass.
