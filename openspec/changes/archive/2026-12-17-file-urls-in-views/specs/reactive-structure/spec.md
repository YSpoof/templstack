# Spec Delta

## ADDED Requirements

### Requirement: A file's URL in a block, a view or a component
A block, a page's view or a component's form SHALL write `SET.URL("name")`, in
an attribute or in text, as `$.file(ID)` (`The URL of a file of a set`) when the
set is a package variable of the package or of another and the name is a
constant. The generated file that writes the call SHALL register the pair from an
`init` of its own, `templstackui.RegisterFile("ID", assets.Static, "logo.png",
"PKGPATH/app.templ:18:23")`, once per identity, for each file its browser code
names: its expression table, its pages' views, and the forms of its components,
which other files and packages copy: a component of another package that writes
the call SHALL register it in its own file, and a page that calls it SHALL copy
its form with the same identity. A form that stops (one that reads `ctx`)
registers nothing, since no browser code names the file. A block or a view whose
name is not a constant SHALL stop with the translator's message and the rewrite;
a set that is not a package variable keeps the translator's refusal.

#### Scenario: A view and a block
- **WHEN** `Home`'s view names `assets.Static.URL("logo.png")` and `static.URL("app.css")` and calls `kit.Card`, whose form names `kit`'s `card.png`, and `Toggle`'s block names the first and `static.URL("doc.pdf")`
- **THEN** both build with `$.file(ID)`, `app_templ.go` registers the four files, `kit`'s file registers `kit`'s, and the generated Go type-checks (`internal/templgen` `TestFileURLs`)

#### Scenario: A name that is not constant
- **WHEN** a view names `assets.Static.URL(name)` and a block `static.URL(name)`, `name` a local, and a block calls `set.URL("logo.png")`, `set` a parameter, and a component that reads `ctx` names a file
- **THEN** the first two stop with the rewrite, the third with the translator's refusal, the fourth registers nothing (`internal/templgen` `TestFileURLs`)

#### Scenario: Rendered in the browser
- **WHEN** blocks name files of the package's set and of another, with names the address escapes (`a b.css`, `ü/x&y.svg`), and the page `/files` does the same in its view
- **THEN** the browser's markup equals the server's byte for byte, the addresses being those the server's `URL` gives (`internal/coherence/blocks` `TestFilesCoherence`; `internal/coherence/pages` `TestPagesCoherence`, page `/files`)

#### Scenario: The example
- **WHEN** `examples/files`'s page names `assets.Static.URL("...")`
- **THEN** its verdict is `SSR+CSR` (`cmd/templstack` `TestExamplesExplainAll`)
