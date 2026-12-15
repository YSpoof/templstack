# Design

## Context

A form is `ui.Form[T]{name}`; its state is keyed by name everywhere: the
server's `FormOutcome`, the capture `[NAME, ERRORS]`, the signal table's
form entries, and the browser's `ctx.forms`. A list whose rows each hold the
same form shares one state.

## Goals / Non-Goals

Goals: per-instance state with a key chosen by the author; keyless forms
byte for byte as before. Non-goals: a key the server trusts; a new way to
declare forms; changing "Rows" (one submission holding all rows).

## Decisions

1. `Form[T]` becomes `struct{ name, key string }`; `At` returns a copy with
   the key. The key rule (1 to 128 bytes, valid UTF-8, no control
   character) is `render.ValidFormKey`, shared by `At` and the request check.
2. One hook, `render.FormOf(c) (name, key string, ok bool)`, set by
   package ui, returns a form value's name and key; its one caller outside
   the form code (`rx/ref/captures.go`) ignores the two strings.
3. Request: `_key` after `_form` in the action (`render.FormAction`) and in
   the runtime's URL (`withForm`); `WithoutFormQuery` drops `_key` too, so a
   page rendered again for a keyed submission writes clean actions and the
   default destination carries no key. `checkForm` answers 400 for an empty,
   repeated or invalid `_key` once `_form` named a form.
4. `cx.FormKey()` reads the checked `_key` of the request of a form's
   function; `""` elsewhere. Defined in `ui/form.go`, no new `Cx` field.
5. `FormOutcome` gains `Key`; `FormOutcomeOf(ctx, name, key)` matches both.
6. Wire: marker `[NAME, LIMIT, KEY]` (LIMIT 0 when URL-encoded), capture
   `[NAME, KEY, ERRORS]`, table entry `[NAME, KEY, ERRORS]`, table reference
   `[NAME, KEY]`. Keyless forms keep `[NAME]`/`[NAME, LIMIT]`, `[NAME,
   ERRORS]` and `NAME`. Lengths, and the type of the second member, tell
   them apart in every reader.
7. Browser: `ctx.forms` is keyed by the name for a keyless form and by
   `JSON.stringify([name, key])` for an instance (a name never starts with
   `[`). Everything per form today (pending, failed, errors, controller,
   progress) is per instance from that key alone.
8. uitest: `Client.Submit` takes the form value; `f.At(k)` is a form value,
   so the target carries `_key`. `Answer.FormErrors` reads the answer of
   that one submission and needs no change.

## Risks / Trade-offs

- The key is visible and forgeable: documented as input; it only selects
  which instance shows an outcome.
- A page URL that already held `_key` writes actions without it: no page
  used `_key` before (`_`-prefixed query keys are the framework's).
