# Proposal

## Why

The generator refused a page template that wrote the document, and
`ui.Document` refused children that started with a doctype or an `html`
element, but a page could still write it through a component it called, in
its package or another, or write only a `<head>` or a `<body>`; the render
failed at every request and nothing said which component. `ui.Styles` and
`ui.Scripts` in a page wrote a second runtime element and second preload
links inside the framework's document, and in a block or a view they stopped
with a message that named `ui.Head`.

## What Changes

- A page or an error page whose own template, or a component it calls of its
  package or another, writes a doctype, `<html>`, `<head>` or `<body>`, or
  calls `ui.Styles` or `ui.Scripts`, is an error at generation, at the call,
  naming the callee's place; the message of a page marked `bare` says what
  `bare` meant and points to `csr=false`.
- `ui.Document` refuses children whose output starts with `<head` or `<body`,
  as it does with a doctype and `<html`.
- `ui.Styles` and `ui.Scripts` write once per page render: the framework's
  document claims both before it renders the page.
- In a block or a view `ui.Styles` and `ui.Scripts` stop with a message of
  their own (the head of a layout), another component of package `ui` with
  another.
- `-explain=all` classes the stop of a statement the browser cannot run as
  `stmt`, whatever the statement reads, except an assignment that reads `ctx`
  (`ctxRead`).

## Capabilities

### Modified Capabilities

- `page-modes`: "A page does not write the document".
- `page-rendering`: "Pages do not write the document"; added, the stylesheet
  and the runtime written once.
- `reactive-structure`: `ui.Styles` and `ui.Scripts` in a block or a view.
- `page-views`: the class of a statement's stop.

## Out of scope

A component written in Go that writes the document: only the render finds it
(`ui.Document` refuses it).
