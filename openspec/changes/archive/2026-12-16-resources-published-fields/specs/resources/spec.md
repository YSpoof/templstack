## ADDED Requirements

### Requirement: Warning about published fields
The generator SHALL warn, once per resource and file, when the result of
a followed read holds an exported field the file never reads, and SHALL
generate the page all the same.

#### Scenario: An unread field
- **WHEN** a template shows `account.Get(ctx).Name` and nothing reads `Account.Email`
- **THEN** the generator warns that `Account.Email` is read nowhere in this file

#### Scenario: A field read in a handler
- **WHEN** a template shows `profile.Get(ctx).Name` and a handler reads `profile.Get(ctx).Bio`
- **THEN** the generator does not warn

### Requirement: A mutation's shard content fills the cache
A mutation that refreshes a shard and a resource SHALL refresh the
resource first, so the results that the shard's content rendered after the
mutation carries fill the cache.

#### Scenario: A rider's content shows a new set
- **WHEN** a call's answer carries a shard's content showing posts at 2 and names posts as refreshed
- **THEN** posts at 2 shows with no request of its own
