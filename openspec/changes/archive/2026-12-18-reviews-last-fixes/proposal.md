# Proposal

## Why

Two reviews of the fixes written after the audit found gaps in them:

- a block still shared a state slot between siblings when the state was
  rendered by a component of another package from a component value given to
  it (`@kit.Frame(Counter())` in two sibling `if`s);
- a password input written in a method component was neither registered nor
  stopped, and a password input a toggle shows as text was not emptied after a
  422;
- a view navigation's failed read that its fallback render did not fail on
  again was told to nobody.

## What Changes

- A component form records that it renders a component it is given; a block
  that calls such a form of another package names its scopes.
- Method components' password inputs are registered as a function's; password
  inputs are registered by the input type itself; a registration once
  `ui.Assets` ran panics; the runtime remembers at bind time which controls are
  password inputs.
- Every failure of a view navigation's reads is told exactly once: the one the
  fallback render fails on as the page's, the others after it as the batch's.

## Impact

Generated files change (scope names, form fingerprints, the form of password
registrations): a module is generated in one run.
