# Proposal

## Why

An application styles its pages by hand today: a `<style>` block in the
layout (`examples/hello/app.templ`) or a file it serves itself. Tailwind CSS
is the common choice for server-rendered pages, but its usual setup needs
Node, and `rx.Class` refuses most Tailwind class names (`2xl:flex`,
`data-[state=open]:block`, `bg-[#fff]`). Tailwind ships a standalone
compiler, so an application can have it, and daisyUI's components on top,
without Node.

## What Changes

- An application opts in with one entry file, `styles/app.css`, beside
  `app.templ`. Without it nothing changes and nothing is downloaded.
- `templstack generate` and `templstack dev` build the stylesheet with the
  standalone Tailwind compiler after the templates and before the Go build,
  and write `styles_templstack.css` and `styles_templstack.go` (which embeds
  it) into the root package of the route tree. Both are committed like
  generated Go, so a clone builds with `go build` alone.
- The compiler is a pinned Tailwind release, downloaded once per version
  into the user cache, checked against a SHA-256 compiled into `templstack`.
  `TEMPLSTACK_TAILWIND` names an installed compiler instead; a compiler
  that is not the pinned one is refused unless its checksum is given in
  `TEMPLSTACK_TAILWIND_SHA256`.
- `@ui.Styles()` writes `<link rel="stylesheet">` to the built file, served
  by `ui.Assets()` under a fingerprinted URL with immutable caching; in
  development mode under a stable URL.
- `templstack daisyui` downloads the two daisyUI plugin files of a pinned
  release into `styles/`, verifies them and prints the lines to add to the
  entry file. daisyUI is opt-in: nothing of it is downloaded or referenced
  otherwise.
- `templstack dev` also rebuilds on a change to a `.css` or `.mjs` file and
  reloads the page.
- The class-name rule of `rx.Class` is widened to every printable ASCII
  character except quotes, backtick, backslash and `<`, so Tailwind's
  variants and arbitrary values can be toggled.
- Documentation: `docs/styles.md` (setup, detection, daisyUI, themes by the
  system setting, policy), updates to `docs/dev.md`, `docs/security.md`,
  `docs/reference.md`.

Not in this change: a theme switch or theme cookie, a component kit over
daisyUI, a Tailwind compiler in Go, other CSS tools, a stylesheet swap
without a page reload in development.

## Capabilities

### New Capabilities

- `styles`: the entry file and opting in, building the stylesheet during
  generation, the pinned and verified compiler and its override, class
  detection, serving and linking the built stylesheet, vendoring daisyUI.

### Modified Capabilities

- `client-reactivity`: the class-name rule of `Class` (widened).
- `dev-command`: a change to a `.css` or `.mjs` file rebuilds; the built
  stylesheet is ignored like generated Go.

## Impact

- Code: new `internal/styles` (pins, download, lock, compiler run, daisyUI
  vendoring); `cmd/templstack` (`run.go` builds styles per route tree and
  removes stale styles files, new `daisyui.go`); `internal/dev` (watch
  pattern and ignore rule); `ui` (`styles.go`: registry and `Styles`;
  `assets.go`: the CSS file); `ui/gen` (`RegisterStyles`);
  `internal/render/css.go`, `rx/ref/toggle.go`,
  `internal/templgen/reactivity.go`, `browser/bind.js`,
  `browser/testdata/names.json` (class names); `examples/hello` (opts in).
- No new Go dependencies; no Node. Network only when an application has
  opted in and the pinned compiler or daisyUI is not in the cache or
  project yet.
- Overlap: `add-page-head` refuses a stylesheet `<link>` inside `ui.Head`,
  so `@ui.Styles()` goes in the layout's head as written (no conflict);
  `add-forms` and `add-pending-state` edit `browser/bind.js` elsewhere
  (rebase only).
