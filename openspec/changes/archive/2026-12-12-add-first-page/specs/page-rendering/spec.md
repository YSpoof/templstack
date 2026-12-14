# Spec Delta

## Purpose

Renders views to HTML on the server, safely escaped, with the information the
browser needs to make the page interactive, and serves pages over HTTP.

## ADDED Requirements

### Requirement: Render context
Every render SHALL have its own render context, carried in the
`context.Context` that templ passes to every component, which gives access to
the request when rendering for HTTP. A signal SHALL be created with
`State(ctx, initial)` and belong to that render. Signals of one render SHALL
have distinct identities, assigned in order of creation.

#### Scenario: Two signals
- **WHEN** a component creates two signals from the same context
- **THEN** the rendered page lets the browser tell them apart

#### Scenario: Two renders
- **WHEN** the same page is rendered for two requests
- **THEN** a signal change in one browser does not affect the other

### Requirement: Escaping by context
Values SHALL be escaped for the place they are written to: `&`, `<` and `>`
in text; `&` and `"` in attribute values. Attribute values are always written
inside double quotes. Unescaped output SHALL be possible only through
`templ.Raw`; no function of the framework SHALL write an unescaped value.

#### Scenario: Attribute breakout
- **WHEN** `<a title={ t }>` is rendered with `t` holding `" onmouseover="x`
- **THEN** the output holds one `title` attribute and no `onmouseover` attribute

#### Scenario: Reactive value escaped
- **WHEN** `@Text(s.Get())` is rendered with `s` holding `<b>`
- **THEN** the output shows the text `<b>` and holds no `b` element

### Requirement: Unsafe URLs are neutralized
A server or reactive value written to a URL attribute SHALL be replaced on
the server by templ's URL sanitizer unless it is a relative URL or has a
scheme templ accepts. When the browser updates `href`, `src`, `action`,
`formaction`, `poster`, `ping`, `cite`, `data` or `xlink:href`, it SHALL
write `#` instead of a value that is not relative and does not have the
scheme `http`, `https`, `mailto` or `tel`.

#### Scenario: Script URL on the server
- **WHEN** `<a href={ u }>` is rendered with `u = "javascript:alert(1)"`
- **THEN** the output's `href` holds templ's replacement and no `javascript:` URL

#### Scenario: Relative URL
- **WHEN** `<a href={ u }>` is rendered with `u = "/posts/1"`
- **THEN** the output is `<a href="/posts/1">`

#### Scenario: Script URL in the browser
- **WHEN** a reactive `href` changes to `javascript:alert(1)`
- **THEN** the browser sets the attribute to `#`

### Requirement: Bindings in the HTML
For each reactive value, reactive attribute and event handler, the HTML SHALL
carry the rendered initial value, a reference to the expression's JavaScript,
and the values the expression captured. A captured signal SHALL be written
with its identity and current value. None of this SHALL be executable
script, and none SHALL be able to end the comment or attribute that holds
it.

#### Scenario: Initial value without JavaScript
- **WHEN** a page with `@Text(count.Get())` is loaded with JavaScript disabled
- **THEN** the initial count is visible

#### Scenario: Hostile captured string
- **WHEN** a reactive expression captures a string holding `--><script>alert(1)</script>`
- **THEN** the HTML holds no `script` element from that string and the browser receives the string unchanged

### Requirement: Binding information named by reference
The attribute that announces a reactive attribute or a handler on an element
SHALL be named after the expression reference, with the kind and the bound
name in its value, so that its name never depends on the bound attribute's
name and the bound name keeps its letter case.

#### Scenario: Attribute name with capitals
- **WHEN** an SVG element has a reactive `viewBox`
- **THEN** the browser learns the name `viewBox` with its capital letter

#### Scenario: Bound name that templ would sanitize
- **WHEN** an element has a reactive `src`
- **THEN** only the `src` attribute itself goes through templ's URL sanitizing, and the binding works

### Requirement: Page handler
`ui.Page(render)` SHALL take a function from the request to a
`templ.Component` and return an HTTP handler that creates a render context
for the request, renders the component and responds with
`text/html; charset=utf-8`. When the component returns an error or panics,
the response SHALL be status 500 with no partial page.

#### Scenario: Successful page
- **WHEN** a request reaches a page handler
- **THEN** the response has status 200 and the rendered HTML

#### Scenario: Failing component
- **WHEN** a component returns an error
- **THEN** the response has status 500 and none of the page's HTML

### Requirement: Browser files
`ui.Assets()` SHALL return an HTTP handler, to be mounted at `/_templstack/`, that
serves the browser runtime and the JavaScript of every reactive expression
compiled into the program. `ui.Scripts()` SHALL be a component that renders
the script element loading them. Responses SHALL carry a validator so
unchanged files are not downloaded again.

#### Scenario: Page loads the runtime
- **WHEN** a page includes `@ui.Scripts()` and the handler is mounted
- **THEN** the browser loads the runtime and the page becomes interactive

#### Scenario: Unchanged file
- **WHEN** the browser asks again with the validator it received
- **THEN** the response is 304 without a body
