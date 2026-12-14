## ADDED Requirements

### Requirement: Registering the announced service worker
When the framework's script element carries `data-templstack-worker`, the
runtime SHALL, after the window's `load` event (at once when the document
has loaded already), call `navigator.serviceWorker.register` with
`/_templstack/serviceWorker.js` and `{ type: "module", scope: "/",
updateViaCache: "none" }`, once per document. A page without the attribute
SHALL NOT load the registration module. The runtime SHALL NOT call
`update()`.

#### Scenario: After load
- **WHEN** a page announcing the worker boots before its `load` event
- **THEN** `register` is called once, after `load`, with those options

#### Scenario: No attribute
- **WHEN** a page without `data-templstack-worker` boots
- **THEN** `workerRegister.js` is not loaded and `register` is not called

#### Scenario: Navigation in place
- **WHEN** the page then follows a link in place
- **THEN** `register` is not called again

### Requirement: Registration failures are contained
Without `navigator.serviceWorker`, or when reading it throws, nothing SHALL
happen; a rejected registration SHALL be reported once in the console and
SHALL NOT be an unhandled rejection.

#### Scenario: Insecure origin
- **WHEN** `navigator.serviceWorker` is undefined
- **THEN** nothing is called and nothing is reported

#### Scenario: Registration refused
- **WHEN** `register` rejects (a policy, a missing scope header)
- **THEN** the console shows `templstack: the service worker did not register` once and no rejection is unhandled
