## ADDED Requirements

### Requirement: The answer carries the generation of a live resource that rides
When the reads that ride in a call's answer or in a form's stay belong to a
resource declared with `ui.Live`, the answer SHALL carry, beside
`"resources"`, the member `"live"`: `[[NAME, GEN]...]`, one pair for each
live resource among them, in the order of its first read, GEN the generation
of the resource for the audience the caller's request gives, read before that
resource's reads run, so that a change during the runs is told by a frame
newer than the answer's generation. An answer whose riders are no live
resource SHALL have no member `live`, and the members of the answer without
live riders SHALL be as before. A resource whose audience fails or whose
middleware panics SHALL ride in no answer: it SHALL be logged, its items
SHALL be `null` and it SHALL have no pair. `browser/testdata/procedures.json`
(`singleFlight`, `liveRiders`) SHALL list the answers both sides read: GEN an
integer from 1 to 2^53 - 1, a name once and a valid name, at least one pair,
and the member only beside `"resources"`.

#### Scenario: A live resource rides
- **WHEN** a procedure moves the generation of a live resource, refreshes it and a non-live resource, and the call carried two sets of the first and one of the second
- **THEN** the answer is `{"result":["t",""],"resources":[ITEM,ITEM,ITEM],"live":[["NAME",GEN]]}` with GEN the generation after the function moved it

#### Scenario: No live rider
- **WHEN** a call carries one set of a resource that is not live
- **THEN** the answer has `result` and `resources` and no `live`

#### Scenario: The generation is read before the reads
- **WHEN** the reads of a live resource move its generation as they run
- **THEN** the answer's pair holds the generation from before them, older than the one after

#### Scenario: The caller's audience
- **WHEN** a mutation of the audience `ride1` carries a read of a live resource whose generation for `ride1` differs from the resource's own
- **THEN** the pair holds the generation for `ride1`

#### Scenario: A failing audience
- **WHEN** the audience of the live resource fails for the caller
- **THEN** the answer's item for that read is `null`, it has no pair and the failure is logged naming the resource

#### Scenario: A form's stay
- **WHEN** a submission in place of a form that declares a live resource carries a set of it and stays
- **THEN** the answer is 200 with the stay header and `{"resources":[ITEM],"live":[["NAME",GEN]]}`

#### Scenario: The shared table
- **WHEN** the valid answers of `liveRiders` are decoded strictly and encoded again by the server, and read by the browser's `takeLive`
- **THEN** each encodes to the same text, and the browser takes the member of the valid ones and refuses the invalid (an empty list, GEN 0, negative, above 2^53 - 1, not an integer or a string, a pair of three, a name twice or with a space, an object or `null` for the list, no `resources`)
