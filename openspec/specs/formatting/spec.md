# formatting Specification

## Purpose

TBD - created by archiving change formatting-vocabulary. Update Purpose after archive.

## Requirements

### Requirement: Every function is total and agrees on both sides
Each function of package `format` SHALL have a JavaScript twin in `browser/format.js` that a reactive expression runs, and the twin SHALL give the same text as the Go function for every argument. An argument outside a function's domain SHALL give `""` on both sides, never a panic or an exception. No function SHALL read a locale, a time zone database or the clock; names of months and weekdays, separators and currency signs SHALL be literal tables of both sides. Each function SHALL have its Go body, its twin, rows in the shared table, a generator of the differential, a `stdCalls` entry and a row in `docs/format.md`.

#### Scenario: The shared table
- **WHEN** every row of `browser/testdata/format.json` is run through the Go function and through its twin
- **THEN** both give the row's text, and each call has at least 20 rows

#### Scenario: The differential
- **WHEN** 2,000 calls of each function are generated from a fixed seed and Go's results are checked by `browser/format.js` in node
- **THEN** every result agrees, and so does every code point's case mapping

#### Scenario: A function without its twin
- **WHEN** an exported function of the package has no table call, no generator, no `stdCalls` entry, no export in `browser/format.js` or `browser/expr.js`, or no row in `docs/format.md`
- **THEN** a test fails naming the function

### Requirement: Dates
`format.Date(ms, layout, offset)` SHALL write the instant `ms` (Unix milliseconds) at the fixed offset `offset` (minutes east of UTC) in one of the layouts `ISODate` (`2026-12-17`), `ISODateTime` (`2026-12-17T14:05:09-03:00`, `Z` at offset 0, no milliseconds), `DMY` (`17/12/2026`), `DMYHM` (`17/12/2026 14:05`), `MDY` (`12/17/2026`), `HM` (`14:05`), `HMS` (`14:05:09`), `DateLongPT` (`17 de dezembro de 2026`), `DateShortPT` (`17 dez 2026`), `MonthYearPT` (`dezembro de 2026`), `WeekdayPT` (`quinta-feira`), `DateLongEN` (`December 17, 2026`), `DateShortEN` (`Dec 17, 2026`), `MonthYearEN` (`December 2026`) and `WeekdayEN` (`Thursday`), numeric fields zero-padded (the year to 4 digits, the others to 2, but not the day of the named forms). The calendar SHALL be the proleptic Gregorian one without leap seconds. It SHALL give `""` for an offset outside -840 to 840, a local time outside the years 1 to 9999 and a layout that is not one of the constants.

#### Scenario: Every layout
- **WHEN** the instant 1797527109000 is written at offset -180 in each layout
- **THEN** the results are those listed above

#### Scenario: Other offsets
- **WHEN** the same instant is written as `ISODateTime` at offsets 0, 330, 840, -840 and -45
- **THEN** the results are `2026-12-17T17:05:09Z`, `2026-12-17T22:35:09+05:30`, `2026-12-18T07:05:09+14:00`, `2026-12-17T03:05:09-14:00` and `2026-12-17T16:20:09-00:45`

#### Scenario: Before 1970
- **WHEN** the instants -1 and -1500 are written at offset 0
- **THEN** `ISODateTime` gives `1969-12-31T23:59:59Z`, `WeekdayPT` gives `quarta-feira` and `HMS` of -1500 gives `23:59:58`

#### Scenario: The ends of the range
- **WHEN** the instants -62135596800000 and 253402300799999 are written as `ISODateTime` at offset 0
- **THEN** the results are `0001-01-01T00:00:00Z` and `9999-12-31T23:59:59Z`, and -62135596800001 and 253402300800000 give `""`

#### Scenario: A local time beyond the years
- **WHEN** the instant -62135596860001 is written at offset 1, or 253402351200000 at offset -840
- **THEN** the result is `""`, and one millisecond earlier or later (-62135596860000, 253402351199999) is written

#### Scenario: An offset out of range
- **WHEN** the offset is 841, -841 or 9223372036854775807
- **THEN** the result is `""`

#### Scenario: A layout that is not a constant
- **WHEN** the layout is `02 Jan`, `""` or `DMY` (not `dmy`) in a value that is not constant
- **THEN** the result is `""`

