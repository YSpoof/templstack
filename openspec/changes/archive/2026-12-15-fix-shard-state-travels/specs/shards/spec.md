## MODIFIED Requirements

### Requirement: Signals keep their values
A signal created with `State` inside a shard SHALL have an identity scoped to
the shard's instance, the same on every render of that instance. Every such
signal SHALL reach the browser, whether or not a marker captures it; one of
a type that cannot travel fails the first render instead. The
browser SHALL send the current values of the signals of that scope, and on a
render again `State` SHALL start from the sent value when its type matches the
signal's type and the value decodes strictly.

#### Scenario: Local state survives
- **WHEN** a shard holds a counter signal that the visitor raised to `3` and the shard is rendered again
- **THEN** the counter still shows `3`

#### Scenario: Two instances
- **WHEN** a page places the same shard twice and each creates a signal
- **THEN** the two signals have different identities and keep their own values

#### Scenario: State only Go code reads
- **WHEN** a shard creates `visits := State(ctx, 0)`, which no marker captures, calls `visits.Set(visits.Get() + 1)` and shows the count through Go code, and is rendered again twice
- **THEN** each render starts from the value the previous one ended with, and the third render shows `3`

#### Scenario: Nested shard's uncaptured state
- **WHEN** a shard placed inside another creates a signal no marker captures and the outer shard is rendered again
- **THEN** the outer shard's request carries that signal with the value the inner shard's last render left in it

### Requirement: A shard answer ends with its signal table
A successful render again whose markers captured a signal or derived value,
or whose content created a signal with `State` in the instance's scope or in
a shard nested in it, SHALL end its content with the signal table of that
render, carrying the token of the `X-Templstack-Token` header. Its entries
SHALL cover the arguments, the scope's signals and those of nested shards
that the content's markers capture, and every signal `State` created in the
scope and in nested shards.

#### Scenario: Table of the answer
- **WHEN** a shard whose argument is the page's signal `0` renders again and its content creates the scoped signal `1:0`
- **THEN** the answer ends with one signal table, with the header's token, holding entries `0` and `1:0`, and its markers refer to them as `[0]` and `["1:0"]`

#### Scenario: Content without signals
- **WHEN** a shard whose content captures no signal and creates none renders again
- **THEN** the answer holds no signal table

#### Scenario: Content with uncaptured state only
- **WHEN** a shard whose markers capture no signal renders again and creates `State(ctx, true)` as `1:0`
- **THEN** the answer ends with a signal table holding `["1:0","b",true]` and no marker refers to it

### Requirement: Digest of a shard answer
A successful render again SHALL also carry `X-Templstack-Digest`: the first
16 bytes of the SHA-256 of the content as sent, its signal table without the
entries of shard state no marker captures, with that render's token removed
when it has one and each ` nonce="N"` of the render's own nonce N written as
` nonce=""`, as 22 characters of unpadded base64url, so two renders of the
same content have one digest.

#### Scenario: Same rows, new token
- **WHEN** a shard renders the same rows twice, each render with its own token
- **THEN** both answers carry the same `X-Templstack-Digest`

#### Scenario: Script with a per-request nonce
- **WHEN** a shard renders the same `<script nonce="N">` content twice under a middleware that sets a new nonce per request
- **THEN** both answers carry the same `X-Templstack-Digest`

#### Scenario: Render without a token
- **WHEN** a shard's render carries no token
- **THEN** the digest is of the content as sent

#### Scenario: Count of renders no marker reads
- **WHEN** a shard whose markup never changes counts its renders in a `State` no marker captures, and a poll carries the digest of the last answer
- **THEN** the answer is 204, the browser keeps its value and sends it with the next request, and the server goes on from it

### Requirement: Which shard updates are animated
Every update of a shard that opted in SHALL be a candidate, the first load of
a deferred or lazy part included. An answer whose content, the render's token
and its signal table aside, equals the content the shard last received SHALL
be put in place without a view transition, its table applied. An optimistic
guess SHALL never start one.

#### Scenario: Unchanged poll
- **WHEN** a polled shard that opted in receives the same rows it shows
- **THEN** no view transition is started

#### Scenario: Deferred part arrives
- **WHEN** a deferred shard inside `<section data-templstack-transition>` loads
- **THEN** the fallback turns into the content inside a view transition of type `shard`

#### Scenario: Same markup, another table
- **WHEN** a shard that opted in receives an answer whose markup equals the last one and whose table holds another value for a count of renders no marker reads
- **THEN** no view transition is started

## ADDED Requirements

### Requirement: Shard state of a type that does not travel
State created inside a shard of a type the codec does not carry (`int64`,
`time.Time`, a map, a pointer, an interface, a struct with an unexported,
embedded or tagged field) SHALL fail the shard's first render with an error
that names the signal, the type and the shard instance, whether or not a
marker captures it, as it could never keep its value.

#### Scenario: Type that does not travel
- **WHEN** a shard's component creates `State(ctx, map[string]int{})`, read by Go code only
- **THEN** the page render fails with `rx.State: signal 1:0 of type map[string]int in shard instance 1: type map[string]int is not a value of the reactive vocabulary; a shard request sends this signal back and could not carry it`

