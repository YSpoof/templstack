# Proposal

## Why

A shard placed inside `<svg>` or `<math>` lost its drawing on its first
update: the runtime parsed the answer through a template element, in the
context of HTML, so `<circle>` or `<mn>` became unknown elements of HTML,
which the morph would not keep for the SVG and MathML ones and put in their
place. The page's own first render, parsed by the browser where the shard
stands, was right.

## What Changes

- A shard's answer is parsed as the children of an element like the
  placement's parent element (its name, namespace and `encoding`), made in
  the template's inert document, when that parent is of SVG or MathML; the
  parser then applies its own rules there, HTML again in a `foreignObject`,
  an `mtext` or an `annotation-xml` of HTML encoding. Elsewhere the template
  parses as before, rows and options included.
- `parseHtml(html, doc, parent)` takes the parent as an optional third
  argument.

## Capabilities

### New Capabilities

### Modified Capabilities

- `shards`: "Shard content is updated in place" parses the response where
  the shard is placed.
