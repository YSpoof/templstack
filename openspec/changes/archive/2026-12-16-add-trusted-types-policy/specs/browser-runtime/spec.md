## ADDED Requirements

### Requirement: The runtime runs under Trusted Types
Where the browser has Trusted Types, the runtime SHALL create one policy
named `templstack` and SHALL pass through it every value it gives a sink
that parses HTML or loads a script: the HTML of a shard's answer, the HTML
of a page fetched for a navigation in place, and the service worker's
address.

#### Scenario: Strict Trusted Types policy
- **WHEN** pages are served under `require-trusted-types-for 'script'; trusted-types templstack`
- **THEN** a shard is rendered again, a form's validation error is shown in place, a navigation in place swaps the page without a document load, and the service worker registers, with no policy violation

#### Scenario: Browser without Trusted Types
- **WHEN** the browser has no `trustedTypes`
- **THEN** the sinks receive plain strings, as before

### Requirement: The runtime's policy vouches for its own values only
The `templstack` policy SHALL return HTML unchanged, SHALL refuse every
script URL but the service worker's address on the runtime's origin, and
SHALL have no script rule.

#### Scenario: Another script URL
- **WHEN** the policy is asked for a script URL other than the worker's address, such as another origin, a query added, or a `data:` or `blob:` URL
- **THEN** it throws

#### Scenario: No script rule
- **WHEN** the policy is created
- **THEN** its rules hold no `createScript`

### Requirement: A refused policy is reported once
When the browser refuses the `templstack` policy, the runtime SHALL report
it in one console error naming the directive `trusted-types templstack`, and
SHALL keep working where no sink is involved.

#### Scenario: Policy not allowed
- **WHEN** the page is served under `require-trusted-types-for 'script'; trusted-types other`
- **THEN** the console shows one error of the runtime naming `trusted-types templstack`, and the page binds and its handlers run
