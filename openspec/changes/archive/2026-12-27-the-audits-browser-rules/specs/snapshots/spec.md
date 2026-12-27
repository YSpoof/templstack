## MODIFIED Requirements

### Requirement: Storage of snapshots
Snapshots SHALL be kept in the tab's session storage, one record per history
entry, at most 65 536 characters per record and 50 records, the oldest dropped
first; a page whose values exceed the limit SHALL store nothing for that entry
and report it once in the console. A write the storage refuses SHALL be tried
again after dropping the oldest records, one by one. When the storage refuses a
record even alone, it SHALL hold no record of that entry, so none older than the
values kept stays behind. Without session storage, or once it refuses a write,
the values SHALL be kept in memory for the document's life; a storage error
SHALL NOT stop a navigation. Both navigation drivers SHALL store and restore
alike.

#### Scenario: Many entries
- **WHEN** a visitor leaves 60 entries of pages with snapshots
- **THEN** records exist for the 50 most recent entries only

#### Scenario: Storage blocked
- **WHEN** session storage throws and the visitor goes back in place
- **THEN** the value is restored from memory

#### Scenario: Storage refuses writes
- **WHEN** the origin's storage is full and the visitor follows a link
- **THEN** the page is shown in place and the value is kept in memory

#### Scenario: A full storage with older records
- **WHEN** five entries have records, the storage has no room for a sixth and another entry is stored
- **THEN** the oldest records are dropped and the new record is stored (`browser/test/snapshot.test.mjs`: `a full storage drops the oldest records and tries again`)

#### Scenario: A refused record leaves no older one
- **WHEN** an entry has a record and the storage refuses its new one
- **THEN** the storage holds no record of the entry and the new value is restored from memory (`browser/test/snapshot.test.mjs`: `a storage that refuses an entry's new record does not keep its old one`)

#### Scenario: A storage that refuses the index
- **WHEN** the storage refuses the list of the entries that have records
- **THEN** it holds no record and the value is restored from memory (`browser/test/snapshot.test.mjs`: `a storage that refuses the index holds no record the index does not name`)
