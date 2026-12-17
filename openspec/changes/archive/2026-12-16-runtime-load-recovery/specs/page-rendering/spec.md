## MODIFIED Requirements

### Requirement: Preload list follows the import graph
The preload list SHALL be computed once from the import and
re-export statements of the embedded modules, ignoring comments, starting
at `runtime.js` and the modules its start-up imports by name. Outside
development mode and without a service worker, a page SHALL request at
start exactly `runtime.js`, the classic script `recover.js` and the
preloaded modules.

#### Scenario: Module added to the graph
- **WHEN** a framework change adds a static import of a new embedded module to `bind.js`
- **THEN** the new module appears in the preload links without another change

#### Scenario: Import in a comment
- **WHEN** a module holds the comment line `// import { x } from "./ghost.js";`
- **THEN** no link names `ghost.js`

#### Scenario: Loaded equals preloaded
- **WHEN** a page is loaded in a browser outside development mode and without a service worker
- **THEN** the files it requests at start in the runtime directory are `runtime.js`, `recover.js` and the preloaded modules, none more and none fewer

#### Scenario: Development mode or a worker
- **WHEN** the page is in development mode or under a service worker
- **THEN** it also loads `dev.js` or `workerRegister.js`, which are not preloaded
