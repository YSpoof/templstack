## ADDED Requirements

### Requirement: Module script of an application file
`ui.Script(src)` SHALL write `<script type="module" src="SRC">` with the
render's nonce when it has one, SRC escaped as an attribute. It SHALL fail
the render, writing nothing, for a `src` that is not a path of the site.
The nonce SHALL NOT change the head digest.

#### Scenario: With a nonce
- **WHEN** the context carries the nonce `N` and a page writes `ui.Script(files.URL("app.js"))`
- **THEN** the element carries `nonce="N"`

#### Scenario: A refused address
- **WHEN** `src` is `javascript:alert(1)`, `//host/a.js` or `https://host/a.js`
- **THEN** the render fails and nothing is written

#### Scenario: Two nonces
- **WHEN** two renders of a page with the same script have different nonces
- **THEN** their head digests are equal
