# Proposal

## Why

The project's own template language works, but it carries a cost that grows:
a parser and generator to maintain, security hardening that templ already
has, and no editor support, which research put at two to four months for
completion and go-to-definition. templ is the template language Go developers
already know, ships a language server, a formatter and live reload, and a
spike showed that the reactive layer runs on it unmodified. The user accepted
templ's syntax on the conditions that it makes the project faster to build
and is close to what people know; both are met.

## What Changes

- **BREAKING**: templates are written in templ (`.templ` files, `templ Name()
  { ... }` components, `@Component()`, `{ expr }`, `if`/`for`). The own
  `.templstack` language, its parser and its generator are removed.
- Reactive expressions are written as marker calls inside templ files:
  a reactive text as a component call, reactive attributes and event handlers
  as attributes spread into an element. Their arguments are ordinary Go,
  checked by the compiler and the editor, and follow the reactive expression
  vocabulary as before.
- `templstack generate` generates the Go for templ files with templ's own
  generator, in process, and then translates the marker calls. One command;
  errors point into the `.templ` file.
- The render context travels in templ's `context.Context`. Signals are
  created from it; components no longer take a context parameter of the
  framework.
- A page is a `templ.Component`. `ui.Page`, `ui.Assets` and `ui.Scripts` keep
  their roles.
- The module gains its first dependency, `github.com/a-h/templ`.
- The example application is rewritten in templ.

Unchanged: the reactive expression vocabulary and its translator, the wire
format between server and browser, the browser runtime, procedures, and
client navigation.

Not in this change: a fork of templ for shorter syntax, routing (its own
change, already written to accept either view type), shards on templ.

## Capabilities

### New Capabilities

- `templ-integration`: how reactive expressions are written in templ files,
  how they are generated, and how errors are reported.

### Modified Capabilities

- `reactive-expressions`: the vocabulary moves to package `github.com/yspoof/templstack/rx`,
  usable with or without the prefix; the requirements that name
  `ui.Signal` and `ui.If` are reworded to `Signal` and `If`, with no change
  in behavior.

The capabilities `template-language` and `code-generation` were introduced by
the change `add-first-page`, which is implemented but not archived. They are
withdrawn from that change instead of being archived and then removed.
`page-rendering` and `browser-runtime` stay in it, with the page handler
reworded for `templ.Component`.

## Impact

- Code removed: `internal/template`, `internal/generate`, the `.templstack`
  example files and their generated Go, most of `docs/templates.md`.
- Code added: marker functions, the post-pass, the in-process generate.
- Code changed: `ui` (context carrying, page handler, an exported way to
  write binding markers), `cmd/templstack`, `examples/hello`, `README.md`,
  `docs/`.
- Dependencies: `github.com/a-h/templ` (MIT), needed at run time by every
  application. templ is version 0.x with one main maintainer; the generated
  code's shape is not a documented contract, so the post-pass finds markers
  by type information, never by text.
- Tooling for users: templ's editor plugins and `templ fmt` work on the
  template files as they are.
