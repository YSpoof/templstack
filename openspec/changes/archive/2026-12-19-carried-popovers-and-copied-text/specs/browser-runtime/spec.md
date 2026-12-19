## MODIFIED Requirements

### Requirement: Event for content that appeared or changed
The runtime SHALL dispatch `templstack:content` on the page's `document` when content appeared or changed on the page, with detail `{ cause, elements }`, `elements` a list of its own, in document order, holding only elements still in the page and none inside another listed element, so that a script's `setUp(root)` over each visits every element once. It SHALL fire right after the specific event of the same moment and SHALL NOT bubble nor be cancelable. `cause` SHALL be `ready` (`elements`: the body, after `templstack:ready`), `navigate` (after `templstack:navigate`: the page region's top-level elements for a swap of the page region, the body for a swap of the body, and no event when nothing was swapped), `shard` (after `templstack:shard`, with that event's elements, and with `name` and `instance` the event of the shard names, the only cause whose detail has more than `cause` and `elements`) or `block`. The rule of the list SHALL hold for every cause: an element given twice, one that a listener of the event before moved into another listed element, and one inside another listed element SHALL NOT be listed again. No event SHALL be dispatched when no element is left to list: every element removed before the event (by a listener of the event before, or by the update's later runs), a shard's answer that rendered no element (text only, or nothing), and a navigation that swapped nothing. The existing events SHALL be dispatched as before, also then.

#### Scenario: Ready
- **WHEN** the runtime has bound the page and dispatched `templstack:ready`
- **THEN** `templstack:content` of cause `ready` follows with the body alone, not bubbling and not cancelable

#### Scenario: Shard
- **WHEN** the answer of a shard replaced its markup and `templstack:shard` was dispatched
- **THEN** `templstack:content` of cause `shard` follows with the same elements, in a list of its own

#### Scenario: The shard and its instance
- **WHEN** the answer of the shard `search` replaced its markup
- **THEN** the detail of `templstack:content` of cause `shard` has `name` and `instance` equal to those of `templstack:shard`, `name` being `search`, and holds exactly `cause`, `elements`, `instance` and `name` (`browser/test/contentEvent.causes.test.mjs`, "shard: templstack:content of cause shard names the shard and its instance, as templstack:shard does")

#### Scenario: Navigation swapping the page region
- **WHEN** a navigation in place replaced the page region
- **THEN** `templstack:content` of cause `navigate` follows `templstack:navigate`, listing the region's top-level elements

#### Scenario: Navigation swapping the body
- **WHEN** a navigation in place replaced the body
- **THEN** `templstack:content` of cause `navigate` follows `templstack:navigate`, listing the body

#### Scenario: A view the browser rendered
- **WHEN** a navigation in place is rendered in the browser by the page's view
- **THEN** `templstack:navigate` and one `templstack:content` of cause `navigate` fire, and none of cause `block`

#### Scenario: A listener nested an element of a shard
- **WHEN** a listener of `templstack:shard` moves one of the three elements the shard's event lists into another of them
- **THEN** `templstack:shard` lists all three as they were and `templstack:content` of cause `shard` lists the two that are not inside another, in document order (`browser/test/contentEvent.listed.test.mjs`, "shard: an element a templstack:shard listener moved into another listed element is not listed")

#### Scenario: A listener nested an element of a navigation
- **WHEN** a listener of `templstack:navigate` moves an element of the page region into another top-level element of the region
- **THEN** `templstack:content` of cause `navigate` lists the region's top-level elements without the moved one (`contentEvent.listed.test.mjs`, "navigate: top-level elements of the region a templstack:navigate listener nested: the inner one is not listed")

#### Scenario: Ready lists the body alone
- **WHEN** the runtime boots a page whose body holds elements
- **THEN** `templstack:content` of cause `ready` lists the body alone (`contentEvent.listed.test.mjs`, "ready: the body is listed, though elements inside it are")

#### Scenario: An element given twice
- **WHEN** the runtime announces content of cause `shard` for a list that holds an element twice and one inside another listed element, and of cause `ready` for the body with elements inside it
- **THEN** the first lists the outer element and the later one once each, in document order, and the second lists the body alone (`contentEvent.listed.test.mjs`, "a call lists an element given twice once, and one inside another given with it not at all")

#### Scenario: Every listed element removed
- **WHEN** a listener of `templstack:shard` removes every element the event lists
- **THEN** `templstack:shard` was dispatched as ever and no `templstack:content` follows (`browser/test/contentEvent.none.test.mjs`, "shard: every element a templstack:shard listener removed: no content event, the shard event as ever")

#### Scenario: One of two listed elements removed
- **WHEN** a listener of `templstack:shard` removes one of the two elements the event lists
- **THEN** `templstack:content` of cause `shard` lists the other (`contentEvent.none.test.mjs`, "shard: one of two elements removed by that listener: the content event lists the other")

#### Scenario: A shard's answer without an element
- **WHEN** a shard's answer is text alone, or empty
- **THEN** `templstack:shard` lists no element, no `templstack:content` follows, and the text is shown (`contentEvent.none.test.mjs`, "shard: an answer of text alone, no element: ..." and "shard: an empty answer: no content event")

#### Scenario: An element beside text
- **WHEN** a shard's answer is text and one element
- **THEN** one `templstack:content` of cause `shard` lists the element (`contentEvent.none.test.mjs`, "shard: an answer of an element beside text: one content event, of the element")

#### Scenario: Every cause with all elements out of the page
- **WHEN** the runtime announces content of cause `ready`, `navigate`, `shard` or `block` for elements none of which is in the page, or for an empty list
- **THEN** nothing is dispatched; with one element in the page and one out, the event lists the one in (`contentEvent.none.test.mjs`, "a call whose elements are all out of the page dispatches nothing, for each cause")

#### Scenario: Block elements removed before the update ends
- **WHEN** a block update's rows are all removed before it ends, and a later update adds a row
- **THEN** the first dispatches nothing and the later one dispatches `templstack:content` of cause `block` with the row (`contentEvent.none.test.mjs`, "block: every element listed was removed before the update ends: no content event")

## ADDED Requirements

### Requirement: Copying an element's text in the browser
`ui.CopyTextOf(ref)` SHALL write to the clipboard, as `ui.CopyText` writes a
string, what the ref's element shows when the call runs: the `value` of an
input or a textarea as it is, else the element's text without the white
space around it (nothing inside it is collapsed). It SHALL give true once the
write succeeded; false for an element not in the page (also a ref whose page
was released), when the write is refused and without `navigator.clipboard`.
The handler SHALL go on after it either way. On the server it SHALL panic,
as `ui.CopyText` does.

#### Scenario: Text of an element
- **WHEN** a handler copies a `<code>` whose text is `\n    https://example.test/i/42  \n  `, and a paragraph with inner markup and padding
- **THEN** the clipboard holds `https://example.test/i/42` and the paragraph's text trimmed only at its ends (`browser` `device.copyTextOf.test.mjs`)

#### Scenario: Input and textarea
- **WHEN** a handler copies an input whose value is `  s3cret ` and a textarea
- **THEN** the clipboard holds the values as they are, white space included (`browser` `device.copyTextOf.test.mjs`)

#### Scenario: A captured ref
- **WHEN** a handler copies a ref the render bound to an element
- **THEN** the clipboard holds that element's trimmed text (`browser` `device.copyTextOf.test.mjs`)

#### Scenario: Element not in the page
- **WHEN** the ref's element is not in the page, or its page was released
- **THEN** the call gives false and nothing is written (`browser` `device.copyTextOf.test.mjs`)

#### Scenario: Refused write and no clipboard
- **WHEN** the browser rejects the write, or the page has no `navigator.clipboard`
- **THEN** the call gives false and nothing is thrown (`browser` `device.copyTextOf.test.mjs`)

#### Scenario: On the server
- **WHEN** `ui.CopyTextOf` runs on the server
- **THEN** it panics, naming `ui.CopyTextOf` and that it runs in the browser only (`ui` `TestCopyTextOfPanicsOnTheServer`)
