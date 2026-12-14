# Spec Delta

## ADDED Requirements

### Requirement: Scoped signal identities
A signal created while a shard renders SHALL get an identity made of the
shard's place in the page and the signal's order inside the shard. A signal
created outside any shard SHALL keep an identity by order of creation in the
page. Two shards placed in one page SHALL never share a signal identity.

#### Scenario: Two instances of one shard
- **WHEN** a page places the same shard twice and each creates a signal
- **THEN** the two signals have different identities
