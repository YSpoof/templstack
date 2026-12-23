## ADDED Requirements

### Requirement: The note of a key a layout's frame counts
`templstack generate -explain` SHALL say that a write of a render key renders
the layouts too, and its JSON member `inLayout` SHALL be true, only where a
layout of the page uses the key where its frame counts it: a Go read, a
block's header or a use inside a block that is no marker, an argument of a
shard or of a resource, the binding of a `select` or a `textarea`, a `class`
or conditional attribute, a spread a Go function makes, or a component the
generator does not read; itself, through a value derived from it or through a
component it gives the signal to. A key a layout shows through markers the
browser follows alone SHALL get no such note. The note of the write SHALL be
conditional: `with its layouts, by the server, every State starting again,
when the change alters what a layout renders from the key other than through
a text, an attribute or an input that follows it`. Generation tells nothing
of a `Set` on the server, of a form's outcome, or of a layout's component
that calls `Use` itself.

#### Scenario: Followed and counted uses
- **WHEN** a layout uses one key in each of these ways: a text, an attribute, a class toggle, a bound text box, a bound checkbox, a derived value shown as text, a handler, a component that follows it and a reactive text inside a block; a statement, a component's argument, a resource's argument, a shard, an `if` header over the key and over a derived value, an `else if`, a block opted out with `templstack:static`, a read and an argument inside a block, a bound `select` and `textarea`, a `select` and a block in a component, a `class`, a conditional attribute, a spread of a Go function and a component written in Go
- **THEN** `inLayout` is false for the keys of the first nine and true for the others (`internal/templgen` `TestLayoutFrameCountsAKey`)

#### Scenario: A shared handle
- **WHEN** a page and its layouts share a key through a handle that the layouts only follow, and in another tree one that the layout reads
- **THEN** `inLayout` is false for the first and true for the second (`internal/templgen` `TestSharedKeyLayoutWrites`, `TestPageWritesLayoutKey`)

#### Scenario: The note of a write
- **WHEN** `-explain` notes a write of a key with `inLayout` true and of one without
- **THEN** the first ends its cost with the conditional words about the layouts and the second says nothing of them (`cmd/templstack` `TestRenderKeyWriteNotes`)

#### Scenario: A layout's box that only shows the key
- **WHEN** `-explain=all` reads `examples/page_modes`, whose layout shows the report's key through its bound box alone
- **THEN** the note of that write says nothing of the layouts (`cmd/templstack` `TestExamplesExplainAll`)
