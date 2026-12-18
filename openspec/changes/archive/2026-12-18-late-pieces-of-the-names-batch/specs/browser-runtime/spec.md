## MODIFIED Requirements

### Requirement: Event for content that appeared or changed
The runtime SHALL dispatch `templstack:content` on the page's `document` when content appeared or changed on the page, with detail `{ cause, elements }`, `elements` a list of its own, in document order, holding only elements still in the page and none inside another listed element, so that a script's `setUp(root)` over each visits every element once. It SHALL fire right after the specific event of the same moment and SHALL NOT bubble nor be cancelable. `cause` SHALL be `ready` (`elements`: the body, after `templstack:ready`), `navigate` (after `templstack:navigate`: the page region's top-level elements for a swap of the page region, the body for a swap of the body, and no event when nothing was swapped), `shard` (after `templstack:shard`, with that event's elements, and with `name` and `instance` the event of the shard names, the only cause whose detail has more than `cause` and `elements`) or `block`. The rule of the list SHALL hold for every cause: an element given twice, one that a listener of the event before moved into another listed element, and one inside another listed element SHALL NOT be listed again. The existing events SHALL be dispatched as before.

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
