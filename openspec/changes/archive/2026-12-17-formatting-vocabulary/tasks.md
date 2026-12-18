# Tasks

Rows of `browser/testdata/format.json` are checked on the Go side by
`TestTwinTable` and on the browser side by "every twin gives the table's text"
(`browser/test/format.test.mjs`); each call has at least 20 rows. `TestDifferential`
runs 2,000 generated calls of each twin and every code point's case mapping.

- [x] 1 `format.Date`: the fifteen layouts, offsets, the years 1 to 9999 (table rows `date`, `TestDifferential`)
- [x] 2 `format.Number` and `format.Decimal` (rows `number`, `decimal`)
- [x] 3 `format.Money` (rows `money`)
- [x] 4 `format.Fixed` (rows `fixed`)
- [x] 5 `format.Plural` (rows `plural`)
- [x] 6 `format.UpperFirst` (rows `upperFirst`)
- [x] 7 `strings.ToUpper`, `strings.ToLower` on Go's table (rows `toUpper`, `toLower`, `TestDifferential` every code point, `TestCaseTableCurrent`, "case mapping never calls toUpperCase or toLowerCase")
- [x] 8 `url.QueryEscape`, `url.PathEscape` (rows `queryEscape`, `pathEscape`)
- [x] 9 `templ.URL` and `templ.SafeURL` (rows `url`, `TestFormatSources` "safeURL")
- [x] 10 Lone surrogates (`TestLoneSurrogate`, the rows with `\udc00`, `\ud800`)
- [x] 11 Every function has its twin, rows, generator, a `stdCalls` entry and a row in `docs/format.md` (`TestEveryFunctionCovered`, `TestEveryFormatFunction`, "every call of the table is a twin, and expr.js exposes each")
- [x] 12 The translation: call, alias, constants as values (`TestFormatSources`)
- [x] 13 A constant outside the constants, and the calls that stay out (`internal/transpile` rejected `testdata/rejected/format.go`)
- [x] 14 Documentation: `docs/format.md`, the call table of `docs/expressions.md`
