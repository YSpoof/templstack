## ADDED Requirements

### Requirement: A value that cannot travel as text fails the page
A page render that would send a value holding text that is not valid UTF-8
(capability `typed-values`, "Strings are well formed") SHALL fail as one with a
value of a type that cannot travel: 500 with the error page, logged, the error
hook told with kind `page`. So SHALL a consumer read of a resource whose result
holds such text, the error starting `ui: resource "NAME": `. Neither the
answer, the error nor the log SHALL hold the text.

#### Scenario: A signal, a local, an argument, state and a read
- **WHEN** a page captures a signal or a local with such text, places a shard with such an argument, places a shard whose state with such text no marker reads, or makes a consumer read of a resource that returns it
- **THEN** each answers 500, the hook is told once with kind `page` and an error naming the place, and neither the answer, the error nor the log holds the text (`ui` `TestInvalidTextFailsThePage`)

### Requirement: A held signal that cannot be written fails the render
A signal that no marker captured and that the signal table holds, such as a
shard's state, SHALL fail the render when its value cannot be written, for its
text or its type. It SHALL NOT be left out of the table. A shard's render again
SHALL fail the same way (capability `shards`, "Shard failures reach the error
hook").

#### Scenario: A held value that cannot be written
- **WHEN** a table holds state with text that is not UTF-8, or of a type outside the vocabulary, that no marker captured
- **THEN** the render has the error, naming the signal, and a render with a valid value writes it and has none (`internal/render` `TestTableErrorOfHeldState`)

#### Scenario: A shard's state no marker reads
- **WHEN** a shard whose component creates a state with such text and reads it in no marker is rendered again
- **THEN** the answer is 500 and the hook is told with kind `shard` (`ui` `TestInvalidTextFailsTheEndpoint`)
