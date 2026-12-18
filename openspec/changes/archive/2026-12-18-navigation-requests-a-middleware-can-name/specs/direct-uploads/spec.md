## MODIFIED Requirements

### Requirement: Abort
An abort request SHALL carry 1 to 1000 tokens, one per value a submission
can carry, else 400. `Abort` SHALL run once for each distinct token that
opens as a begun token of the form's instance, in order; one that does not
open SHALL be skipped, a panic logged and the rest run. The answer SHALL be
204, whatever `Abort` does: a `cx.Fail` or a `cx.Redirect` in it SHALL change
nothing and SHALL NOT be logged, and the `Abort` of every later token SHALL
still run. `Abort` SHALL never run for a stored token, but MAY run for an
upload already completed, whose begun token still opens.

#### Scenario: Mixed tokens
- **WHEN** an abort request carries a begun token, a forged one and another begun token, and the first `Abort` panics
- **THEN** `Abort` runs for both begun tokens and the answer is 204

#### Scenario: A token repeated
- **WHEN** an abort request carries one begun token 1000 times
- **THEN** `Abort` runs once

#### Scenario: Abort fails or redirects
- **WHEN** an abort request carries three begun tokens whose `Abort` calls `cx.Fail(403)` for the first, `cx.Redirect("/signin")` for the second and nothing for the third
- **THEN** `Abort` runs for all three in order, the answer is 204 with no body and no `Location`, and nothing about the abort is logged (`ui` `TestDirectAbortAnswersNoContent`)
