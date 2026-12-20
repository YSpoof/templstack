# Tasks

## 1. A form's select, textarea and fields after a failure

- [x] 1.1 A select marks the first option holding the text sent, as sent, whatever the field's type: a `bool`'s `false` and `on`, an `int`'s text (`internal/templgen/pagetest` `TestFormSelectMarksTheTextSent`; `browser/test/boundSelect.test.mjs`: `a form's select over a bool or an int marks the option of the text sent, as sent`)
- [x] 1.2 A field the submission did not send keeps the author's `selected`; one sent empty marks the option of the empty text; one sent with a text no option holds marks none, the author's off (`internal/templgen/pagetest` `TestFormSelectKeepsTheInitialOfAFieldNotSent`; `browser/test/boundSelect.test.mjs`: `a form's select keeps the author's selected for a field not sent; a sent text no option holds marks none`)
- [x] 1.3 The first render, a text no option holds and a text sent keep the earlier behaviour (`internal/templgen/pagetest` `TestFormSelectShowsWhatWasSent`; `rx/ref` `TestOptionInitialRef`, `TestFormFieldSelectAndTextarea`)
- [x] 1.4 A textarea's text that starts with a line break is written with one more line feed in front, from a form and from a binding, on both sides (`rx/ref` `TestBoundTextRefKeepsTheFirstLineBreak`; `browser/test/boundSelect.test.mjs`: `a textarea's content that starts with a line break gets one \n in front, as BoundTextRef writes it`; `internal/coherence/blocks` `TestFormSelectsCoherence`)
- [x] 1.5 After `ui.Again` a field sent shows its value, zero included, in a text input, a select, a checkbox or radio and member `o`; a field not sent shows nothing for the zero value and a select keeps the author's option (`internal/render` `TestAgainShowsAFieldSentAtItsZeroValue`; `ui` `TestAgainShowsTheFieldsSent`; `internal/templgen/pagetest` `TestFormSelectAfterAgain`)
- [x] 1.6 A block in the browser writes what the server writes for each of these (`internal/coherence/blocks` `TestFormSelectsCoherence`)
- [x] 1.7 A field written as a password input and as a control that shows what was sent panics naming the form and the field, in either order and in any row (`rx/ref` `TestFormFieldRefusesAPasswordWrittenTwice`)
- [x] 1.8 A render key's value and a request-seeded `State` in the table cannot break out of its comment (`rx` `TestRenderKeyHostileValueInTheTable`)

## 2. Each position of the kept State is judged alone

- [x] 2.1 A note under a condition before a search never gives its text to the search; each position is judged alone; a list of another length voids no other position; the note names the `State` whose place moved (`browser/test/navigate.keepState.entries.test.mjs`: all four tests)
- [x] 2.2 After a navigation the moved `State` start again and the others are kept, said once in development, under both drivers and in a view (`browser/test/navigate.keepState.test.mjs`: `History: when the region's States moved the moved ones start again, said once in development`, `Navigation API: ...`; `browser/test/navigate.keepState.view.test.mjs`: `a view's region whose States moved starts the moved ones again, said once in development`)
- [x] 2.3 A component value chosen by code starts its `State` again and the counter is kept (`browser/test/navigate.keepState.places.test.mjs`: `History: a component value chosen by code declares its State at another site: that State starts again, the counter is kept, said once in development`, `Navigation API: ...`, `a view: ...`)
- [x] 2.4 A shard asks once only for a kept value that differs from what the region rendered; a view's island loads once with the values it shows (`browser/test/navigate.keepState.shardArgs.test.mjs`; `browser/test/navigate.keepState.shard.test.mjs`)

## 3. Which State is keepable

- [x] 3.1 Each `State` is classified by its seed, with its site, on the server and in the view (`internal/templgen` `TestStateSeedKeys`, `testdata/statekeys`)
- [x] 3.2 A `State` made by a Go function or in a function literal is never kept (`internal/templgen` `TestStateMadeByGo`)
- [x] 3.3 Each `if`, `for`, `switch` and type switch that holds a `State`, a component call, the children or a component value says so to the render (`internal/templgen` `TestVaryingStructures`)
- [x] 3.4 A `State` the browser does not follow where it is read is unknown on both sides (`internal/templgen` `TestStateUsesFollowed`)
- [x] 3.5 The site hashes the package's import path (`internal/templgen` `TestStateSiteByImportPath`)
- [x] 3.6 The view's list equals the server's, and the keepable `State` of `KeepSites` and `KeepServer` are as written (`internal/coherence/pages` `TestPagesCoherence`, `/keepsites?page=2`, `TestKeepSitesEntries`, `TestKeepServerEntries`)
- [x] 3.7 In a clicked-through page, a note before a search never lands in it and rows whose `State` a Go function makes carry nothing over (`browser/e2e/freshload` `TestFreshLoad`: pages `docs` and `shelf`, with the pages of earlier changes: 154 passing steps)

## 4. Docs

- [x] 4.1 `docs/formfields.md`, `docs/bindings.md`, `docs/security.md` ("What reaches the browser") and `docs/urlstate.md` ("Render keys") describe the above (no test: documentation)
