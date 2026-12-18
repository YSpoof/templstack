## ADDED Requirements

### Requirement: The format vocabulary translates to twins
A call of a function of package `github.com/yspoof/templstack/format` in an expression SHALL translate to a call of its twin in `browser/format.js`, found by the function the call names whatever alias the package is imported under, and the constants it names (`format.DMY`, `format.PT`, `format.BRL`) SHALL reach the browser as their values. `strings.ToUpper`, `strings.ToLower`, `url.QueryEscape`, `url.PathEscape` and `templ.URL` SHALL translate to their twins, and the conversion `templ.SafeURL(s)` to `s`. A call of a standard function with no twin (`strings.Title`, `strings.EqualFold`, `url.Values`) SHALL be refused.

#### Scenario: Case and escape calls
- **WHEN** `strings.ToUpper(s) + strings.ToLower(label.Get())` is translated, and so are `"/q/" + url.PathEscape(s) + "?q=" + url.QueryEscape(t)` and `templ.URL(s)`
- **THEN** the sources are `(s, label) => ($.toUpper(s) + $.toLower(label.get()))`, `(s, t) => ((("/q/" + $.pathEscape(s)) + "?q=") + $.queryEscape(t))` and `(s) => $.url(s)`

#### Scenario: Functions of the package
- **WHEN** `format.Date(n, format.DMY, -180)` and `format.Date(n, s, 0)` are translated
- **THEN** the sources are `(n) => $.date(n, "dmy", (-180n))` and `(n, s) => $.date(n, s, 0n)`

#### Scenario: Numbers, words and an alias
- **WHEN** an expression calls `format.Decimal`, `format.Money` and `format.Fixed`, another `format.Number`, `format.Plural` and `format.UpperFirst`, and a third calls `format.Number` through an alias of the package
- **THEN** the sources are `(n, x) => (($.decimal(n, 2n, "pt") + $.money(n, "brl")) + $.fixed(x, 2n, "en"))`, `(n, s) => (($.number(n, "plain") + $.plural(n, "item", "itens")) + $.upperFirst(s))` and `(n) => $.number(n, "pt")`

#### Scenario: Every function reaches the browser
- **WHEN** an exported function of package `format` has no `stdCalls` entry, or its helper is not exported by `browser/format.js` or not re-exported by `browser/expr.js`
- **THEN** `TestEveryFormatFunction` fails naming it

#### Scenario: A call with no twin
- **WHEN** an expression calls `strings.Title(s)` or `strings.EqualFold(s, "a")`, or builds `url.Values{}`
- **THEN** translation fails with `calling strings.Title is not supported`, `calling strings.EqualFold is not supported` and a message naming `url.Values`

### Requirement: Constant arguments of the format types
A constant argument of type `format.Layout`, `format.Style` or `format.Currency` that is none of the package's constants SHALL be a translation error naming the function, the value and the type: `format.Date: "02 Jan" is not one of the constants of format.Layout`. The conversion of a constant (`format.Layout("dmy ")`, `format.Style("PT")`) SHALL be checked the same way. A value that is not constant SHALL be checked when the call runs, and give `""`.

#### Scenario: A layout
- **WHEN** `format.Date(n, "02 Jan", 0)` and `format.Date(n, format.Layout("dmy "), 0)` are translated
- **THEN** the errors are `format.Date: "02 Jan" is not one of the constants of format.Layout` and `format.Date: "dmy " is not one of the constants of format.Layout`

#### Scenario: A style
- **WHEN** `format.Number(n, "pt-BR")` and `format.Fixed(f, 2, format.Style("PT"))` are translated
- **THEN** the errors are `format.Number: "pt-BR" is not one of the constants of format.Style` and `format.Fixed: "PT" is not one of the constants of format.Style`

#### Scenario: A currency
- **WHEN** `format.Money(n, "eur")` is translated
- **THEN** the error is `format.Money: "eur" is not one of the constants of format.Currency`
