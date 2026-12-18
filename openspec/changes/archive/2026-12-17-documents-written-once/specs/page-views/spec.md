# Spec Delta

## ADDED Requirements

### Requirement: A statement's stop is classed by the statement
`-explain=all` SHALL give the stop of a `{{ }}` statement the browser cannot run
the class `stmt`, whatever the statement reads: a call made for its effect and
an assignment of two values from one expression. A statement that assigns an
expression which reads `ctx` outside a call of the framework SHALL be classed
by the ctx rule, `ctxRead`, which the rule's message takes first.

#### Scenario: Three statements
- **WHEN** a page holds `{{ touch(1) }}`, `{{ a, b := two() }}` and `{{ n = one(ctx) }}`
- **THEN** the stops are of classes `stmt`, `stmt` and `ctxRead`, the first two with `has a {{ }} statement the browser cannot run: calls touch for its effect` and `a, b := two() takes two values from one expression, which a template cannot`
