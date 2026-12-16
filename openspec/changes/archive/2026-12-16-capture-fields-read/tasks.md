# Tasks

## 1. Field paths of every struct

- [x] 1.1 Tests in `internal/transpile/fieldcapture_test.go`: one field, two, nested, the same twice, a sub-struct, whole use, mixed use, a pointer chain, an embedded field by value and by pointer, a read in `ui.After`'s function, a package function's argument, a struct with a field that cannot travel, a loop variable, a component parameter, a shared function and a field copied by hand (fail before, pass after)
- [x] 1.2 `internal/transpile/path.go`: a path of any struct variable not used whole; `translate` runs again with the variables used both whole and by paths captured whole
- [x] 1.3 Generator golden `fieldcaptures`, pagetest `list.templ` with the marker payload and the size of 100 rows
- [x] 1.4 `docs/expressions.md` "Field paths"
- [x] 1.5 The coherence harness maps a field path capture of form B to its parameter and fields (`internal/coherence`)

## 2. Regeneration and verification

- [x] 2.1 Regenerate the repository, update the goldens
- [x] 2.2 `openspec validate --all --strict`, `scripts/test.sh -count=1`, the race run, `scripts/e2e.sh -count=1`
