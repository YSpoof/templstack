## ADDED Requirements

### Requirement: The boot of an ssr=false page takes its address as it is
The boot of an `ssr=false` page, and the fallback of the runtime when
`bootView.js` does not load, SHALL give the navigation the page's own address
as a URL of the page's origin, a path the runtime read itself, not as a
destination the form rule of redirect destinations checks. A query with a
backslash or longer than 4096 bytes SHALL render as any other, the region
staying filled, and the server navigation the boot falls back to SHALL be the
address as it is.

#### Scenario: A query the rule refuses
- **WHEN** a document of an `ssr=false` page whose address is `/b?q=a\b`, or `/b?q=` and 5000 characters, boots
- **THEN** one `POST /b` is sent, the render is the browser's, and the address is unchanged (`browser` `bootView.test.mjs`: `the page's own address is no destination to refuse: a query with a backslash, or a long one, renders as any other`)

#### Scenario: The fallback
- **WHEN** the boot's module fails and the document's address is `/?q=a\b`
- **THEN** the document navigation is to `https://site.test/?q=a\b`, nothing is refused (`browser` `runtime.bootView.test.mjs`: `that server navigation is of the page's own address: a backslash in its query refuses nothing`)
