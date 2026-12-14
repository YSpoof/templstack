## MODIFIED Requirements

### Requirement: Streams
`Stream(stream, args...)` SHALL open the stream declared as `stream` as the
runtime does and return its answer once the handler returns.
`uitest.Frames[V](answer)` SHALL return the values sent, as `V`, and whether
the stream failed (`["fail"]` or `["shutdown"]`), skipping ping frames. It
SHALL fail the test when the answer is no stream, a value is not a `V`, or
the last frame is missing, unless `StreamFirst` cut the stream.

#### Scenario: Count to three
- **WHEN** a stream sends 1, 2 and 3 and returns `nil`
- **THEN** `Frames[int]` returns `[1 2 3]` and `false`

#### Scenario: Failing stream
- **WHEN** a stream sends 1 and returns an error
- **THEN** `Frames[int]` returns `[1]` and `true`

#### Scenario: Idle stream in a bubble
- **WHEN** a test inside `synctest.Test` reads a stream that sends 1, waits 50 seconds, sends 2 and returns `nil`
- **THEN** `Frames[int]` returns `[1 2]` and `false`

## ADDED Requirements

### Requirement: Reading the first values of a stream
`c.StreamFirst(n, stream, args...)` SHALL open the stream as `Stream` does,
cancel its request once it sent `n` values, as a page that goes away does,
and return the answer once the handler returned, also when the stream ended
sooner. An `n` below 1 SHALL fail the test.

#### Scenario: Clock that never ends
- **WHEN** a test inside `synctest.Test` calls `c.StreamFirst(3, clock)` for a stream that sends a value a second until its client goes away
- **THEN** it returns, and `Frames[string]` returns the three values and `false`
