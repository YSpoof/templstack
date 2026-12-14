# Spec Delta

## ADDED Requirements

### Requirement: Live connections list only the tree's shards
A live connection SHALL keep only names of live shards that the handler
serving it serves; a name of another tree, of no tree in a program with
trees, or of a shard that is not live SHALL be left out of the open frame as
an unknown name is, with the same answer.

#### Scenario: Name of another tree
- **WHEN** a page of the LAN tree's handler connects listing `desk.photos`, a live shard of the desktop tree
- **THEN** the open frame leaves it out, the connection never receives a frame of it, and the answer equals that of a connection that listed an unknown name in its place

#### Scenario: Shard that is not live
- **WHEN** a connection lists `hello.results`, a shard of the tree registered without `ui.Live`
- **THEN** the name is dropped

### Requirement: Invalidation reaches every tree
`ui.Invalidate` SHALL write to the connections of every handler that kept
the name, whatever handler served the request that called it, since the
call is the server's own.

#### Scenario: Upload on the phone listener
- **WHEN** a procedure served by the LAN tree's handler stores a photo and calls `ui.Invalidate(photos)`, a live shard of the desktop tree
- **THEN** the visible desktop page's connection receives a frame for `desk.photos` and the page shows the photo
