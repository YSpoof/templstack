# Proposal

## Why

A reactive expression runs in the browser; the same expression rendered by
the server must show the same text. Dates, numbers, money, plural words and
case are the text a page writes most, and the browser's `Intl` and
`toUpperCase` do not agree with Go (or with themselves from one machine to
the next). The expression vocabulary had no function for them, so an
application wrote a table of its own or a string that differed after the
first change in the browser.

## What Changes

- Package `format`: `Date`, `Number`, `Decimal`, `Money`, `Fixed`, `Plural`
  and `UpperFirst`. Each has a JavaScript twin (`browser/format.js`) that a
  reactive expression runs; the two give the same text for every argument.
- Every function is total: an argument outside its domain gives `""`.
  Nothing reads a locale, a time zone database or the clock.
- A string the browser holds with a lone surrogate is read as U+FFFD, the
  string Go receives.
- Standard calls with exact twins: `strings.ToUpper` and `strings.ToLower`
  (Go's simple case mapping, by a generated table, `browser/caseTable.js`),
  `url.QueryEscape`, `url.PathEscape` and `templ.URL` (and the conversion
  `templ.SafeURL`).
- A constant argument of the package's own types that none of its constants
  holds is a translation error naming the function and the type.
- Agreement is tested by a shared table (`browser/testdata/format.json`), a
  generated differential run in node and a check that the case table is
  current.

## Capabilities

### New Capabilities

- `formatting`: the functions of package `format`, the case mapping and the
  escapes.

### Modified Capabilities

- `expression-translation`: the calls of package `format` and the standard
  calls that map to twins; the constant arguments they check.

## Out of scope

Anything locale-aware (`Intl`, collation, plural rules of other languages),
time zones by name, relative time, `time.Now()`, `fmt.Sprintf`,
`strings.Title`, `strings.EqualFold`, `url.Values`.
