## MODIFIED Requirements

### Requirement: Snapshot bindings are checked strictly
The browser SHALL treat a signal as snapshot state only from an entry of a
signal table that carries the page's token, or the token of the shard answer
it came with, or from an entry inside a marker that carries that token, and names a key by the rule. It SHALL refuse a second signal
for the same key, unless both bindings are a handle's, `["s", key, "shared"]`,
which are one signal (capability `url-state`, requirement "A handle's
declarations are one signal in the browser"), and an entry that binds a known
signal differently; an entry without a binding SHALL reuse the signal.

#### Scenario: Forged binding
- **WHEN** content placed as data carries a marker or a signal table without the token that binds a signal as snapshot `draft`
- **THEN** that signal is never stored nor restored

#### Scenario: A handle's bindings
- **WHEN** a layout binds `[1,"t","",["s","draft","shared"]]`, its signal is set to `typed`, and the page region binds `["0:0","t","",["s","draft","shared"]]`
- **THEN** the page's binding returns the layout's signal, the table of snapshots holds `draft` once and nothing is reported (`browser/test/urlState.shared.test.mjs`: `a snapshot handle's bindings are one signal too`)

#### Scenario: A direct binding beside a handle's
- **WHEN** a direct binding and a handle's binding of the snapshot `draft` are bound, in either order
- **THEN** the second returns another signal, the table keeps the first's, and one console error says `s draft is bound to another signal` with the way to share (`browser/test/urlState.shared.test.mjs`: `a direct snapshot binding and a handle's of its key: the second is refused with the way to share`)

### Requirement: Values stored when the page is left
When the page on screen is left by a navigation in place to another page, and
when the document is hidden or unloaded, the runtime SHALL store the current
value of each snapshot signal for the history entry of the page on screen,
when that entry is one of the runtime's. Moves that keep the page (fragment
links, navigations that change only URL state) SHALL store nothing.

#### Scenario: Link after typing
- **WHEN** a visitor types `half a comment` into the box bound to `draft` and follows a link to another page in place
- **THEN** the value is stored for the entry left

#### Scenario: A shared snapshot is stored once
- **WHEN** a layout and a page region bind the snapshot `draft` through a handle, the page's is set to `typed` and the entry is stored
- **THEN** the entry's record is written once, with `draft` once (`browser/test/urlState.shared.test.mjs`: `a shared snapshot with two live bindings is stored once, in one write of the entry's record`)
