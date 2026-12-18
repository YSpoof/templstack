# Proposal

## Why

The default document wrote `<html>` with no `lang`, so a page without a
layout of its own failed the first accessibility check (WCAG 3.1.1, language
of page) and a screen reader chose the voice by guess. The document is the
framework's, so the framework decides a default and lets the application
name its own language, without writing a root layout for it.

## What Changes

- The default document writes `<html lang="en-US">`.
- `ui.Lang(tag)` replaces the language of the default document; `ui.Lang("")`
  restores the default; the document never goes without a `lang`.
- A tag must be of the form of a BCP 47 language tag, checked at the call
  (a start-up call): subtags of 1 to 8 ASCII letters or digits joined by
  hyphens, at most 35 characters. A tag outside that form panics, naming it.
  No registry is read.
- A page under a layout of its own is not touched: the layout writes its own
  `html` element. The frame digest counts the `lang`; the head digest does
  not.

## Capabilities

### Modified Capabilities

- `page-rendering`: "The default document".

## Out of scope

A language per request (write a root layout); checking a tag against the
registry of subtags; `lang` attributes inside a page.
