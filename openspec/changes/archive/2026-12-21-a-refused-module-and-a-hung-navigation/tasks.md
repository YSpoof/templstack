# Tasks

## 1. A link to the current entry's address replaces it

- [x] 1.1 A link to the address of the application's own current entry replaces it, under both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to the address of the application's own current entry replaces it`, `api: ...`)
- [x] 1.2 The replacement writes the mark alone and keeps the entry's place: index 1 for an entry the application pushed, 0 for one made in place (`browser/test/navigate.sameEntry.test.mjs`: `history: the entry the application pushed with an object state, replaced by a link, keeps none of its state and its place`, `...with a string state...`, `...the runtime's, with the application's members...`, `...the application made in place, its state cleared...`)
- [x] 1.3 `ui.BackOr` goes back from a replaced application entry, typed back (`browser/test/navigate.sameEntry.test.mjs`: `history: backOr from a replaced application entry goes back, typed back`)
- [x] 1.4 During a pending back a link to the current entry's address adds an entry, the runtime's entry and the application's (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to the address of the runtime's entry of another page during a pending back to it adds an entry`, `...the application's entry...`)
- [x] 1.5 An address's note stays not pushed: index 0 and no back from the first entry (`browser/test/navigate.sameEntry.test.mjs`: `history: the first entry cleared in place, then pushed at its address: a link to its address keeps index 0 and backOr does not go back`, `...at a fragment of its address...`, `...unmarked at load, then pushed at its address...`)
- [x] 1.6 A `ui.Replace` of URL state keeps the place of a pushed entry (`browser/test/navigate.sameEntry.test.mjs`: `history: ui.Replace of URL state on a pushed application entry keeps its place`)
- [x] 1.7 The "known difference" scenario of `2026-12-21-same-address-links-are-tested` is removed by MODIFIED "Query pairs are compared by key" (`url-state`) and the application's entry is a scenario of "Link to the page already shown" (`client-navigation`) (`openspec validate --all`)
- [x] 1.8 "History state is not destroyed" says the replacement writes the mark alone (`browser/test/navigate.sameEntry.test.mjs`: the four `keeps none of its state and its place` tests)

## 2. A navigation's preparation has a time limit

- [x] 2.1 A code module that never loads: the destination loads as a document at 30 s, not before (`browser/test/navigate.limit.test.mjs`: `history: a destination whose code module never loads loads as a document after the limit`, `api: ...`, `api without precommit: ...`)
- [x] 2.2 A preparation that settles in time swaps in place and leaves no timer, nor listener (`browser/test/navigate.limit.test.mjs`: `history: a preparation that settles before the limit swaps in place and leaves no timer`, `history: the limit's abort listener goes once the preparation settles`)
- [x] 2.3 A newer navigation ends the wait at once and leaves no timer (`browser/test/navigate.limit.test.mjs`: `history: a second click during the wait wins at once; the first leaves no timer`, `api: a second navigation during the wait wins at once; the first leaves no timer`, `api without precommit: ...`)
- [x] 2.4 The address a redirect reached is the one loaded (`browser/test/navigate.limit.test.mjs`: `history: a redirect followed in place to a destination that hangs loads the redirect's destination as a document`, `api: ...`, `api without precommit: ...`)
- [x] 2.5 A form's `POST` is never sent again (`browser/test/navigate.limit.test.mjs`: `history: a form's redirect whose destination never answers loads the destination as a document, never a second POST`, `api: a form's redirect whose destination hangs ...`, `api without precommit: ...`)
- [x] 2.6 A replacing navigation replaces; a back reloads the entry reached without adding one (`browser/test/navigate.limit.test.mjs`: `history: a replacing link whose destination hangs replaces the entry with the document load`, `history: a back to an entry whose page never loads its code loads that entry as a document after the limit`, `api: a back to an entry whose page never loads its code reloads that entry after the limit`, `api: a replacing navigation whose destination hangs replaces the entry with the document load`)
- [x] 2.7 A taken prefetch whose view never loads (`browser/test/navigate.limit.test.mjs`: `a taken prefetch whose view module never loads: the destination loads as a document after the limit`, `...: a second click wins at once and the first leaves no timer`)
- [x] 2.8 The abandoned preparation is aborted and swaps nothing later (`browser/test/navigate.limit.test.mjs`: `history: after the limit's document load, a late answer of the view's request renders nothing`)
- [x] 2.9 A page restored from the back-forward cache drops the pending limits (`browser/test/navigate.limit.test.mjs`: `history: a page restored from the back-forward cache drops the limit of a pending preparation`)

## 3. A refused code module does not reload the page

- [x] 3.1 The two probes: build probe that tells nothing reloads, nothing more asked (`browser/test/runtime.gone.test.mjs`: `a code module that fails at start-up: the build probe gets no answer`, `...: the build probe names another build`, `...: the build probe names no build`)
- [x] 3.2 A module that answers 2xx or 5xx, or whose probe gets no answer, reloads (`browser/test/runtime.gone.test.mjs`: `a code module that fails at start-up: the module answers 200: a transient failure`, `...: the module answers 503: a failing gate`, `...: the module's probe gets no answer`)
- [x] 3.3 A module refused with 401, 403, 404 or a redirect: no reload, unbound, one error that names the module, `csr=false` and the docs page (`browser/test/runtime.gone.test.mjs`: `a code module that fails at start-up: the module answers 401`, `...: the module answers 403`, `...: the module answers 404`, `...: the module's address redirects`)
- [x] 3.4 `exprs.js` failing beside it reloads without a probe (`browser/test/runtime.gone.test.mjs`: `exprs.js failing beside a refused code module reloads without a probe`)
- [x] 3.5 A navigation's or a shard's module failure sends no probe (`browser/test/runtime.gone.test.mjs`: `a code module that fails after start-up, for a navigation or a shard, sends no probe`)
- [x] 3.6 The framework's 404 under its prefix carries the build, GET and HEAD (`ui` `TestNotFoundNamesTheBuild`)

## 4. ui.FormName

- [x] 4.1 The name of a `POST` and `""` for every other request, the body unread (`ui` `TestFormNameOfRequest`)
- [x] 4.2 A gate admits a public page's own form only, and refuses another form and its upload hook there (`ui` `TestFormNameGate`)

## 5. Archive

- [x] 5.1 The change is archived and every spec validates (`openspec validate --all`)
