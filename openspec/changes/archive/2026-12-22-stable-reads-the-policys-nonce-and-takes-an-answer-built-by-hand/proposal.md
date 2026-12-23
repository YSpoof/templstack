# Proposal

## Why

`Answer.Stable()` read a nonce from the runtime's script element alone, so two
answers without a page (a plain 404, a redirect, JSON) of an application that
names a fresh nonce in its policy header never compared equal. It also needed
an answer that came from a `Client`: one a test builds from a recorder's status,
headers and body failed. Besides, tests merged since cover behaviour that no
scenario names.

## What Changes

- `Stable()` reads a nonce also from every `'nonce-VALUE'` source of the
  answer's `Content-Security-Policy` and `Content-Security-Policy-Report-Only`
  headers, page or not, in the same shape as before.
- `Stable()` takes an answer built from `Status`, `Header` and `Body`: a direct
  upload hook's values stay, and a gzip body that does not decode panics.
- Documented in `docs/testing.md`.
- Scenarios, and the sentences they need, for tests of behaviour already built:
  `Follow` on a derived answer, a `GET` with view navigation headers, a row's
  sensitive name sent without an index and its single select, a sensitive
  hidden input, binding words, a shared snapshot, an error page using a handle,
  a computed handle value and handles of one key in two packages. The line
  numbers of "Two handles of one key" follow its test data.

## Capabilities

### Modified Capabilities

- `test-helpers`: "Comparing two answers", "Following a redirect".
- `routing`: "An error answer follows Accept".
- `forms`: "A control's name is matched against the sensitive list without its
  row's index", "A control of a sensitive field shows what its author wrote
  after a 422".
- `url-state`: "URL state in the page is checked strictly", "A layout and its
  pages share a key through one handle", "The generator reads a handle".
- `snapshots`: "Snapshot bindings are checked strictly", "Values stored when the
  page is left".

## Out of scope

The other methods of `Answer` on a hand-built answer.
