## MODIFIED Requirements

### Requirement: Class and Style spread alone
On an element with `Class` or `Style`, a spread whose attribute names the
generator sees, a `templ.Attributes` literal, SHALL be an error at the spread
when one of its names is `class` beside `Class` or `style` beside `Style`,
compared case-insensitively. The framework's own forms and a literal without
such a name SHALL be accepted. Any other spread SHALL be accepted and checked
at render.

#### Scenario: Foreign spread beside Class
- **WHEN** a template writes `<p { Class("a", "b", on.Get())... } { attrs... }>` with `attrs` a `templ.Attributes` parameter
- **THEN** generation succeeds, and the render checks the names of `attrs`

#### Scenario: Literal with class beside Class
- **WHEN** a template writes `<p { Class("a", "b", on.Get())... } { templ.Attributes{"Class": "x"}... }>`
- **THEN** generation fails at the second spread, pointing to the static part of `Class`

## ADDED Requirements

### Requirement: Forwarded attributes checked beside Class and Style
When an element with `Class` or `Style` spreads a value whose attribute names
the generator does not see, the render SHALL fail if the value carries
`class` beside `Class` or `style` beside `Style`, names compared
case-insensitively. The message SHALL name the element and the attribute,
and say to pass the classes or styles as a parameter given to `Class` or
`Style`. A spread on an element with neither SHALL not be checked.

#### Scenario: Handler forwarded to a busy button
- **WHEN** a component writes `<button { Class("btn", "busy", busy.Get())... } { attrs... }>` and the caller passes `on.Click(fn)`
- **THEN** the button carries the class markers and the click marker, and both work

#### Scenario: Class forwarded beside Class
- **WHEN** the caller passes `templ.Attributes{"class": "x"}` or `templ.Attributes{"CLASS": "x"}` to that component
- **THEN** the render fails with a message that names `<button>` and `class`

#### Scenario: Style forwarded beside Style
- **WHEN** a component spreads `Style(...)` and its parameter, and the caller passes `templ.Attributes{"style": "color: red"}`
- **THEN** the render fails with a message that names `style`

#### Scenario: Joined attributes without class
- **WHEN** the caller passes `Join(on.Click(fn), templ.Attributes{"title": "t"})`, or `Join()`
- **THEN** the render succeeds, with the title and the click marker, or with neither

#### Scenario: Element without Class or Style
- **WHEN** a component spreads its parameter on an element without `Class` and `Style`
- **THEN** the generated code spreads the parameter as templ writes it, unchecked
