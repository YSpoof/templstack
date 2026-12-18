## MODIFIED Requirements

### Requirement: Style property names
A property name given to `Style` SHALL consist of lower-case letters, digits
and hyphens, starting with a letter, or SHALL be a custom property: two
hyphens followed by one or more ASCII letters of either case, digits, hyphens
and underscores. A custom property's name SHALL be written and set with its
case kept. Any other name SHALL be refused and the render SHALL fail. The Go
render, the generator and the browser SHALL follow one table of names
(`browser/testdata/names.json`, `styleProperties`).

#### Scenario: Custom property
- **WHEN** a template uses `Style("", "--accent", c.Get())`
- **THEN** the page renders and the property follows the signal

#### Scenario: Digit in a custom property
- **WHEN** a template uses `Style("", "--accent-2", c.Get())`
- **THEN** the page renders and the property follows the signal

#### Scenario: Case of a custom property
- **WHEN** a template uses `Style("", "--cardId", a.Get(), "--cardid", b.Get())`
- **THEN** the page renders both properties with their names as given, and each follows its own signal (`rx` `TestStyleInjection`; `browser/test/runtime.safety.test.mjs` "custom properties keep their case: --cardId and --cardid are two")

#### Scenario: The server and the browser agree on the case
- **WHEN** a block writes `Style("--Base: 1px", "--cardId", v.Get(), "--cardid", b)` and renders again after `v` changes
- **THEN** the browser's render equals the server's, each property with its own value (`internal/coherence/blocks` `TestSiblingSteps`, case `CustomProps`)

#### Scenario: Names a custom property refuses
- **WHEN** a name is `--`, `--a b`, `--a:b`, `--a;`, `--a"`, `--a'`, `--é`, `--a(b)` or `--a\62`
- **THEN** the render fails and the browser refuses the name (`internal/render` `TestSharedNames`; `rx` `TestStyleInjection`; `browser/test/runtime.safety.test.mjs` "style property names are checked when bound")

#### Scenario: Camel case
- **WHEN** a template uses `Style("", "backgroundColor", c.Get())`
- **THEN** the render fails (`internal/templgen` `TestErrors`, case `toggles`)
