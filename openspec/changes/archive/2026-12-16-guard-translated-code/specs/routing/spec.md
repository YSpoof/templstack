## MODIFIED Requirements

### Requirement: What middleware does not cover
The clean-path redirect, the browser files under `/_templstack/` and the 405
that the mux answers for another method on a page URL SHALL NOT be behind
middleware, except the code module of a directory with middleware, which is
served behind that directory's whole chain (guarded-code).
`//templstack:page root` and `bare`, and the same words on a layout, SHALL
leave layouts out, never middleware.

#### Scenario: Browser files
- **WHEN** `GET /_templstack/runtime.js` is requested and the root has middleware
- **THEN** the file is served without running it

#### Scenario: Bare page
- **WHEN** a page below `admin` is marked `//templstack:page bare`
- **THEN** it renders without layouts and behind the middleware of `admin`

#### Scenario: Code module of a guarded directory
- **WHEN** `admin` has middleware and its code module is requested
- **THEN** the middleware of the root and of `admin` runs before the file is served
