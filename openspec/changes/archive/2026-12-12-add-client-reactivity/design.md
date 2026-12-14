# Design

## Context

Builds on `use-templ` (templates in templ, vocabulary in `rx` for dot
import, post-pass translating marker arguments). The user chose the feature
set; everything below about names, formats and semantics was decided without
the user **(unreviewed)**. A research report on Svelte 5.60 and Solid 2.0
(2026-12-12) is the basis; its findings are summarized where they shaped a
decision.

## Goals / Non-Goals

**Goals:** each feature works on HTML the server already rendered; the first
render needs no JavaScript to be correct; every expression involved still
runs on both sides with the same result.

**Non-Goals:** creating elements in the browser; per-field reactivity inside
a struct; optimistic updates.

## Decisions

### 1. Derived values are expressions, evaluated eagerly on the server

`Derived(ctx, expr)` returns a read-only value with `Get()`. On the server
`expr` is evaluated once, as written, which is all a single render needs. The
post-pass rewrites the call to carry the expression's reference and captures.
In the browser it is a lazy, cached computation that notifies its readers
only when its value changed, as `$derived` and `createMemo` do.

Wire: a derived value captured by another expression is the entry
`[id, "=", REF, PAYLOAD]`. Its capture code is `s`: translated code only
calls `get()`.

### 2. Effects have a watched expression and a function

Svelte's `$effect` tracks whatever the function happens to read, runs once at
start, and loses tracking after an `await`; its documentation calls it an
escape hatch. Solid 2 split effects into a tracked compute phase and an
untracked apply phase. That form fits here: `Effect(expr, func(v T) { ... })`.

- The expression is tracked; the function is not, so an effect cannot loop by
  reading what it writes.
- The function is not called at start: the server rendered the page from the
  same state. It is called when the expression's value changed.
- The function may call procedures. Calls of one effect do not overlap; while
  one waits, later changes collapse into one more call with the latest value.
- On the server the function never runs; the watched expression is evaluated
  once at render, and a failure there fails the render, like a reactive
  text.

Wire: the comment `<!--ts! REF_COMPUTE REF_APPLY [captures, captures]-->`,
rendered by `@Effect(...)` where it stands.

### 3. Class and style toggles own their attribute

HTML allows one `class` attribute per element, so a toggle cannot be added
beside a static `class="..."`. `Class(static, name, cond, ...)` renders the
whole attribute (the static part plus the names whose condition is true) and
one marker per condition, kind `c`. `Style(static, property, value, ...)`
does the same for `style` with kind `y`; the server passes the result through
templ's style sanitizing.

The value of a `Style` property is often a number with a unit:
`Format(pct.Get()) + "%"`. Translating `Format(x)` and a string
concatenation with it inside a reactive expression is being added to the
translator; the `Style` scenario that uses it is not accepted yet.

### 4. One binding marker

`Bind(signal)` needs no expression and so no translation. It renders the
field's current state (`value` or `checked`) and `data-ts-model="PAYLOAD"`.
The runtime decides by element type and the signal's type code. Text that
does not parse as the signal's number type leaves the signal unchanged.
`BindGroup(signal, value)` is the radio form. The signal is the source of
truth: at start the runtime writes it into every bound field, also a
`textarea` and a `select`, whose content the server cannot set through an
attribute. What the author writes there shows only before the runtime starts
or without JavaScript, and should agree with the signal's initial value.

### 5. Pending and failure are state of the procedure

`save.Pending()` and `save.Failed()` are read like signals. On the server
they are `false` and the empty string. In the browser there is one state per
procedure and page: `Pending()` is true while at least one call is under
way; `Failed()` holds the short text of the most recent failed call and is
cleared by a success, not when a call starts, so a message does not flicker
during a retry. This is the smallest form of Solid's `isPending` and
Svelte's `$effect.pending()` that needs no boundary component.

## Risks / Trade-offs

- [Effect not run at start] Differs from Svelte and Solid. → Named in the
  documentation; an option can be added if a use appears.
- [`Class` and `Style` take the static part as an argument] Reads less
  naturally than `class="card"`. → Forced by HTML; templ's own conditional
  class syntax has the same shape.
- [Whole-value signals for structs] A change to one field re-runs every
  reader of the signal. → Correct, only not minimal; stores are later.
- [Reactive style values are restricted to simple values] Letters, digits,
  space and `. % # + _ -`, at most 200 characters; functions such as
  `url(...)`, `rgb(...)` and `calc(...)` cannot be reactive values, and a
  reactive `style` attribute is refused. → Closes the paths through which a
  style value could load a resource or break out of its declaration; put
  functions in the constant static part (never `url(`), or toggle a class.
- [A simple style value can still cover the page] `0 0 0 9999px red` is a
  simple value. A template that binds user-influenced data to `box-shadow`,
  `outline`, `border`, or to a custom property its stylesheet uses there,
  lets that data cover the page. No script can be reached that way. → Bind
  such properties to values the application chose, not to user data.
- [Form controls named like DOM properties] Inside sanitized user HTML, a
  form control or image named like a property of a DOM node (`attributes`,
  `firstChild`, `nextSibling`, `querySelector`) must not make the runtime skip
  markers, bind one twice or fail to start. → Handled; hardening is in
  progress (task 1.7).
- [Cached HTML shares one token] HTML that is cached and served to many
  visitors carries the one token of the render that made it, so every visitor
  of the cache shares it. A visitor whose page holds user HTML cannot guess
  the token from outside, but the token is no longer per visitor. → Do not
  cache pages that carry markup from untrusted users, or render them per
  request.
- [One goroutine per render] A render runs on one goroutine; identities and
  the token are not guarded for concurrent use. → Documented.
- [Class names restricted] ASCII letters, digits and `_ - : / . [ ] %`, not
  starting with a digit. → Covers utility-class names; others are refused
  rather than escaped.
