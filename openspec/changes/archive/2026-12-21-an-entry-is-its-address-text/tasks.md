# Tasks

## 1. An entry is its address's text

- [x] 1.1 A link to the address on screen as written replaces the entry; the same pairs in another order, a changed followed key and a changed followed key with a fragment add one; a fragment alone is the browser's; a redirect back to the address on screen adds one: both drivers (`browser/test/navigate.sameEntry.test.mjs`: the six rows `history: a link to ...` and `api: a link to ...`)
- [x] 1.2 Back from the entry a followed key and a fragment added fetches nothing, both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: back from the entry a changed followed key and a fragment added fetches nothing`, `api: ...`)
- [x] 1.3 The fake Navigation API replaces for the URL on screen and pushes for another, as browsers do (`browser/test/navigateApiFake.mjs`, used by 1.1)
- [x] 1.4 A link to the address on screen on a page without keys is fetched and replaces the entry, History driver (`browser/test/navigate.pairOrder.test.mjs`: `history: a link to the address on screen as written is fetched and replaces the entry`)
- [x] 1.5 Two application entries whose pairs differ only in order keep their own notes (`browser/test/navigate.notes.test.mjs`: `history: two application entries whose pairs differ only in order keep their own notes`)
- [x] 1.6 In Chrome a link that changes a followed key and adds a fragment is fetched and adds one entry; back shows the page before without a fetch, both drivers (`browser/e2e` `TestSameEntryInTheBrowser`, subtests `api` and `history`)
- [x] 1.7 `docs/navigation.md` and `docs/urlstate.md` say the same: no test, read against the code

## 2. Prefetch claims

- [x] 2.1 A press does not take the slot of a claimed prefetch; once the claim is released without a take it aborts it (`browser/test/prefetch.claimRoom.test.mjs`: `a press does not take the slot of a prefetch a navigation claimed`, `a press makes room by aborting a prefetch whose claim was released without a take`)
- [x] 2.2 A claim finds the prefetch kept under the address the server answers; its take gets it after a forgetting and keeps its slot (`browser/test/prefetch.claimRoom.test.mjs`: `a claim finds the prefetch kept under the address the server answers; its take gets it after a forgetting and keeps its slot`)

## 3. The text of an option of a bound select

- [x] 3.1 A text that calls something is refused with the way out; one without a call (`prefix + c.Name`, `names[i]`, `*p`, `string(cats[i].Kind)`, `prefix + "-" + names[i+1]`) is accepted and marked (`internal/templgen` `TestErrors` case `boundselect`, lines `bad.templ:19:13`, `20:13`, `22:13`, `23:13`; `TestGolden` case `boundselect`, `selects.templ` `Expressions`)
- [x] 3.2 The option whose text the signal holds is marked selected, on the server and in the browser alike (`internal/coherence/blocks` `TestOptionTextMarks`, `TestBlocksCoherence` case `OptionTexts`)
- [x] 3.3 A receive or a function literal inside an operand is not twice safe (`internal/templgen` `TestTwiceSafe`)

## 4. Form controls

- [x] 4.1 A radio and a checkbox with `Field` whose `checked` is `checked?={ cond }` or inside an `if`: first render, another form's failure, a failure that sent and one that did not send the field (`internal/coherence/blocks` `TestFormCheckedCoherence`; `internal/templgen` `TestGolden` case `formfields`, `fields.templ` `Checked`)
- [x] 4.2 A hidden `Field` input over a `bool` with `value=""` is refused; with `Bind` of a `bool` signal it is refused (`internal/templgen` `TestErrors` case `formfields`, lines `bad.templ:38:34`, `40:25`)
- [x] 4.3 A hidden `Field` input over a `bool` whose value is bound (string signal) or reactive (`Attr("value", …)`) is accepted (`internal/templgen` `TestGolden` case `formfields`, `fields.templ` `Bound`)
- [x] 4.4 `docs/bindings.md` and `docs/formfields.md` say the same: no test, read against the code
