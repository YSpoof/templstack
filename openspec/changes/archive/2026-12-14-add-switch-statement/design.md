# Design

## Context

`internal/transpile/stmt.go` translates the statements of function literals
and package function bodies one by one; a statement without a case is
refused through `describe` ("switch statement is not supported in a reactive
expression"). `==` is translated by `operator` (`===` on the four scalar
kinds, `int` being a `BigInt`) and `structEqual` (`$.equal` on comparable
structs). `order.go` checks each maximal expression of a statement for an
evaluation order Go leaves open.

## Goals / Non-Goals

**Goals:** the expression switch with Go's semantics, in the translator's
output style, in every place statements are translated.

**Non-Goals:** `fallthrough`, the type switch, labels, `goto`.

## Decisions

1. **JavaScript `switch (true)` with one boolean per case.** Each Go case
   becomes `case <c1> || <c2>:` where each `ci` is the translator's own
   `tag == value` (`(switch$ === v)` or `$.equal(switch$, v)`), or the
   condition itself in a tagless switch, followed by the case's block and
   `break;`. JavaScript compares `true === <boolean>`, so the result of the
   translator's `==` decides, never JavaScript's `===` on the values: structs
   compare by `$.equal`, and a mismatch of representations cannot arise.
   JavaScript evaluates case expressions in source order until one matches,
   skipping `default`, and runs `default` only after every case failed,
   wherever it stands: Go's rule. `||` evaluates the values of one case
   left to right and stops at the first match. `break` in a case ends the
   JavaScript switch, as in Go, and `continue` continues the enclosing
   loop, so neither needs rewriting.
   - Alternative: `switch (tag)` with `case v:` per value: JavaScript's
     `===` does not compare structs by value. Rejected.
   - Alternative: an if/else-if chain: `default` in the middle has to move
     to the end, and `break` inside it would end an enclosing loop, so it
     needs a labelled block and rewritten `break`s. Rejected as less simple.
2. **Tag in a temporary.** `{ let switch$ = <tag>; switch (true) { ... } }`
   evaluates the tag once, before any case, even when a case value changes
   a variable the tag reads. `switch$` comes from `fresh`, like `range$`,
   and cannot meet a Go name. The init statement stands in the same block,
   which limits its scope as Go does (as `ifStmt` does).
3. **Each case value is its own unit for the order check**, as each is
   evaluated alone, after the previous one; the tag is one unit too.
4. **Refusal messages** keep the translator's form, `<construct> is not
   supported in a reactive expression`, and add the rewrite after `; ` as
   the float product messages do:
   `fallthrough is not supported in a reactive expression; repeat the
   statements or use one case with several values` and `type switch
   statement is not supported in a reactive expression; switch on a value
   instead, or use if statements`.

## Risks / Trade-offs

- [A case body ending in `return` is followed by an unreachable `break;`] →
  harmless; it keeps the emitter free of control-flow analysis.
