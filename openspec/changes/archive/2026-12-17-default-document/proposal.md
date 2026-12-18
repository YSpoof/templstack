# Proposal

## Why

A page of a tree without a root layout, a `bare` page and an error page
without layouts wrote the whole document itself, so it had no page region,
no frame, no head region and no view, and did not take part in navigation in
place. Every application had to write a root layout to get the framework's
features, and a page that forgot `ui.Scripts()` silently lost the runtime.

## What Changes

- `ui.Document(children)` is the framework's default document: the doctype,
  `<html>`, a head with the charset, the viewport, `ui.Styles()` in a program
  with a stylesheet and `ui.Scripts()`, then the children in `<body>`. It has
  no title and no `lang`.
- The generated route handler renders a route with no layout (also an error
  page) as `Document(PageRegion(page))`: every page has a page region, a
  frame digest, a head region and, with views, a view (`Page.Region` is
  always true; `TreeSpec.Views` lists every page).
- Children whose output starts, after white space and comments, with a
  doctype or an `html` element fail the render with one message: a page does
  not write the document; a failing page answers with the error page, which
  renders in the default document too.
- `//templstack:page bare` means no application layout: the page renders in
  the default document.
- A support package of its own provides `Document(children C) C` beside
  `Wrap` and `PageRegion`.

## Capabilities

### Modified Capabilities

- `page-rendering`: "The page region" (every page has one); added
  requirement for the default document.
- `routing`: "Breaking out of layouts" (`bare` renders in the default
  document).

## Out of scope

A title, a `lang` attribute, a favicon, classes on the body or a stylesheet
other than the program's (an application writes a root layout for these), and
a check at generation that a page template writes no document (the render
refuses it).
