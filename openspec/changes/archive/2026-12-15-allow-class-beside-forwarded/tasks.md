# Tasks

## 1. Render-time check

- [x] 1.1 Add `ref.Beside` in rx/ref with tests for class, CLASS, style, a clean value and a deferred value read once (`Join()` is tested in internal/templgen/pagetest/forwarded_test.go); verify with `scripts/test.sh ./rx/ref`

## 2. Generator

- [x] 2.1 Replace `foreignSpreads` in internal/templgen/reactivity.go: literals checked at generation, other non-marker spreads wrapped in `Beside`; verify the golden `forwarded` (new busy component with Class and Style) and the error cases `forwarded`/`togglespreads` with `scripts/test.sh ./internal/templgen`
- [x] 2.2 Render tests in internal/templgen/pagetest: handler beside Class, class and style refused (CLASS in rx/ref), Join with title, Join(); verify with `scripts/test.sh ./internal/templgen/...`

## 3. Example and docs

- [x] 3.1 Give the kit Button of examples/components a reactive busy class, regenerate, and assert in its Chrome test that the caller's click runs and the class toggles; verify with `scripts/e2e.sh -run 'Forwarded|Components'`
- [x] 3.2 Update docs/templates.md "Handlers and refs passed to a component"; verify no file above 800 lines

## 4. Integration

- [x] 4.1 `openspec validate --all --strict` and `scripts/test.sh -count=1` pass
