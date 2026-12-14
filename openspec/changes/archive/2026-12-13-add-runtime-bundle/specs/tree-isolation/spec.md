# Spec Delta

## ADDED Requirements

### Requirement: Tree files in the runtime directory
`/_templstack/runtime-HASH/exprs.js` and `/_templstack/runtime-HASH/pages.js`
SHALL be answered exactly as `/_templstack/exprs.js` and
`/_templstack/pages.js` are through the same handler: a tree's handler
serves its own tree's files, a hand-mounted `ui.Assets()` in a program with
route trees serves an empty table and `null`, and `ui.Hosts` refuses a
request for them as for any other path.

#### Scenario: Two trees
- **WHEN** `GET /_templstack/runtime-HASH/exprs.js` reaches `lan.Handler()`
- **THEN** it holds the table of `lan/page.templ` and not that of `web/admin/panel.templ`

#### Scenario: Browser files mounted by hand
- **WHEN** a program of tree `web` mounts `ui.Assets()` at `/_templstack/` on another listener and `GET /_templstack/runtime-HASH/pages.js` arrives there
- **THEN** it exports `null`

#### Scenario: Host not listed
- **WHEN** `ui.Hosts(lan.Handler(), "192.168.1.5:8081")` gets `GET /_templstack/runtime-HASH/runtime.js` with `Host: evil.example:8081`
- **THEN** the response is 403

#### Scenario: Same directory for every tree
- **WHEN** `web.Handler()` and `lan.Handler()` render pages
- **THEN** both script elements name the same runtime directory, and the build value is the same
