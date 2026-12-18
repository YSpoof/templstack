## MODIFIED Requirements

### Requirement: The page region
The generated route handler SHALL render every page and error page inside
`ui.PageRegion`, which writes `<!--ts& TOKEN page-->` before the page's output
and `<!--/ts& TOKEN-->` after it: inside its layouts, or, when it has none,
inside the framework's default document. Visitor text cannot form the
comments, and markup without the render's token is not a region.

#### Scenario: Region around the page
- **WHEN** a page inside the root layout is rendered
- **THEN** its output stands between the two region comments of the render's token

#### Scenario: A page that writes the document
- **WHEN** a page without layouts is rendered, and it writes no document of its own
- **THEN** the document starts with the default document's `<!DOCTYPE html>` and the page's output stands between the region comments in `<body>`

## ADDED Requirements

### Requirement: The default document
`ui.Document` SHALL write, around its children, `<!DOCTYPE html><html><head>`,
`<meta charset="utf-8">`, `<meta name="viewport" content="width=device-width,
initial-scale=1">`, `ui.Styles()` only in a program with a stylesheet, then
`ui.Scripts()`, `</head><body>`, the children and `</body></html>`, with no line
breaks, no title and no `lang` attribute. The head region, the head digest and
the frame digest SHALL work as under a layout, and not depend on the title or
the page's content. A page whose route is `csr=false` SHALL have no script
element, no preload link and no head or frame attribute in it.

#### Scenario: The document of a page
- **WHEN** a page without layouts sets its title with `ui.Head`, on a document load and on a server navigation
- **THEN** the head holds the charset, the viewport and the runtime's modules, the head region holds the title, the page stands in a region in `<body>`, and a navigation's head carries the script element instead of the preload links

#### Scenario: The digests do not depend on the page
- **WHEN** two pages without layouts have another title and another content
- **THEN** their head digests and frame digests are equal

#### Scenario: A program with a stylesheet
- **WHEN** the program has a stylesheet
- **THEN** its link stands after the viewport and before the runtime's preload links

#### Scenario: A page that renders no runtime
- **WHEN** a `csr=false` page without layouts is requested
- **THEN** the answer starts with the default document and holds no `<script` and no `modulepreload`

### Requirement: Pages do not write the document
Children of `ui.Document` whose output starts, after white space and
comments (the page region's start comment among them), with a doctype or an
`html` element, in any case, SHALL fail the render with `pages do not write
the document: the root layout or the framework's default document writes it;
remove <!DOCTYPE>, <html>, <head> and <body> and set the title with ui.Head`,
and nothing is written. Any other output, an empty one, `<htmlx>` and a
doctype inside a comment included, SHALL be written as it is. A page that
fails so answers 500 with the error page, which renders in the default
document, once.

#### Scenario: A document in the children
- **WHEN** the children are `<!DOCTYPE html><html>...`, ` <!doctype html>`, `<HTML lang=en>`, `<!-- x --> <html>` or `<html>`
- **THEN** the render fails with that message and writes nothing

#### Scenario: Anything else
- **WHEN** the children are empty, `<p>a</p>`, `<htmlx>`, `<!-- <html> -->text` or `<!--`
- **THEN** they are written inside `<body>` as they are

#### Scenario: A page function that writes the document
- **WHEN** a Go page returns `<!DOCTYPE html><html>...` and is requested
- **THEN** the answer is 500, the error page `oops 500` in the default document, and the body holds one doctype
