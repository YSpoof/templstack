## Why

A radio button or an option that the visitor chose gave way to another one the
answer newly marked `checked` or `selected`, where a text field and a checkbox
keep what the visitor did. A default that changes on the server undid a choice.

## What Changes

- After a shard's update or a block's render, a single select shows the option
  the visitor chose, and a group of radio buttons the one they picked, while it
  is there, whatever other member the answer marks.
- A group is the radio buttons of one name and one form owner in the document,
  also across shards.
- A choice counts from the click on a radio button or the select's `input`
  event, so a render its own handler causes keeps it.
- A group never changed, or whose choice the answer removed, shows what a page
  loaded now shows and follows later answers.
- A control a signal writes shows the signal. Checkboxes, text fields and
  multiple selects do what they did in an update.
- A radio button or an option a script checked or selected counts as the
  visitor's.
- A sensitive control given back after a 422 or a stay is written only where
  it differs, a number or date input always; what an unbound radio group or
  single select then shows is not the visitor's choice.
- A block that renders a select bound by `value` alone again, its signal
  holding a value no option does, leaves it showing none, rows or not.
- The update writes the `checked` property of radio buttons, and `selected` to
  put a choice back.
- Checked in Chrome.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `shards`: ADDED "A group of radio buttons keeps the visitor's pick, else
  follows the server"; MODIFIED "Form controls keep their live state", "A
  select keeps the visitor's choice, else follows the server" and "A select
  keeps its choice when a block renders its option rows again".

- `forms`: MODIFIED "A control of a sensitive field shows what its author
  wrote after a 422".

## Impact

`browser/morphChoice.js` (new), `browser/morph.js`, `browser/blockRows.js`,
`browser/form.js`, `docs/forms.md`,
`browser/testdata/imports.json`, `docs/shardstate.md`.
