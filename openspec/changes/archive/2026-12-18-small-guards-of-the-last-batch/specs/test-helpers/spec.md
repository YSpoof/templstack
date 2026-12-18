## ADDED Requirements

### Requirement: One hook request of a direct upload
`Client.DirectHook(page, form, hook, body) *Answer` SHALL send one request of
a direct upload (`ui.Direct`, as `Direct` runs it) to the form's URL from
`page`, as the runtime does, and return its answer whatever the status:
`hook` is `begin`, `sign`, `complete` or `abort`, `body` the JSON the runtime
sends for it. It SHALL be answered by the guard's chain for the plain client
and by the hook for a client past the guards, so that a test asserts what a
hook answers for a viewer it refuses, which `Direct` does not (it fails the
test on a refusal). Any other hook, a page the client cannot reach and a form
that is none SHALL fail the test, naming `uitest.DirectHook`.

#### Scenario: Each hook, for each viewer
- **WHEN** `begin`, `sign`, `complete` and `abort` are sent to the owned upload of the `ownedup` fixture by the plain client, by a client past the guards as another viewer, and as the owner
- **THEN** begin is 401 for the plain client and 404 for the other viewer; as the owner begin is 200 with a token and 3 parts, sign is 200 with the two part URLs of the store, complete is 200 with `stored`, and abort is 204 with an empty body; sign and complete are 404 for the other viewer (`ui/uitest` `TestDirectHook`)

#### Scenario: A hook, a page or a form that is none
- **WHEN** the hook is `put`, the page is another site's address, or the form is no form of the page
- **THEN** the test fails, naming `uitest.DirectHook`, and for the hook `"put"` (`ui/uitest` `TestDirectHookMisuse`)
