## ADDED Requirements

### Requirement: A JavaScript file rebuilds
A change to a `.js` file below the current directory, outside the ignored
files and directories, SHALL rebuild and restart the application like a
change to a `.go` file: an application embeds its service worker
(`serviceWorker.js`) with `//go:embed`.

#### Scenario: Author's worker edited
- **WHEN** `serviceWorker.js` beside `main.go` is saved with a change
- **THEN** the application is rebuilt and restarted

#### Scenario: Ignored directory
- **WHEN** a `.js` file below `testdata/` or `node_modules/` changes
- **THEN** nothing is rebuilt
