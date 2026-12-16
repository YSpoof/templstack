## MODIFIED Requirements

### Requirement: Shard content is updated in place
A shard rendered again SHALL change only what differs between its content
and the response, parsed as children of the shard's parent element, as
the page's parser parsed the first render there. A node SHALL be kept when
it matches: same node type, and for an element the same tag and namespace,
and for `input` the same `type`. Children SHALL match by position unless
they carry a key. Nodes without a match SHALL be inserted from the
response, and old nodes left without a match SHALL be removed.

#### Scenario: Changed text only
- **WHEN** a shard renders again and only the text of one paragraph differs
- **THEN** every element of the content is the same element as before and the paragraph shows the new text

#### Scenario: Changed tag
- **WHEN** an element that was a `span` is a `strong` in the response
- **THEN** the `span` is removed and a `strong` from the response stands in its place

#### Scenario: Input type changed
- **WHEN** an `input` of type `text` is of type `number` in the response
- **THEN** a new `input` from the response replaces it

#### Scenario: Shard placed in SVG
- **WHEN** a shard placed in a `<g>` of an `<svg>` renders `<circle>` elements and renders again with another radius and one more circle
- **THEN** the circles are SVG elements, the first is the same element as before with the new radius, and the new circle is drawn

#### Scenario: Shard placed in a foreignObject
- **WHEN** a shard placed in a `foreignObject` of an `<svg>`, or in an `mtext` of a `<math>`, renders again
- **THEN** its elements are of HTML, as in the first render
