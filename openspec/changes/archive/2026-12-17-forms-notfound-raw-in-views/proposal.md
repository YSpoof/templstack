# Proposal

## Why

A block or a view that wrote a form's attributes, fields or errors
(`f.Attrs()`, `f.Field(path)`, `f.ErrorFor(path)`), called `ui.NotFound`, or
wrote `templ.Raw` stayed on the server, though the browser's builder wrote
them (`formRender.js`: `b.formAttrs`, `b.formField`, `b.errorFor`, `b.raw`).
So a page with a form, a page that shows its own 404 or one that writes
trusted HTML could not render in the browser on navigation. The stops that
kept pages on the server also said little: `reads the request` named no way
out, and `calls ui.Fail` named none that kept the rule.

## What Changes

- A view or a block writes a form's `Attrs`, `Field` and `ErrorFor`, an
  instance (`f.At(key)`) and a form passed to a component, and renders as the
  server does: on a normal render and after a failed submission (the errors
  and the texts sent), with every field kind. Each form construct the browser
  cannot reproduce stops with a message that names the rewrite.
- A view navigation writes the form actions for the destination page, not for
  the page left; an instance starts from the errors the page's table holds for
  it; the form's module loads only where a form is rendered.
- `ui.NotFound(c)` in a view or a block builds: the browser writes `c`'s body,
  a component of the module called directly, or nothing for `nil`; only a
  document's answer carries the 404.
- `templ.Raw(s)` of a string the browser computes builds (`b.raw`); `templ.Raw`
  of HTML Go computes at render, or with errors, stops.
- The `ctx` rule: in a view or a block the template's `ctx` appears only as the
  first argument of a function of the framework's module that reads data
  (`State`, `Query`, `res.Get`); any other use stops with one message that names
  the ways out, and a `ui` function given `ctx` (`ui.Cookie`, `ui.Request`,
  `ui.Flashed`, ...) and a value of the request stop with the rewrite that reads
  the same data in the browser.
- `ui.Fail`, `ui.Redirect`, `ui.Moved`, a package variable and a page written
  in Go stop with a message that says what to write instead.
- A component marked `//templstack:server` is never built for the browser, and
  a page or a block that calls it stops, naming how to place it as an island.

## Capabilities

### Modified Capabilities

- `forms`: forms in views and blocks, the stops, the sentence that the
  generator does not write the form methods.
- `page-views`: `ui.NotFound`, `templ.Raw`, the `ctx` rule, the messages of the
  stops, the server mark; the sentences that `ui.NotFound` stops a view.

## Out of scope

`ui.Fail`, `ui.Redirect` and `ui.Moved` in a view; a `ui.NotFound` that sets
the status in the browser; a form's rows beyond what the form's spreads write.
