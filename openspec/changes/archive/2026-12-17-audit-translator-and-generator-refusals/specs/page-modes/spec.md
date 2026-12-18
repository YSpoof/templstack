## ADDED Requirements

### Requirement: A csr=false page is checked whatever marks it
The check of what a `csr=false` page needs from the runtime SHALL run for every
`csr=false` page, also one marked `//templstack:server`, by itself or by its
package, and also in a package outside every route tree, whose route check of
the page modes would otherwise be the only refusal of the two together.

#### Scenario: A marked package outside a tree
- **WHEN** a package marked `//templstack:server` has a `csr=false` page that calls `State`
- **THEN** generation fails with one error at the call, `counter.templ:12:10: csr=false page: ...` naming `State` (`internal/templgen` `TestNoRuntimeMarkedPackage`)

### Requirement: A csr=false page refuses values behind calls and literals
The refusal of values a `csr=false` page cannot check SHALL also cover a
component or attributes that reach the page through a function of templ
(`templ.Join`, `templ.WithChildren`), a conversion (`templ.Component(x)`,
`templ.ComponentFunc(f)`) of a package variable or of a Go function, a literal
of a component type written in Go (`Wrap{Body: banner}`), and attributes of a
type of the application that implements `templ.Attributer`, from a Go function
and in a literal, each with the messages of "A csr=false page refuses values
it cannot check". What the check reads (a component called by name) SHALL have
no error.

#### Scenario: Each value behind a call
- **WHEN** a `csr=false` page renders `@templ.Join(banner)`, `templ.WithChildren(ctx, banner)`, `@templ.Component(banner)`, `@templ.ComponentFunc(render)`, `@Wrap{Body: banner}`, attributes of a Go function that returns an `Attributer` of the package, and `held{…}` in a literal
- **THEN** the errors are `csr=false page: banner is a component value the generator cannot check: call the component by name, or remove csr=false` (at 7:14, 7:35, 7:19), the same for `render` (7:23) and `Wrap{…}` (7:3), `csr=false page: custom is written in Go and returns nojscalls.held, which a page without the runtime cannot check: write it in the template, or remove csr=false` (8:7) and `csr=false page: held{…} are attributes the generator cannot check: write them in the template, or remove csr=false` (8:7); the file that reads only what the check reads has none (`internal/templgen` `TestNoRuntimeValuesThroughCalls`)

### Requirement: A csr=false page's head has no region comments
`ui.Head` of a `csr=false` page SHALL merge the head's elements at the end of
the head without `<!--ts^ TOKEN-->` and `<!--/ts^ TOKEN-->` around them, under a
layout and in the framework's default document: only the runtime reads them,
and the page carries no script and no `data-templstack-` attribute. The same
page in the default mode SHALL have them.

#### Scenario: Title of a csr=false page
- **WHEN** a page sets `<title>T</title>` with `ui.Head` under a layout and in the default document, in the default mode and with `csr=false`
- **THEN** the default mode has the region comments; with `csr=false` the body holds no region comment, no `<script` and no `data-templstack-`, and holds `<title>T</title></head>` and the page (`ui` `TestCSRFalseHeadWritesNoRegionComments`)
