# Tasks

## 1. A binding beside Field written once

- [x] 1.1 Tests: error case `formfields` with `Bind`, `Attr("value")` and `Attr("checked")` inside a condition; golden `formfields` with a bool `Bind` on a text input (Field writes `value`)
- [x] 1.2 `internal/templgen/check.go` records the spreads inside a condition; `internal/templgen/forms.go` refuses them and decides what a binding writes by its type; `docs/formfields.md`

## 2. Verification

- [x] 2.1 `openspec validate --all --strict`, `scripts/test.sh -count=1` on the touched packages, `scripts/e2e.sh -run 'Form' -count=1`
