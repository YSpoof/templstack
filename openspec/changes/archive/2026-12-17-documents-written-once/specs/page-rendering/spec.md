# Spec Delta

## MODIFIED Requirements

### Requirement: Pages do not write the document
Children of `ui.Document` whose output starts, after white space and
comments (the page region's start comment among them), with a doctype or an
`html`, `head` or `body` element, in any case, SHALL fail the render with
`pages do not write the document: the root layout or the framework's default
document writes it; remove <!DOCTYPE>, <html>, <head> and <body> and set the
title with ui.Head`, and nothing is written. Any other output, an empty one,
`<htmlx>`, `<header>`, `<bodyx>` and a doctype inside a comment included, SHALL
be written as it is. A page that fails so answers 500 with the error page,
which renders in the default document, once.

#### Scenario: A document in the children
- **WHEN** the children are `<!DOCTYPE html><html>...`, ` <!doctype html>`, `<HTML lang=en>`, `<!-- x --> <html>`, `<html>`, `<head><title>t</title></head>`, `<!-- x -->\n<BODY class=x>`, `<body>` or `<head/>`
- **THEN** the render fails with that message and writes nothing

#### Scenario: Anything else
- **WHEN** the children are empty, `<p>a</p>`, `<htmlx>`, `<!-- <html> -->text`, `<!--`, `<header>`, `<bodyx>` or `<p><body></p>`
- **THEN** they are written inside `<body>` as they are

#### Scenario: A page function that writes the document
- **WHEN** a Go page returns `<!DOCTYPE html><html>...` and is requested
- **THEN** the answer is 500, the error page `oops 500` in the default document, and the body holds one doctype

## ADDED Requirements

### Requirement: The stylesheet and the runtime are written once per render
`ui.Styles` and `ui.Scripts` SHALL write once in a page render: the first call
in a render writes, a second call writes nothing. `ui.Document` SHALL claim
both before it renders the page, so that a Go page that calls them inside the
framework's default document writes nothing of its own and the document keeps
the stylesheet and the runtime in its head; under a layout that writes them,
the page's calls SHALL write nothing. A render without a page's handler (no head
state) SHALL write every call.

#### Scenario: A page that calls them in the default document
- **WHEN** a layout-less Go page calls `ui.Styles()` and `ui.Scripts()` in the framework's document in a program with a stylesheet
- **THEN** the answer holds one stylesheet link and one runtime element, both in the head

#### Scenario: Under a layout that writes them
- **WHEN** a layout writes `ui.Scripts()` in its head and its page calls it again
- **THEN** the answer holds one runtime element, the layout's
