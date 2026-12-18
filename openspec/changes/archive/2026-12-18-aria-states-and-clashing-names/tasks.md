# Tasks

- [x] 1.1 `aria-NAME?={ ... }` is a warning at the attribute's name, also in a conditional attribute and in upper case, two in one element each at its own column, with the text that names `strconv.FormatBool(...)`: `internal/templgen` `TestAriaStateWithoutValue` (`busy`, `two`, `upper case`, `conditional`)
- [x] 1.2 An ARIA state with a value and a boolean HTML attribute written with `?=` are not warned: `TestAriaStateWithoutValue` (`value`, `boolean`)
- [x] 1.3 The warning of a page template reaches the generator's list and generation succeeds: `internal/templgen` `TestAriaStates` (`testdata/ariastates`, `== warnings`)
- [x] 2.1 `strconv.FormatBool` translates to `$.formatBool`: `internal/transpile` `TestStdSources` (`stdFormatBool`)
- [x] 2.2 `$.formatBool` gives `"true"` and `"false"`: `browser/test/expr.test.mjs` `formatBool`
- [x] 2.3 `aria-busy={ strconv.FormatBool(...) }` and `aria-current={ If(...) }` are bindings that follow state in a view: `internal/templgen` `TestAriaStates` (`== views`: `b.attr("aria-current"...)`, `b.attr("aria-busy"...)`)
- [x] 3.1 A name two declarations give the registry of procedures, streams and resources is an error at the later one, naming the earlier, within one package: `internal/templgen` `TestRegistryClash` (`data.go:14:30`)
- [x] 3.2 Shard names and event names clash across two packages, one declared in `func init`: `TestRegistryClash` (`kit.go:11:26`, `kit.go:13:24`)
- [x] 3.3 A shard that has a procedure's name, and a name computed at run time, are no error: `TestRegistryClash` (`panel`, `computed` give no error)
- [x] 4.1 `drop` sends the first of two calls with different arguments, `latest` the last: `browser/test/runtime.policy.test.mjs` `drop sends the first of two calls with different arguments, latest the last`
- [x] 5.1 `docs/templates.md`, `docs/expressions.md`, `docs/functions.md`, `docs/resources.md`, `docs/server.md`, `docs/testing.md`; `openspec validate --all`
