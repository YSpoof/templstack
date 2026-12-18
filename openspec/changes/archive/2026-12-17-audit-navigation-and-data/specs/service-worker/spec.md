## ADDED Requirements

### Requirement: The wrapper's own files refuse another host in development
`ServiceWorker` answers `serviceWorker.js` (the author's `Source`) and
`serviceWorkerBuild.js` itself, before the handler it wraps. In development mode
it SHALL run the host check `Assets` runs for every file below `AssetsPath` for
these two files too, so a page of another site under a name that resolves to the
development server (DNS rebinding) reads neither the author's worker nor the build
identity: `403` for a host name that is not local, `200` for a local host.

#### Scenario: A rebinding host
- **WHEN** `/_templstack/serviceWorker.js` and `/_templstack/serviceWorkerBuild.js` are requested in development with the host `rebind.example:8080`, then with a local host
- **THEN** the first two answers are `403` and hold neither the build nor the worker's source, and the second two are `200` (`ui` `TestServiceWorkerRefusesDevHost`)
