# Tasks

## 1. A checkbox's disabled

- [x] 1.1 A `disabled` written inside the conditional that writes `checked` (`if locked { checked disabled }`) fails generation like any `disabled` inside a condition (`internal/templgen` `TestErrors`, the case `formcheckbox`, its error at `bad.templ:12:38`)
- [x] 1.2 The condition of `disabled?={ cond }` is accepted when it calls nothing (`!locked || kind == ""`, `*held`) and refused with the message naming `{{ ro := can(ctx, "edit") }}` when it calls (`len(kind) > 0`, `show.Get()`, `can(ctx, "edit")`) (`internal/templgen` `TestErrors`, the case `formcheckbox`, its errors at `bad.templ:8:46`, `9:46` and `15:46`, none for lines 13 and 14)
- [x] 1.3 `twiceSafe` answers for constants, identifiers, selectors, operators, indexes, dereferences and conversions to a basic type, and refuses calls, a receive and a function literal (`internal/templgen` `TestTwiceSafe`)
- [x] 1.4 A box written `disabled?={ !s.Editable }` renders the same markup on the server and in the browser, editable and not, for no submission, `Keep` sent and `Keep` absent; it is checked unless it is enabled and `Keep` was absent (`internal/coherence/blocks` `TestFormLocksCoherence`)

## 2. A hidden input over a bool

- [x] 2.1 A bare `value`, and a value in each branch of an `if`/`else`, on a hidden `f.Field` input over a `bool` fail generation with the message naming `value={ strconv.FormatBool(x) }`; the earlier cases (none, inside an `if`, `value?={ … }`, a row's) fail with the same message (`internal/templgen` `TestErrors`, the case `formfields`, its lines `bad.templ:29:25`, `32:25`, `33:25`, `34:47`, `36:31` and `37:79`; none for lines 30, 31 and 35)

## 3. Docs

- [x] 3.1 `docs/formfields.md` says which `disabled` a checkbox with `checked` takes, the way out for a call, and the hidden input's bare and empty `value` (the checkbox row and the hidden paragraph of the page; no test)
