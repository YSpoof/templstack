# Proposal

## Why

The requirement "A form with an action is served at its address alone" of
`forms` pins a form's fixed action beside the final slash of its page's
address with `ui` tests that mount the pages by hand
(`TestActionBesideTheTreesSlash`, `TestActionSlashRedirectWarns`). No test
had run it through a route tree the generator wrote, in the two spellings a
tree has (addresses without and with a final slash). The tests exist now
(`ui/uitest/formslashtree_test.go`, over the fixtures
`browser/e2e/formslash/plain` and `browser/e2e/formslash/slash`). No
behaviour is changed.

## What Changes

- `forms` MODIFIED "A form with an action is served at its address alone":
  its text is unchanged; two scenarios are added, one for a form whose action
  is its page's address as the generated tree spells it, one for a form whose
  action differs by the final slash alone, in both trees, in development and
  in production, in a document and in place.

## Impact

Specification only: no code, no docs are changed here.
