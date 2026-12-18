## ADDED Requirements

### Requirement: Kept elements inside a view's Component islands
A server navigation finds an element kept with `Keep()` inside a `Component`
shard's content in the page it receives, because the server writes the content
into its page. A navigation the browser renders writes each `Component` island
empty and loads its content after the swap: before anything on screen changes,
the kept elements of the page left that the view's own markup does not carry
SHALL be held, out of the document and with their scroll offsets, until every
`Component` island the view wrote has had its first load: loaded, failed, too
large, or disposed. An island's first answer SHALL run the keep step over its
content, as the swap of a navigation does: a held element for which the content
has exactly one element of its key, both outermost and kept with the answer's
token, SHALL be the same node, in the content's element's place, with its
scroll offsets written back. A held element no island took SHALL be dropped
once the last island settled, as a server navigation drops the kept elements its
destination does not hold. `Defer` and `Lazy` islands SHALL hold nothing: an
element kept in their content is not kept by any navigation. After the first
load of the islands, a refresh of any island is no navigation and SHALL keep
nothing of the page left.

#### Scenario: A Component island's first answer
- **WHEN** a server page holds `#notes`, kept, with a typed value, a state of its own and a scroll offset, inside a shard, and a link leads to a page whose view places that shard with `Component`, which answers with `#notes` kept
- **THEN** the island is empty until its answer, and after it `#notes` is the page left's node, with its expando property, the typed value and the scroll offset (`browser` `navigate.viewKeep.test.mjs`, "a kept element in a Component island's first answer")

#### Scenario: Two Component islands
- **WHEN** the view places two `Component` islands and the second one, loaded later, answers with the kept element
- **THEN** the element waits for the second island and is the page left's node there (`browser` `navigate.viewKeep.test.mjs`, "of two Component islands")

#### Scenario: A failed island releases what it held
- **WHEN** one of two islands answers 500 and the other answers with `#notes`
- **THEN** `#notes` is the page left's node, `#other`, which no island took, is dropped once both settled, and a refresh that brings an `#other` shows the answer's own (`browser` `navigate.viewKeep.test.mjs`, "an island whose load fails releases what it held")

#### Scenario: A later refresh keeps nothing
- **WHEN** after the first answer a refresh of the island answers with `#notes` and `#other`
- **THEN** `#notes` stays the node it was, and `#other` is the answer's own element (`browser` `navigate.viewKeep.test.mjs`, "a later refresh is no navigation")

#### Scenario: Defer and Lazy islands
- **WHEN** the view places a `Component`, a `Defer` and a `Lazy` island, and the last two answer with kept `#other` and `#third`
- **THEN** both are the answers' own elements and `#notes`, in the `Component` island, is the page left's node (`browser` `navigate.viewKeep.test.mjs`, "Defer and Lazy islands hold nothing")