### Requirement: Numbers
`format.Number(n, style)` SHALL write `n` in decimal with its digits grouped by three from the right; `format.Decimal(units, places, style)` SHALL write `units / 10^places` with exactly `places` decimals, the integer part grouped, by integer digit work (no float). The styles SHALL be `PT` (group `.`, decimal `,`), `EN` (group `,`, decimal `.`) and `Plain` (no group, decimal `.`). The smallest and the largest `int` SHALL be exact. A zero SHALL have no minus; `Decimal` of -5 with 2 places SHALL give `-0,05` in `PT`. `Decimal` SHALL give `""` for places outside 0 to 18, and both functions SHALL give `""` for a style that is not one of the constants.

#### Scenario: Grouping
- **WHEN** `Number` is called with 1000 in `PT`, -1000 in `EN`, 1234567 in `Plain`
- **THEN** the results are `1.000`, `-1,000` and `1234567`

#### Scenario: The extremes
- **WHEN** `Number` is called with -9223372036854775808 in `PT` and in `Plain`, 9223372036854775807 in `PT`
- **THEN** the results are `-9.223.372.036.854.775.808`, `-9223372036854775808` and `9.223.372.036.854.775.807`

#### Scenario: Decimals
- **WHEN** `Decimal` is called with (123456, 2, `PT`), (-5, 2, `PT`), (12, 5, `PT`), (123456789, 3, `Plain`) and (1, 18, `EN`)
- **THEN** the results are `1.234,56`, `-0,05`, `0,00012`, `123456.789` and `0.000000000000000001`

#### Scenario: Places out of range
- **WHEN** `Decimal` is called with 19 places, -1 places or 9223372036854775807 places
- **THEN** the result is `""`

#### Scenario: An unknown style
- **WHEN** the style of `Number` is `PT` in capitals or `""`, or the style of `Decimal` is `xx`, in a value that is not constant
- **THEN** the result is `""`

### Requirement: Money
`format.Money(cents, currency)` SHALL write `cents` with two decimals: `R$ 1.234,56` for `BRL`, with U+00A0 after `R$` and `.` grouping, and `$1,234.56` for `USD`, the minus before the sign (`-R$ 1.234,56`, `-$1,234.56`). It SHALL give `""` for another currency.

#### Scenario: Brazilian reais
- **WHEN** `Money` is called with 123456, -123456 and -5 in `BRL`
- **THEN** the results are `R$` U+00A0 `1.234,56`, `-R$` U+00A0 `1.234,56` and `-R$` U+00A0 `0,05`

#### Scenario: Dollars
- **WHEN** `Money` is called with 123456, -1 and -9223372036854775808 in `USD`
- **THEN** the results are `$1,234.56`, `-$0.01` and `-$92,233,720,368,547,758.08`

#### Scenario: Another currency
- **WHEN** the currency is `eur`, `BRL` in capitals or `""` in a value that is not constant
- **THEN** the result is `""`

### Requirement: Fixed decimals of a float
`format.Fixed(f, places, style)` SHALL write `f` with exactly `places` decimals (0 to 18), rounded half away from zero on `f`'s exact binary value, the integer part grouped as `Number` does. A result whose digits are all zero SHALL have no minus. It SHALL give `""` for NaN, an infinity, `|f|` from 1e21, places outside 0 to 18 and a style that is not one of the constants.

#### Scenario: Half away from zero
- **WHEN** `Fixed` is called with 2.5, -2.5 and 0.5 with 0 places
- **THEN** the results are `3`, `-3` and `1`

#### Scenario: The exact binary value
- **WHEN** `Fixed` is called with 1.005 and 2 places in `EN`
- **THEN** the result is `1.00`, because the value is 1.00499999999999989...

#### Scenario: No minus on zero
- **WHEN** `Fixed` is called with -0.001 and 2 places in `PT`, and with negative zero and 2 places in `EN`
- **THEN** the results are `0,00` and `0.00`

#### Scenario: Large values
- **WHEN** `Fixed` is called with 1e20 and 0 places in `Plain`, and with 999999999999999868928 and 2 places in `EN`
- **THEN** the results are `100000000000000000000` and `999,999,999,999,999,868,928.00`

#### Scenario: Outside the domain
- **WHEN** `Fixed` is called with 1e21, NaN, an infinity, 19 places or -1 places
- **THEN** the result is `""`

### Requirement: Plural words
`format.Plural(n, one, other)` SHALL give `one` when `n` is 1 or -1, otherwise `other`: the word only, with no rule of any other language.

