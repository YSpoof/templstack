# Spec Delta

## MODIFIED Requirements

### Requirement: The default document
`ui.Document` SHALL write, around its children, `<!DOCTYPE html><html lang="en-US"><head>`,
`<meta charset="utf-8">`, `<meta name="viewport" content="width=device-width,
initial-scale=1">`, `ui.Styles()` only in a program with a stylesheet, then
`ui.Scripts()`, `</head><body>`, the children and `</body></html>`, with no line
breaks and no title. The `lang` SHALL be `en-US` until `ui.Lang(tag)` sets
another tag, and `ui.Lang("")` SHALL restore the default: the document is never
written without a `lang`. A tag SHALL be of the form of a BCP 47 language tag:
subtags of 1 to 8 ASCII letters or digits joined by single hyphens, at most 35
characters in all; nothing else is checked and no registry is read. `ui.Lang`
SHALL panic at the call, naming the tag, with `ui.Lang: "TAG" is not a BCP 47
language tag: subtags of 1 to 8 letters or digits joined by hyphens, at most
35 characters`, and the document SHALL keep its earlier language. The language
is one for the whole application and only for pages in the default document: a
page under a layout of its own SHALL be written as before, the layout writing
its own `html` element. The head region, the head digest and the frame digest
SHALL work as under a layout, and not depend on the title or the page's
content; the frame digest SHALL change with `ui.Lang`, the head digest SHALL
NOT. A page whose route is `csr=false` SHALL have no script element, no preload
link and no head or frame attribute in it.

#### Scenario: The document of a page
- **WHEN** a page without layouts sets its title with `ui.Head`, on a document load and on a server navigation
- **THEN** the head holds the charset, the viewport and the runtime's modules, the head region holds the title, the page stands in a region in `<body>`, and a navigation's head carries the script element instead of the preload links; the document starts `<!DOCTYPE html><html lang="en-US"><head>`

#### Scenario: The digests do not depend on the page
- **WHEN** two pages without layouts have another title and another content
- **THEN** their head digests and frame digests are equal

#### Scenario: A program with a stylesheet
- **WHEN** the program has a stylesheet
- **THEN** its link stands after the viewport and before the runtime's preload links

#### Scenario: A page that renders no runtime
- **WHEN** a `csr=false` page without layouts is requested
- **THEN** the answer starts with the default document and holds no `<script` and no `modulepreload`

#### Scenario: Another language
- **WHEN** the program calls `ui.Lang("pt-BR")`
- **THEN** the document starts `<!DOCTYPE html><html lang="pt-BR"><head>` and is otherwise the same as with the default

#### Scenario: The default restored
- **WHEN** `ui.Lang("pt-BR")` is called and then `ui.Lang("")`
- **THEN** the document is as it was before the first call, with `lang="en-US"`

#### Scenario: A tag outside the form
- **WHEN** `ui.Lang` is called with `" "`, `"pt_BR"`, `"pt--BR"`, `"-pt"`, `"pt-"`, `"pt BR"`, `"\"><x"`, `"pt-é"`, a subtag of nine characters or a tag of 36 characters
- **THEN** each call panics with a message that names the tag quoted, and `en`, `pt-BR`, `zh-Hant-TW`, `de-CH-1996`, `x-private`, `en-US-x-twain`, `es-419` and a tag of 35 characters are accepted

#### Scenario: A page under a layout of its own
- **WHEN** `ui.Lang("pt-BR")` is called and a page under a root layout that writes its own `html` element is requested, and a page without layouts too
- **THEN** the layout's page is written as before the call, without a `lang`; the other page's `html` element carries `lang="pt-BR"`, its head digest is the one it had before the call, and its frame digest is another
