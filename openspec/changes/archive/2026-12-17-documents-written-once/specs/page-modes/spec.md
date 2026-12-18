# Spec Delta

## MODIFIED Requirements

### Requirement: A page does not write the document
The generator SHALL report, as an error at the element, each `<!DOCTYPE>`
and each `html`, `head` and `body` element of a page template and of an error
page template (`//templstack:error`), whatever its mode and also when it is
`bare`, also among the nodes of an `if`, a `for` or a `switch`: `pages do not
write the document: the root layout or the framework's default document writes
it; remove <!DOCTYPE>, <html>, <head> and <body> and set the title with
ui.Head`. A page marked `bare` SHALL have this text followed by `; the old
//templstack:page bare is a page without a layout, whose document the framework
writes with its scripts: for a page without the runtime write
//templstack:page csr=false`. A call of a component of the module that writes
one of them, in the page's package or in another package of the module, SHALL
be an error at the call, `calls NAME, which writes a doctype (at PLACE): ` and
the message above, PLACE naming the first part the callee writes (from the
module's root for another package), also when the callee reaches it through
components of its own. A template that is no page SHALL be no error.

#### Scenario: A bare page that writes the document
- **WHEN** a `//templstack:page bare` template writes `<!DOCTYPE html>` and `<html><body>…</body></html>`
- **THEN** generation fails at the doctype and at `<html>` with the message and the sentence about `bare`

#### Scenario: A head in an if
- **WHEN** a page writes `<head>` inside an `if` and `<body>` after it
- **THEN** each is reported

#### Scenario: A component that is no page
- **WHEN** a template without `//templstack:page` writes `<!DOCTYPE html><html></html>`
- **THEN** no error is reported

#### Scenario: A component of the page's package
- **WHEN** a page marked `bare` calls `frame()`, which writes a doctype
- **THEN** generation fails at the call with `calls frame, which writes a doctype (at page.templ:37:2): pages do not write the document: ...` followed by the sentence about `bare`; an error page that calls it has the message without the sentence

#### Scenario: A component of another package
- **WHEN** a page calls `shell.Document()` of another package of the module, which writes a doctype, and `shell.Plain()`, which writes nothing of the document
- **THEN** generation fails at the call of `shell.Document` alone, with the callee's place `internal/templgen/testdata/pagedocs/shell/shell.templ:5:2`

#### Scenario: An error page
- **WHEN** an error page writes `<html>` and calls `frame()`, which writes a doctype
- **THEN** each is an error as for a page, at the element and at the call

## ADDED Requirements

### Requirement: A page does not call ui.Styles or ui.Scripts
The generator SHALL report, as an error at the call, a call of `ui.Styles` or
`ui.Scripts` in a page template or an error page template, also among the
nodes of an `if`, a `for` or a `switch`: `calls ui.Styles, which the layout or
the framework's document writes: remove it`. A call of a component of the module
that calls one of them, in the page's package or in another, SHALL be an error
at the call, `calls NAME, which calls ui.Scripts (at PLACE): the layout or the
framework's document writes it: remove it`.

#### Scenario: Itself and through a component
- **WHEN** a page writes `@ui.Styles()` and `@scripts()`, `scripts` a component that writes `@ui.Scripts()` in a `div`
- **THEN** generation fails at the first call with `calls ui.Styles, which the layout or the framework's document writes: remove it` and at the second with `calls scripts, which calls ui.Scripts (at page.templ:51:4): the layout or the framework's document writes it: remove it`