#### Scenario: One and the others
- **WHEN** `Plural` is called with 1, -1, 0, 2, 11 and 21 and the words `item` and `itens`
- **THEN** the results are `item`, `item`, `itens`, `itens`, `itens` and `itens`

#### Scenario: Empty words
- **WHEN** `Plural(1, "", "x")` and `Plural(0, "x", "")` are called
- **THEN** both give `""`

### Requirement: Upper case of the first letter
`format.UpperFirst(s)` SHALL map the first code point of `s` through Go's `unicode.ToUpper` (the simple mapping, not title case) and leave the rest as it is; the empty string gives `""`.

#### Scenario: The first letter
- **WHEN** `UpperFirst` is called with `quinta-feira`, `ação`, `ǆemal` and `ǅemal`
- **THEN** the results are `Quinta-feira`, `Ação`, `Ǆemal` and `Ǆemal`

#### Scenario: A letter with no simple upper case
- **WHEN** `UpperFirst` is called with `ß`, `ﬁx` and `ŉ`
- **THEN** each result is its argument

### Requirement: Case mapping of strings
`strings.ToUpper` and `strings.ToLower` in an expression SHALL give Go's result for every string: the simple mapping of each code point from Go's `unicode` table, so that `ß` stays, `ǆ` `ǅ` `ǉ` map to `Ǆ` `Ǆ` `Ǉ`, a `Σ` lowers to `σ` (never to a final `ς` by position), `İ` lowers to `i` and `ſ` and `µ` upper to `S` and `Μ`. The browser SHALL map through `browser/caseTable.js`, generated from Go's `unicode.CaseRanges`, and never call `toUpperCase` or `toLowerCase` for them; the table SHALL be regenerated with `go generate ./format` when a Go release changes Unicode.

#### Scenario: Upper case
- **WHEN** `ToUpper` is called with `straße`, `ǆ ǅ ǉ`, `i ı`, `ſ`, `µ`, `ÿ` and `ς σ`
- **THEN** the results are `STRAßE`, `Ǆ Ǆ Ǉ`, `I I`, `S`, `Μ`, `Ÿ` and `Σ Σ`

#### Scenario: Lower case
- **WHEN** `ToLower` is called with `ΟΔΟΣ`, `AΣ`, `İ`, `ẞ`, `K` (Kelvin sign U+212A) and `Ω` (Ohm sign U+2126)
- **THEN** the results are `οδοσ`, `aσ`, `i`, `ß`, `k` and `ω`

#### Scenario: Beyond the plane
- **WHEN** `ToUpper` is called with Deseret `𐐨𐐩` and `ToLower` with `𐐀𐐁`
- **THEN** the results are `𐐀𐐁` and `𐐨𐐩`

#### Scenario: Every code point
- **WHEN** the differential checks every code point but the surrogates against Go's `unicode.ToUpper` and `unicode.ToLower`
- **THEN** the browser maps each as Go does

#### Scenario: A stale table
- **WHEN** `browser/caseTable.js` is not the table of the running Go's `unicode` package
- **THEN** `TestCaseTableCurrent` fails and tells how to regenerate it

#### Scenario: No native case calls
- **WHEN** `browser/format.js` is read for calls of `toUpperCase` and `toLowerCase`
- **THEN** the only one is in the scheme check of `templ.URL`

### Requirement: Escapes
`url.QueryEscape(s)` SHALL write every byte of `s`'s UTF-8 but `A-Z a-z 0-9 - _ . ~` as `%XX` in upper-case hexadecimal, a space as `+`. `url.PathEscape(s)` SHALL write the same but leave `$ & + : = @` as they are and write a space as `%20`.

#### Scenario: Query
- **WHEN** `QueryEscape` is called with `a b!'()*~`, `a+b c`, `/path?q#f`, `é` and `😀`
- **THEN** the results are `a+b%21%27%28%29%2A~`, `a%2Bb+c`, `%2Fpath%3Fq%23f`, `%C3%A9` and `%F0%9F%98%80`

#### Scenario: Path
- **WHEN** `PathEscape` is called with `a b`, `a/b`, `$&+:=@`, `user@example.com`, `a;b,c?d` and `#frag`
- **THEN** the results are `a%20b`, `a%2Fb`, `$&+:=@`, `user@example.com`, `a%3Bb%2Cc%3Fd` and `%23frag`

