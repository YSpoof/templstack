# Tasks

## 1. Loader

- [x] 1.1 Tests first (`internal/gosrc`): `Source` keeps bodies and `Info`; an imported type is identical to the importer's; `Provide` drops the memo; a package that does not type-check gives its error. Verify: they fail before 1.2.
- [x] 1.2 `Loader.Source`. Verify: `PKGS=./internal/gosrc/... scripts/test.sh -count=1` passes.

## 2. Translator

- [x] 2.1 Tests first (`internal/transpile`, testdata helper packages): pure function, call within its package, call into a third package, one definition when reached twice, recursion across packages, package variable with its place, generic, method, function value, unmapped standard function, another module, a framework package; pinned output and `pkg$Name`. Verify: they fail before 2.2; every existing pinned message unchanged.
- [x] 2.2 `transpile.Sources`, cross-package callees in `pkgCall`, `define`, `panickingFunc`, qualified names in messages. Verify: `PKGS=./internal/transpile/... scripts/test.sh -count=1` passes.

## 3. Generator

- [x] 3.1 Tests first (`internal/templgen`): a golden with a page package and a helper package; the error with the place relative to the module; the resolver refuses another module and the framework. Verify: they fail before 3.2.
- [x] 3.2 The resolver, the option at the three translation sites, `places()`. Verify: `PKGS=./internal/templgen/... scripts/test.sh -count=1` passes.

## 4. Coherence and browser

- [x] 4.1 A coherence case with a helper package; a Node test running an expression that calls `masks$CPF`. Verify: `PKGS=./internal/coherence/... scripts/test.sh -count=1` passes.

## 5. Example and docs

- [x] 5.1 `examples/sharedfuncs` (helper with its Go test, two page packages, README, Go test, Chrome test). Verify: its tests pass; the Chrome test 3 times.
- [x] 5.2 `docs/functions.md`, `docs/expressions.md`; hot-file edits in `.templstack/hotfile-edits.md`.

## 6. Whole repository

- [x] 6.1 Generate over the whole repository: only the new example appears. Whole test suite, race run of gosrc, transpile, templgen, whole browser suite. `openspec validate --all --strict`.
