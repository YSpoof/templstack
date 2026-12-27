## 1. A stopped click keeps the link's history kind

Node cases are in `browser/test` `stoppedEventsMore.test.mjs`, Chrome's in
`internal/browsercases` `choice_e2e_test.go`.

- [x] 1.1 A replacing link whose click the document or the link stops replaces the entry, with and without precommit handlers (`api: a replacing link whose click a listener of the document stops replaces the entry, in place`, `... of the element ...`, `api: without precommit: ...`; Chrome `TestReplacingLinkStoppedOnTheDocument` `replacing`)
- [x] 1.2 A link to the entry a pending back reached, its click stopped, adds an entry after it (`api: a link to the entry a pending back reached, its click stopped on the document, adds an entry after it`, `... on the element ...`; Chrome `TestReplacingLinkStoppedOnTheDocument` `reached`)
- [x] 1.3 The leave guard asks once (`api: a replacing link whose stopped click a leave guard refuses asks once and stays`)
- [x] 1.4 Without `sourceElement` a click stopped on the document is followed, one stopped on the link is the browser's (`api: without sourceElement a replacing link whose click a document listener stops replaces the entry`, `api: without sourceElement a link whose click a listener of its own stops is left to the browser`, the same with `a replacing link`)
- [x] 1.5 Without the Navigation API the browser loads the document (`history: a link whose click a document listener stops is left to the browser`; Chrome `TestReplacingLinkStoppedOnTheDocument` on the History driver)

## 2. A navigation the page cancelled is left alone

- [x] 2.1 A cancelled link, plain or replacing, is not followed (`api: a link whose navigation the page's own navigate listener cancelled is not followed`, `api: a replacing link ...`)
- [x] 2.2 A cancelled back is left alone (`api: a back to an entry of the page on screen the page's own navigate listener cancelled is left alone`, `api: a back to an entry that loads as a document ...`)
- [x] 2.3 A cancelled navigation does not take an aborted one's place (`api: a pending back that a navigation the page cancelled aborted loads the page the address shows, as after Stop`)

## 3. Docs

- [x] 3.1 `docs/runtimeevents.md`: no test, read against the code
