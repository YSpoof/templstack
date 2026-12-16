## MODIFIED Requirements

### Requirement: The runtime runs under Trusted Types
Where the browser has Trusted Types, the runtime SHALL create one policy
named `templstack` and SHALL pass through it every value it gives a sink
that parses HTML or loads a script: the HTML of a shard's answer, the HTML
of a page fetched for a navigation in place, the HTML it renders from
translated templates for a block, and the service worker's address.

#### Scenario: Strict Trusted Types policy
- **WHEN** pages are served under `require-trusted-types-for 'script'; trusted-types templstack`
- **THEN** a shard is rendered again, a block is rendered again in the browser, a form's validation error is shown in place, a navigation in place swaps the page without a document load, and the service worker registers, with no policy violation

#### Scenario: Browser without Trusted Types
- **WHEN** the browser has no `trustedTypes`
- **THEN** the sinks receive plain strings, as before
