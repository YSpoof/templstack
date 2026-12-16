# Tasks

## 1. Field beside a binding

- [x] 1.1 Tests: golden `formfields` template `Bound` (Field with Bind, Lazy, BindGroup, a reactive `value` and `checked`, select, textarea, password); `TestFieldBesideBind` in `internal/templgen/pagetest` (one `value`, the signal's)
- [x] 1.2 `internal/templgen/forms.go` writes kind `""` (`"name"` for a hidden input) beside a binding or a reactive `value` or `checked`; `docs/formfields.md`

## 2. Sensitive controls written during the submission

- [x] 2.1 Node tests: a control written again during a 422 and during a stay with the values keeps its content and gets no events, an unchanged one is emptied with events, a checkbox, a control added after the submit
- [x] 2.2 `browser/form.js` records the sensitive controls as the body is built and `emptySensitive` skips one that changed; `docs/formfields.md`, `docs/forms.md`

## 3. Verification

- [x] 3.1 `openspec validate --all --strict`, `scripts/test.sh -count=1` on the touched packages, `scripts/e2e.sh -run 'Form' -count=1`
