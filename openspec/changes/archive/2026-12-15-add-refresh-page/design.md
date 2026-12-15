# Design

## Context

See proposal.md - Why. A navigation in place (navigatePage.js) fetches,
parses and checks a page, swaps it (`show`) and binds it through the
`startPage` callback of runtime.js, which disposes the old page and starts
the new one with fresh signals. Two-way bindings live in model.js (and
keyedModel.js for fields and rows).

## Goals / Non-Goals

Goals: one fetch of the page; what the visitor entered kept where it
belongs; both drivers alike; no new server state. Non-goals: carrying state
that handlers set, values of unbound controls or optimistic layers; a view
transition for a refresh.

## Decisions

1. **One refresh for both drivers, in navigatePage.js.** The refresh is not a
   browser navigation: under the Navigation API a replace navigation would
   give the entry a new key (and its snapshot), so both drivers call the
   shared `refresh(go)` from `navigateWith({ ..., refresh })`. It reuses
   `fetchPage` (never `take`), `parsePage` and `show`, with the pending mark
   of the html element (`begin(null, null)`: no link, no leave), `skip` for
   the view transition and no `enter` or scroll. `go` is the driver's, for a
   redirect answer followed as a replace.
2. **What is carried: two-way bindings on elements with an id.** A first
   rule carried every signal whose value differed from the server's, matched
   by identity and type. An audit showed it unsafe: identities are
   positional, so when the page's shape changes (a list lost a row) the tick
   of row B lands on row C, and "delete selected" removes C; and a changed
   value also covers state code set and the server changed on purpose (a
   dialog the server closed opens again). The rule now follows the controls
   the visitor touched: model.js keeps, per page owner, each two-way binding
   (`kind`, value `code`, `current()`, `initial()`, `write(value)`); a
   binding on an element with a non-empty `id` whose value differs from its
   initial one is carried by that id. A radio group goes through its checked
   radio's id. The `id` is the author's statement of identity, stable across
   a change of shape.
3. **Where it lands, and the three-way check.** Ids are taken from each
   page's two-way bindings, and an id on more than one of them is dropped on
   both pages (said once in development): a row component with a written id
   would otherwise fan one tick out to every row. On the new page, the one
   two-way binding whose element has the id, of the same kind and value
   type, gets the value through its own write path (`input`, as the
   visitor's input), so a field or row view writes its field. It is written
   only when the new binding's initial value equals the old one's: a server
   that rendered another value changed it on purpose, and its value stays.
   A control the new page renders disabled or read-only, or a select without
   an option of the value, keeps the server's value too. Each root signal's
   server value is decoded once per collect or apply.
4. **A binding's initial value.** It is read from its signal's server value
   (`signalInfo.initial`, the wire value it was created with) through the
   binding's view (`pick`: the value, a struct's field, a row's field by
   key). A shard's new render updates the signal's server value only when it
   is not an echo of the value the request sent, so typed text echoed back
   stays the visitor's.
5. **Carried after the bind, in runtime.js.** `startPage(body, token,
   refresh)` collects the carried values from the old page (making the
   writes `Lazy` and `Debounce` fields hold back first, also text typed
   while the page was fetched), disposes it, starts the new page and applies
   them, as four visible steps.
6. **Focus by id.** Noted before the swap: the active element's id and
   selection; restored once the update after the carry is flushed
   (`whenFlushed`), through shardRequest.js's `restoreFocus`.
7. **Concurrency.** A refresh while a navigation in place is under way does
   nothing (that navigation shows a fresh page); `begin` of any navigation
   or refresh aborts the refresh under way, so the later one wins, as two
   `ui.Go` do.
8. **The brake.** A carried write or an `on.Mount` handler can call a
   procedure that answers `cx.RefreshPage` again, endlessly. As an effect
   that keeps changing what it watches (effectMarker.js), refreshes in a
   row (each starting within a second of the end of the one before) are
   slowed after five to one a second, said once in the console
   (refreshBrake.js); the
   refreshes asked for meanwhile make one, a navigation drops it, and a
   pause starts the count again.
9. **Fallbacks ask the leave guard.** An answer that cannot be shown in
   place, a failed fetch, or a refresh before navigation runs reloads the
   document through the guarded `reload()`, as a stale build does; a visitor
   who stays ends the refresh. A failure once the new body is in reloads
   without asking: the old page is gone, and staying would leave a body
   without bindings. Without navigation installed the refresh is
   the browser's reload, whose own guard asks.
10. **Answers.** procedure.js and form.js read the header; a page refresh
    replaces the answer's shard refresh. `cx.RefreshPage` is written where
    `cx.Refresh` is (`writeRefresh`): the procedure's success and the stay
    answer of a runtime submission; a redirect, the default redirect of a
    form without a stay included, wins. `refreshPage()` reports a failed
    refresh, never an unhandled rejection.

## Risks / Trade-offs

- [A bound control without an id loses what was typed] → documented: give
  the control an id; no generator warning, since a binding without an id is
  fine in general.
- [A carried shard argument costs one shard request after the refresh] →
  accepted: the server rendered that shard for its own value.
- [Values set by code into a bound control count as entered] → the rule is
  by the control's value; the three-way check keeps the server's own changes.
