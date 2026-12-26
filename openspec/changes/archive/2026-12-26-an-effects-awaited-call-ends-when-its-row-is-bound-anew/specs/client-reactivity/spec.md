## MODIFIED Requirements

### Requirement: A keyed timer
`ui.AfterKeyed(key, d, fn)` SHALL run its function once, `d` after the last
call with the key from any handler of the page; an `Effect` or a trigger its
content runs again shares the key within its part of the page. Leaving the
page or releasing the part SHALL cancel it. A keyed row of a block's `for`
bound anew whose `Effect`s' runs go on (`browser-runtime`,
"Runs the new content starts again stop at the call") is not released for them:
their keys stay with the row and their pending timers SHALL run.

#### Scenario: Three handlers, one timer
- **WHEN** `on.Wheel` and `on.KeyDown` handlers call `ui.AfterKeyed("hold", 3*time.Second, fn)` 2 s apart
- **THEN** `fn` runs once, 3 s after the second call

#### Scenario: A key shared across a re-bind
- **WHEN** one `Effect` of a row calls `ui.AfterKeyed` with a key, the row is bound anew, and another `Effect` of the row calls it with the same key before the delay ends
- **THEN** only the second function runs

### Requirement: Dispatching from an Effect
`Dispatch` in the function of an `Effect` SHALL dispatch its event, as in a
handler, from the element the effect's marker stands in, and in an
`on.SizeChange` handler from that trigger's element, with the limits of a
handler's `Dispatch`. In the handler of a trigger (`on.SizeChange`,
`on.Mount`) and in the function of an `Effect` that is still running after an
update removed its element while it awaited, the event SHALL start where it
does for any handler: at the first node still in the document of the path the
element had when the run started (the effect's element is the one its marker
stands in); an element still connected, or moved elsewhere in the document,
dispatches itself. Such a function is still running when it awaits something
else than a procedure call, a stream, `ui.CopyText` or a resource read, or
when the update did not release the effect's part of the page. One that awaits
one of those four stops there when the removal releases that part, as for a
row removed or a block's content bound anew outside a row rendered one by one
(`browser-runtime`, "Runs the new content starts again stop at the call"), and
dispatches nothing.

#### Scenario: Event from an Effect
- **WHEN** `<main>` holds `@Effect(status.Get(), func(s string) { Dispatch("app:status", s) })` and binds `on.Event("app:status", fn)`, and `status` changes to `done`
- **THEN** the handler of `<main>` reads `done` from `e.Detail()`, and a listener of the window gets the event too

#### Scenario: An Effect whose element was replaced
- **WHEN** an `Effect`'s function awaits a plain promise and then dispatches `app:status` with `done`, and meanwhile the list item holding the effect's element is swapped out of the document, the effect's part not released
- **THEN** the event starts at the element's old parent: the list and the document hear `done` (`browser/test/dispatch.replaced.test.mjs`: `an Effect whose element was replaced during the await dispatches from its old parent`)

#### Scenario: An Effect whose element is still connected
- **WHEN** the same function awaits and nothing replaces its element
- **THEN** the element, the list and the document hear it, in that order (`browser/test/dispatch.replaced.test.mjs`: `an Effect whose element is still connected dispatches from it`)

#### Scenario: A trigger with values whose element was removed
- **WHEN** an `on.SizeChange` handler awaits and the element's row is removed from the list, and the handler then dispatches `app:sized` with `20`
- **THEN** the list and the document hear it `20` (`browser/test/dispatch.replaced.test.mjs`: `a trigger with values whose element was removed during the await dispatches from its old parent`)

#### Scenario: A trigger without values whose element was removed
- **WHEN** an `on.Mount` handler awaits and the element's parent list is removed from `main`, and the handler then dispatches `app:mounted`
- **THEN** `main` hears it (`browser/test/dispatch.replaced.test.mjs`: `a trigger without values whose element was removed during the await dispatches from its old parent`)
