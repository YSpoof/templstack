# Formatting

Package `github.com/yspoof/templstack/format` writes dates, numbers, money and
case the same way on the server and in the browser. Each function has a
JavaScript twin in `browser/format.js`; a reactive expression that calls the
function runs the twin, so a value that changes in the browser shows the text
the server would have written. A few standard calls map to exact twins too:
`strings.ToUpper`, `strings.ToLower`, `url.QueryEscape`, `url.PathEscape` and
`templ.URL`.

```go
import "github.com/yspoof/templstack/format"

<p>{ format.Date(t.DueMs, format.DMY, -180) }</p>
<p>{ format.Money(total.Get(), format.BRL) }</p>
<span>{ format.Number(n.Get(), format.PT) + " " + format.Plural(n.Get(), "item", "itens") }</span>
```

The package is imported by name; an alias works (the call is recognized by the
function it names). An application wraps a fixed argument in a function of its
own, which an expression may call too:

```go
func Dia(ms int) string { return format.Date(ms, format.DMY, -180) }
```

## Rules common to all

- Every function is total: an argument outside its domain gives `""` on both
  sides, never a panic or an exception.
- Nothing reads a locale, a time zone database or the clock. Month and weekday
  names, separators and currency signs are literal tables of both sides; there
  is no `Intl`.
- A constant argument of the package's own types (`Layout`, `Style`,
  `Currency`) that none of its constants holds is a translation error:
  `format.Date: "02 Jan" is not one of the constants of format.Layout`. A value
  that is not constant is checked when the call runs and gives `""`.
- A string the browser holds with a lone surrogate (from an input's value) is
  read as U+FFFD, the string Go receives for it through the wire: every twin
  that reads a string, and `Plural`'s result, give Go's result for that
  string.

## Functions

| Call | Result on both sides |
| --- | --- |
| `format.Date(ms, layout, offset)` | the instant `ms` (Unix milliseconds) at a fixed offset of `offset` minutes east of UTC, `-840` to `840`, in one of the layouts below; `""` for an offset out of range, a local time outside the years 1 to 9999 or another layout |
| `format.Number(n, style)` | `n` in decimal, grouped by three: `-9.223.372.036.854.775.808` for the smallest `int` in `PT` |
| `format.Decimal(units, places, style)` | `units / 10^places` with exactly `places` decimals (0 to 18), by integer digit work: `1.234,56` for `123456, 2, PT`, `-0,05` for `-5, 2, PT` |
| `format.Money(cents, currency)` | `R$ 1.234,56` (U+00A0 after `R$`) and `-R$ 1.234,56` for `BRL`; `$1,234.56` and `-$1,234.56` for `USD`; `""` for another currency |
| `format.Fixed(f, places, style)` | `f` with exactly `places` decimals (0 to 18), rounded half away from zero on `f`'s exact binary value: `3` for `2.5`, `1.00` for `1.005` (which is 1.00499…); no minus when every digit is zero; `""` for NaN, an infinity or `|f|` from `1e21` |
| `format.Plural(n, one, other)` | `one` when `n` is 1 or -1, else `other`: the word only |
| `format.UpperFirst(s)` | the first code point through Go's `unicode.ToUpper`, the rest as it is: `Quinta-feira` |
| `strings.ToUpper(s)`, `strings.ToLower(s)` | Go's simple mapping per code point: `ß` stays, a final `Σ` lowers to `σ`, `İ` lowers to `i` |
| `url.QueryEscape(s)` | every byte but `A-Z a-z 0-9 - _ . ~` as `%XX` in upper-case hex, a space as `+` |
| `url.PathEscape(s)` | the same, but `$ & + : = @` stay and a space is `%20` |
| `templ.URL(s)` | `s`, or `about:invalid#TemplFailedSanitizationURL` when the part before the first colon holds no slash and is not `http`, `https`, `mailto`, `tel`, `ftp` or `ftps` (compared as `strings.EqualFold` does) |

The conversion `templ.SafeURL(s)` translates to `s` itself: it skips the
sanitizer on both sides, as in templ.

### Date layouts

Output for 2026-12-17 14:05:09 local time at offset -180. Numeric fields are
zero-padded (year 4 digits, the others 2) but the day of the named forms.

| Constant | Output |
| --- | --- |
| `ISODate` | `2026-12-17` |
| `ISODateTime` | `2026-12-17T14:05:09-03:00` (`Z` at offset 0; no milliseconds) |
| `DMY` | `17/12/2026` |
| `DMYHM` | `17/12/2026 14:05` |
| `MDY` | `12/17/2026` |
| `HM` | `14:05` |
| `HMS` | `14:05:09` |
| `DateLongPT` | `17 de dezembro de 2026` |
| `DateShortPT` | `17 dez 2026` |
| `MonthYearPT` | `dezembro de 2026` |
| `WeekdayPT` | `quinta-feira` |
| `DateLongEN` | `December 17, 2026` |
| `DateShortEN` | `Dec 17, 2026` |
| `MonthYearEN` | `December 2026` |
| `WeekdayEN` | `Thursday` |

The calendar is the proleptic Gregorian one without leap seconds on both sides:
Go's `time` in UTC and the `getUTC*` fields of a JavaScript `Date`, which
ECMAScript defines by arithmetic. The offset is fixed: BRT is -03:00 since
2019, so an instant before 2019 in a former daylight-saving period shows one
hour off. A capitalised weekday is `format.UpperFirst(format.Date(...))`.

### Styles and currencies

| Style | Group | Decimal |
| --- | --- | --- |
| `PT` | `.` | `,` |
| `EN` | `,` | `.` |
| `Plain` | none | `.`, for the value of a number input |

`Money` knows `BRL` and `USD`. Another currency is `Decimal` and a literal:
`format.Decimal(cents, 2, format.PT) + " €"`.

## Deliberately not provided

Computed in the resource and sent as a string instead:

- anything locale-aware beyond the two literal tables: `Intl`, collation,
  plural rules of other languages, ordinals, spelled-out numbers;
- time zones by name, daylight-saving rules, relative time (`há 3 min`), and
  `time.Now()` in any form: it reads the clock, so the server's text and the
  browser's would differ;
- `fmt.Sprintf` and its verbs: join with `+`;
- `strings.Title`, `strings.EqualFold`, `url.Values` and maps: a function with
  a `switch` returning constants is the table form that translates.

## How agreement is tested

- `browser/testdata/format.json`: hand-written rows, at least 20 per call, at
  every edge named above, read by `format/format_test.go` (Go) and
  `browser/test/format.test.mjs` (Node).
- `format/differential_test.go`: 2,000 generated calls per twin from a fixed
  seed (`FORMAT_SEED` chooses another), Go's results sent to node, where
  `browser/test/formatCheck.mjs` runs the twins; and every code point but the
  surrogates through both case mappings.
- `browser/caseTable.js` is Go's `unicode.CaseRanges`, generated. When a Go
  release updates Unicode, `TestCaseTableCurrent` fails until the table is
  written again:

  ```
  scripts/capped.sh go generate ./format
  ```

- A new function needs its Go body, its twin, table rows, a generator of the
  differential, a `stdCalls` entry in `internal/transpile/stdcall.go` and a row
  here; `TestEveryFunctionCovered` and `TestEveryFormatFunction` check them.
