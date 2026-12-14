# Design

## Context

`browser/wire.js` keeps one state per procedure name and page
(`sharedProcedure`): a count of calls under way behind `Pending()`, and the
short text of the last failure behind `Failed()`. Every `Call` sends its own
request; answers reach their handlers in whatever order they arrive. A call is
aborted only when the part of the page its handler belongs to is released
(the owner's abort signal); it then rejects with an error marked `disposed`,
which `reportFailure` in `browser/bind.js` does not report. A redirected call
rejects with an error marked `redirected`, likewise unreported
(`add-redirects`, decision 7).

The payload entry of a procedure capture is its name: the expression table
gives the descriptor `p` (`internal/render/payload.go`, `captureEntry`). The
translator does not see how a procedure was declared, only its Go type, so it
cannot carry a policy; the payload, written by the server from the registered
procedure, can.

## Goals / Non-Goals

**Goals:** a policy chosen once, where the procedure is declared; the four
behaviours a handler needs (overlap, drop, latest, queue); a handler that
stops quietly when its call is dropped or replaced; the same names on both
sides, pinned by a table; no change for existing procedures, on the page or
on the wire.

**Non-Goals:** per-argument keys, debouncing or throttling, server-side
enforcement, cancelling the server function of a replaced call.

## Decisions

### 1. API: a typed constant as variadic last argument

```go
type CallPolicy int

const (
	Overlap CallPolicy = iota // default: calls overlap
	Drop                      // a call while one is under way does nothing
	Latest                    // a new call aborts the earlier one
	Queue                     // calls run one after another
)

func NewProc1[A, R Value](name string, fn func(cx *Cx, a A) R, policy ...CallPolicy) Proc1[A, R]
```

Reason: existing declarations compile unchanged, and the policy reads at the
declaration. More than one policy, or a value outside the four, panics at
start-up with the procedure's name.

`Latest`, not `Replace`: `ui.Replace` is the navigation call of
`add-redirects`. `Overlap` is exported so that documentation and code can name
the default.

Alternatives rejected: an options struct (heavier for one field); a method
such as `ui.NewProc1(...).Drop()` (the value is stored in a package variable,
and a method returning a copy reads like a mutation); a separate constructor
per policy (sixteen names).

### 2. Per procedure and page

One policy state per procedure name and page, as `Pending()` is. Reason: it
covers the double click and the search box, needs no equality of encoded
arguments, and matches what `Pending()` already shows. A delete button per
row with `ui.Drop` therefore drops a click on row 2 while row 1's delete is
under way; such a procedure keeps `ui.Overlap` (open question 1).

### 3. Behaviour of each policy

| Policy | A call while one is under way | `Pending()` | `Failed()` |
| --- | --- | --- | --- |
| `Overlap` | sent at once; both answers reach their handlers | true while any is under way | set by every call |
| `Drop` | not sent; its handler stops at the `Call` | true while the first is under way | untouched by the dropped call |
| `Latest` | sent at once; the earlier request is aborted and its handler stops at its `Call` | true until the latest ends | set by the latest call only |
| `Queue` | waits until every earlier call has ended, then sent | true while any is under way or waiting | set by every call |

- `Queue`: a failed call does not stop the calls behind it. A call that
  answers with a redirect drops every call waiting behind it (the page is
  about to change; sending them would act on a page the visitor left). A call
  waiting in the queue whose page part is released is not sent.
- `Latest`: the earlier request is aborted with `fetch`'s abort signal. The
  server may already have run the function, or may still run it to its end:
  aborting closes the connection, which cancels the request's context, but a
  function that does not watch `cx.Context()` finishes anyway. Only its
  result is ignored. The documentation says this plainly.
- A redirect answer of a call that was replaced in the meantime is ignored,
  as its result is.

### 4. What the handler sees

A dropped or replaced call rejects with an error that stops the handler at
the `Call`: the statements after it do not run, nothing is logged, and
`Failed()` does not change. The error carries `disposed: true`, which is
the flag `reportFailure` in `browser/bind.js` already treats as "stopped, not
failed"; its message says "dropped" or "replaced". No flag of its own: nothing
would read it.
Reason: `bind.js` belongs to other changes now; reusing the flag keeps this
change out of it (open question 2).

An effect function that calls a procedure stops the same way.

### 5. Wire form

The payload entry of a procedure capture is:

- `"name"` for `ui.Overlap`: the form of today, so existing pages are byte
  for byte the same;
- `["name", "drop" | "latest" | "queue"]` otherwise.

The browser refuses any other form, `["name", "overlap"]` included (one form
per meaning), and a page whose entries give one name two policies (the
binding with the second is skipped and reported). Reason: the payload is
written by the server from the registration and cannot be forged on a page
with a token, and the translator, which writes the descriptor, does not know
the policy.

`render.ProcPolicy(name) string`, set by `ui` like `render.ProcOf`, gives the
wire name, `""` for the default; `captureEntry` writes the pair when it is
not empty. `rx/ref`'s capture check is untouched: the descriptor stays `p`.

### 6. One table

`browser/testdata/procedures.json` holds `policies`: wire names with their
verdict. The Go test checks that the valid ones are exactly the wire names of
`Drop`, `Latest` and `Queue`; the node test checks the runtime's
`isPolicy`. Unknown keys fail on both sides. A new file, not keys in
`names.json`, so that three readers of that file stay untouched.

### 7. Browser structure

`browser/policy.js` (new) holds the entry parser and the gate of one
procedure: `begin(ownerSignal)` returns a turn with the signal for the
request, a promise to wait for (queue), `stopped()` and `end()`; it throws the
stop error for a dropped call. `sharedProcedure` in `browser/wire.js` asks the
gate before it counts a call as pending. `wire.js` grows by a few lines.

## Risks / Trade-offs

- [Policy taken for a guarantee] `ui.Drop` on a payment does not stop a
  second payment from another tab or a script. → `docs/security.md` and the
  doc comment say the server must enforce what must not happen twice
  (an idempotency key, a database constraint).
- [Replaced call still runs] A replaced search costs the server its work. →
  Documented; the function can watch `cx.Context()`.
- [Older runtime on an open page] A page rendered by a new server with a
  runtime of an older build reads `["pay","drop"]` as a malformed name and
  skips the handler. → Pages and runtime come from one build; a deploy
  reloads pages through the build check of navigation.

## Migration Plan

Additive. Nothing to regenerate.

## Open Questions

1. **Per-argument policy.** Recommendation: not now. Per procedure covers the
   cases in the brief; a later `ui.DropSame` keyed by the encoded arguments
   can be added without breaking this.
2. **The stop flag.** Recommendation: when `bind.js` is free, its owner
   renames the checked flags to one `stopped` flag that `disposed`,
   `redirected`, `dropped` and `replaced` set; until then this change sets
   `disposed: true`.
3. **A limit on the queue.** Recommendation: none. Calls enter the queue only
   from the visitor's events; a limit would add a failure the handler cannot
   act on.