#### Scenario: Control characters and a percent sign
- **WHEN** either function is called with the bytes U+0000, U+0001, tab, newline, carriage return, U+001F and U+007F, and with `100%`
- **THEN** each is written as `%XX`, and `100%` as `100%25`

### Requirement: templ.URL
`templ.URL(s)` in an expression SHALL give `s`, or `about:invalid#TemplFailedSanitizationURL` when the part before the first colon holds no slash and is not `http`, `https`, `mailto`, `tel`, `ftp` or `ftps` (compared as `strings.EqualFold` does, `ſ` read as `s`). A string without a colon, or whose colon follows a slash, SHALL be kept. The conversion `templ.SafeURL(s)` SHALL give `s` itself on both sides: it skips the sanitizer, as in templ.

#### Scenario: Allowed schemes
- **WHEN** `templ.URL` is called with `https://example.com/a?b=c`, `HTTPS://x`, `mailto:a@b.c`, `tel:+5511`, `ftp://x` and `ftps://x`
- **THEN** each is kept

#### Scenario: Other schemes
- **WHEN** `templ.URL` is called with `javascript:alert(1)`, `JavaScript:alert(1)`, `data:text/html,x`, `:x`, `?q=a:b` and ` http://x`
- **THEN** each gives `about:invalid#TemplFailedSanitizationURL`

#### Scenario: No scheme
- **WHEN** `templ.URL` is called with `/a:b`, `a/b:c`, `no-colon` and `""`
- **THEN** each is kept

#### Scenario: Letters that fold to a scheme
- **WHEN** `templ.URL` is called with `httpſ://x`, `maİlto:x` and `maılto:x`
- **THEN** the first is kept (`ſ` reads as `s`) and the others give the invalid URL

#### Scenario: A conversion to SafeURL
- **WHEN** `templ.SafeURL(s)` is translated
- **THEN** the expression is `(s) => s`

### Requirement: Strings read as well-formed
A string the browser holds with a lone surrogate (from an input's value) SHALL be read as U+FFFD, the string Go receives for it through the wire: every twin that reads a string, and the result of `Plural`, SHALL give Go's result for that string.

#### Scenario: The wire reading
- **WHEN** the JSON string `"a\udc00b"` is read for Go
- **THEN** it is `a�b`

#### Scenario: Twins that read a string
- **WHEN** `ToUpper` is called with `a\udc00b` and `a\ud800`, `ToLower` with `\ud801` and `A\udfffB`, `UpperFirst` with `\udc00a`, and `QueryEscape` and `PathEscape` with `a\udc00`
- **THEN** the results are `A�B`, `A�`, `�`, `a�b`, `�a`, `a%EF%BF%BD` and `a%EF%BF%BD`

#### Scenario: A word with a lone surrogate
- **WHEN** `Plural(1, "a\udc00", "b")` is called
- **THEN** the result is `a�`

### Requirement: templ.URL of a function value's result in views and blocks
A view or a block that writes `href={ templ.URL(link(p)) }`, with `link` a
function value a component receives (a literal of the caller's, capturing
values or not), SHALL build, and the browser SHALL write the server's bytes for
it: a link
`templ.URL` refuses (`javascript:` in any case or after a space or a tab, a
control character before it, `?q=a:b`, `a:b/c`) is
`about:invalid#TemplFailedSanitizationURL`, and one it keeps (`//host/x`,
`./a:b/c`) is written as it is.

#### Scenario: A pager in a block
- **WHEN** a block over the string `s` passes a pager `templ.URL` links, literals returning `s` and `s` with the page, for each text of the suite and for ` JaVaScRiPt:alert(1)`, `//host/x`, `?q=a:b`, `a:b/c`, `./a:b/c` and `"\x01javascript:x"`
- **THEN** the browser's markup of each block equals the server's byte for byte, and at least one link was refused (`internal/coherence/blocks` `TestURLPagerCoherence`)

#### Scenario: A pager in a page's view
- **WHEN** a page gives the pager hostile links (`javascript:`, ` JaVaScRiPt:`, `java\tscript:`, `//host/`, `?q=a:b&page=`, `a:b/`, `./a:b/`, `MailTo:`) and, in a block over `Query("page")`, links built with `url.QueryEscape`, at `/urlpager` and `/urlpager?page=3`
- **THEN** the view's render equals the server's (`internal/coherence/pages` `TestPagesCoherence`)
