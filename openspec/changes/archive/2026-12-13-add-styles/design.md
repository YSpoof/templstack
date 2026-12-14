# Design

## Context

See proposal.md for the motivation. What the design builds on:

- `templstack generate` (`cmd/templstack/run.go`) generates every package in
  memory in import order, then writes a route tree whole or not at all
  through a temporary file `.templstack-*.tmp` and a rename, skips files
  whose content would not change and removes stale generated files only
  when they carry the generator's header. The root of a tree is the
  directory with `app.templ`; its package holds `routes_templstack.go` and
  is the one `main` imports (`Handler()`).
- `templstack dev` (`internal/dev`) watches `.templ`, `.go` and `go.mod`
  (`watchPattern`), ignores generated files by name (`ignoreFunc`), runs the
  same generation, `go build`, restarts, and the page reloads because the
  build identity changed.
- `ui.Assets()` (`ui/assets.go`) serves an explicit set of files below
  `/_templstack/`, all as `text/javascript` with `no-cache` and a SHA-256
  ETag. `ui/gen` holds what generated code calls (`RegisterScript`).
- The head digest (`ui/head.go`, `linkCounts`) counts a
  `<link rel="stylesheet">` with its `href`: pages with the same link swap
  in place, pages with different ones load as documents.
- Class names of `rx.Class` follow one rule in Go
  (`internal/render/css.go`, used by the generator and `rx/ref/toggle.go`)
  and in the browser (`safeClassName`, `browser/bind.js`), pinned by
  `browser/testdata/names.json`. The marker is `data-ts-REF="TOKEN c NAME
  PAYLOAD"`; the browser splits it with `^([a-z]) (\S+) ([^]*)$` and applies
  the class with `classList.toggle`.

Status: the owner's answers of 2026-12-12 are applied; decisions 1 to 10
and the three small questions at the end of the document are **decided**
(the questions as recommended). The owner also decided that the change
adds no direct dependency: the cache lock uses the standard library only
(decision 1).

## Goals / Non-Goals

**Goals:** Tailwind and, when asked, daisyUI in an application without
Node; a clone builds with `go build` alone; nothing downloaded unless the
application opted in; everything downloaded pinned and verified; every
Tailwind class name can be toggled with `rx.Class`.

**Non-Goals:** a theme switch or cookie (themes follow the system setting
through daisyUI's own configuration), a component kit over daisyUI, a
Tailwind compiler in Go, other CSS tools (Sass, PostCSS, Lightning CSS
alone), several stylesheets per application, a stylesheet swap without a
reload in development, applications without a route tree (question 2,
decided).

## What an author writes and runs

```
site/
  app.templ                  layout: @ui.Styles() in the head
  styles/app.css             entry file, the author's
  styles/daisyui.mjs         only after `templstack daisyui`
  styles/daisyui-theme.mjs   only after `templstack daisyui`
  styles_templstack.css      built, committed
  styles_templstack.go       embeds it, committed
```

```css
/* styles/app.css */
@import "tailwindcss" source(none);
@source "../**/*.templ";
@source "../**/*.go";
@source not "../**/*_templ.go";
@source not "../**/*_test.go";
@source not "../.templstack";
```

```templ
//templstack:layout
templ Layout() {
	<!DOCTYPE html>
	<html lang="en">
		<head>
			<meta charset="utf-8"/>
			@ui.Styles()
			@ui.Scripts()
		</head>
		<body class="mx-auto max-w-2xl p-4">
			<nav { Class("flex gap-3", "2xl:gap-6", wide.Get())... }>...</nav>
			{ children... }
		</body>
	</html>
}
```

```
templstack generate             # templates, then styles/app.css → styles_templstack.css
templstack dev                  # same, and again after .templ/.go/.css/.mjs edits
templstack daisyui              # optional: vendor daisyUI, print the lines to add
TEMPLSTACK_TAILWIND=/usr/local/bin/tailwindcss templstack generate   # offline
```

`templstack daisyui` prints, when the entry file does not load it yet:

```
templstack: wrote styles/daisyui.mjs, styles/daisyui-theme.mjs (daisyUI v5.8.N)
add to styles/app.css:
@plugin "./daisyui.mjs" {
  themes: light --default, dark --prefersdark;
}
```

## Decisions

### 1. The compiler: pinned standalone Tailwind, downloaded and verified (decided)

- `internal/styles/pins.go` holds `tailwindVersion` (the latest 4.3 patch
  when implemented) and a map from release asset name to SHA-256, one per
  platform: `tailwindcss-linux-x64`, `-linux-arm64`, `-linux-x64-musl`,
  `-linux-arm64-musl`, `-macos-x64`, `-macos-arm64`, `-windows-x64.exe`.
  Reason: one file, reviewed in one diff.
- Platform: `GOOS`/`GOARCH` (`amd64` → `x64`); on Linux the musl asset when
  `/lib/ld-musl-x86_64.so.1` or `/lib/ld-musl-aarch64.so.1` exists. Any
  other platform is an error that names `TEMPLSTACK_TAILWIND`. Reason: the
  glibc build does not start on Alpine and postmarketOS.
- Cache: `os.UserCacheDir()/templstack/tailwindcss-VERSION/ASSET`. The
  download (`https://github.com/tailwindlabs/tailwindcss/releases/download/
  VERSION/ASSET`) streams into a temporary file in that directory while
  hashing, at most 256 MiB; on a match the file gets mode 0755 and is
  renamed into place, else it is removed and the error names both sums.
  Reason: a killed or tampered download never becomes the compiler.
  A download waits at most 30 s for the answer's headers and ends when its
  body sends nothing for a minute (added after review), so a stalled
  transfer does not hold the lock for ever. The holder of the lock removes
  `.download-*.tmp` files older than the lock's stale time, which killed
  runs left (added after review).
- Lock (owner: no new direct dependency, so no `golang.org/x/sys`, no
  `flock` or `LockFileEx`): `.lock` in the version directory, created with
  `O_CREATE|O_EXCL` and holding a random token. The holder touches it every
  5 s while it downloads and removes it afterwards, only when it still
  holds its token. A waiter polls every 100 ms; it stops waiting when the
  compiler appears (and uses it), takes over a lock not touched for 30 s
  (its holder was killed), and after 10 minutes goes on without the lock.
  After the lock, the file is looked for again. Reason: parallel runs
  download once; correctness rests on verify and rename, the lock only
  saves bandwidth. Limits, all costing bandwidth only: two waiters that
  take over one stale lock at once may both download; a holder stopped for
  more than 30 s (a suspended machine) loses the lock to a second
  download; a killed holder delays others by up to 30 s; on a file system
  without atomic `O_EXCL` (old NFS) the lock may not exclude.
  `internal/styles/lock.go`.
- A cached file is verified before use (changed after review): it must be
  a regular file, not a symbolic link (`Lstat`), and its SHA-256 must be the
  pinned one; anything else is removed and downloaded again. The sum is
  computed again before each build (about 0.1 s for 100 MB, small against a
  build): a long-running `templstack dev` trusts no earlier check, since a
  file changed in place can keep its inode, size and modification time
  (changed after the audit). Reason: CI caches that directory; a poisoned
  cache must not run on every later generate.
- The cache directories are created `0700` (changed after the audit), and
  a version directory or its parent that other users can write (group or
  other write bit) is refused with `DIR is writable by other users (mode
  M): make it 0700, or set TEMPLSTACK_TAILWIND to an installed
  tailwindcss`, not tightened: the command does not change permissions it
  did not set. What remains: the file is hashed, then executed by path, so
  a process of the same user can swap it in between; another user cannot,
  as neither directory is writable by them. On Windows no permission bits
  are checked.
- One line on standard error before a download: `templstack: downloading
  tailwindcss VERSION (ASSET) into DIR`. Ctrl-C cancels it.
- `TEMPLSTACK_TAILWIND` names an installed compiler (a path, or a name
  looked up in `PATH`) and nothing is downloaded. It is hashed before each
  build and accepted when the sum equals a pinned one of any platform,
  or equals `TEMPLSTACK_TAILWIND_SHA256`; otherwise the run fails with
  `tailwindcss at PATH is not tailwindcss VERSION (sha256 SUM); set
  TEMPLSTACK_TAILWIND_SHA256=SUM to use it anyway`. Reason: the built CSS
  is committed and must not change with whoever builds it.
- Updating: `go run ./internal/styles/pin -tailwind vX.Y.Z -daisyui vA.B.C`
  reads the release from the GitHub API (`encoding/json/v2`), downloads
  each asset, compares its SHA-256 with the release's `digest`, and
  rewrites `pins.go`. A maintainer reviews and commits the diff; tests never
  run it. `vX.Y` picks the newest patch of that minor version (no draft or
  prerelease); `-download=false` takes the published digests without
  downloading the seven compilers (about 100 MB each). It prints each release's tag and
  publish date, and says when a two-part version took the newest patch.
  It refuses to rewrite a pin whose version stays while a sum changed
  (changed after review): a published release does not change, so that
  means the asset or the digest was replaced.

Rejected: Node and npm (the constraint); a Tailwind in Go (out of scope);
trusting the release's `digest` at run time (the pin is the trust anchor);
any compiler on `PATH` by default (unpinned output).

### 2. The project: `styles/app.css` beside `app.templ` (decided)

- The entry file is `styles/app.css` in the root of a route tree. Without
  it the feature is off: no compiler is looked for, nothing downloaded,
  nothing written. Reason: one fixed path, no configuration; the root
  package is the one `main` imports, so its embed reaches the program.
- Build: after the packages of a tree are generated in memory and the root
  succeeded, the compiler runs in the root directory as `tailwindcss -i
  styles/app.css --minify`, output on standard output, with the context of
  the run. A failure fails the tree (nothing of it written), reported as
  `styles/app.css: tailwindcss: ` and its trimmed standard error. Reason:
  the existing "tree whole or not at all" rule covers the stylesheet too.
- Output, added to the root's files and written like them (temporary file,
  rename, unchanged content skipped):
  - `styles_templstack.css`: `/* Code generated by templstack from
    styles/app.css. DO NOT EDIT. */` and the compiler's output;
  - `styles_templstack.go`: the header `// Code generated by templstack
    from styles/app.css. DO NOT EDIT.`, `//go:embed styles_templstack.css`
    into the string `templstackStylesheet` and `func init() {
    templstackgen.RegisterStyles(templstackStylesheet) }`, with `ui/gen`
    imported as `templstackgen`.
  Reason: generated like `routes_templstack.go`; the application writes no
  embed code. Both names start with `templstack`, which the route
  generator reserves in the root package, so they cannot clash with the
  application's. The route discovery skips that rule for
  `styles_templstack.go` when it starts with its header
  (`internal/routes/discover.go`, `generatedStyles`); a hand-written file
  of that name keeps it.
- Both are committed. Reason (owner): a clone builds with `go build`, with
  no compiler and no network.
- Always minified. Reason: one output in development and production; the
  committed file is generated anyway.
- Stale files: when the entry is gone, both files are removed if they start
  with their header; otherwise kept. Reason: as for every generated file.
- One stylesheet per program: `RegisterStyles` with different content a
  second time panics at start. Reason: `@ui.Styles()` takes no argument.

Rejected: a built file under `.templstack/` (not committed, a clone fails);
`go generate` (a manual step the other generated files do not need); the
application embedding the file and calling `ui.Stylesheet(css)` (two more
lines in every application, one more name); the compiler's `--watch` in
development (a second process to supervise; the loop already rebuilds).

### 3. Serving and linking (decided)

- `ui.Assets()` serves `/_templstack/styles-HASH.css`, `HASH` the first 12
  bytes of the SHA-256 in hex, with `Cache-Control: public,
  max-age=31536000, immutable`, and `/_templstack/styles.css` with
  `no-cache`; both `text/css; charset=utf-8`, an ETag and
  `X-Content-Type-Options: nosniff`; GET and HEAD only. Another `HASH`, or
  no stylesheet in the program, answers 404. Reason: a fingerprint never
  serves the wrong content; old pages after a deploy load documents anyway
  (the build differs).
- `@ui.Styles()` writes `<link rel="stylesheet" href="...">`: the
  fingerprinted URL, and in development mode (`TEMPLSTACK_DEV=1`) the
  stable one. Without a stylesheet in the program it fails the render with
  `ui.Styles: no stylesheet in this program; add styles/app.css beside
  app.templ and run templstack generate`. Reason: in development the href
  and the head digest stay the same across CSS rebuilds, which a later
  swap without reload needs; a missing stylesheet is a mistake, not a
  choice.
- Head digest and navigation: the link counts. All pages of one build
  write the same link, so they swap in place; a page without
  `@ui.Styles()` and one with it load as documents, as for any stylesheet.
  `ui/head.go` does not change.

### 4. daisyUI: opt-in vendoring that prints the lines (decided)

- `templstack daisyui [directory]` (directory default `.`, resolved to the
  enclosing route tree's root) refuses without `app.templ` above it and
  without `styles/app.css`. It downloads `daisyui.mjs` and
  `daisyui-theme.mjs` of the pinned release
  (`https://github.com/saadeghi/daisyui/releases/download/VERSION/FILE`, at
  most 4 MiB each), verifies both against `pins.go` before writing either,
  and writes them into `styles/` through a temporary file and a rename. An
  equal file is left alone (`templstack: FILES unchanged (daisyUI
  VERSION)`); a different one is replaced (an update) and
  named. Exit 0, 1 on a failure, 2 on wrong usage.
- It never edits the entry file: when `styles/app.css` does not contain
  `"./daisyui.mjs"` it prints the `@plugin` block of the example above.
  Reason (owner allowed either): printing is the smaller and safer
  behaviour; an edit would need a second code path that parses CSS and
  could break the author's file.
- Nothing of daisyUI is downloaded, written or referenced unless this
  command ran. The default entry is Tailwind alone.
- Themes: `themes: light --default, dark --prefersdark` follows the
  visitor's system setting with no framework code; a manual switch is the
  application's own business (one sentence in `docs/styles.md`).

Rejected: daisyUI in the default entry (owner: opt-in); a flag that edits
the entry; loading daisyUI from a CDN (unpinned at run time, a third-party
origin in the policy).

### 5. Class detection (decided)

- The default entry turns automatic detection off (`source(none)`) and
  scans `.templ` and `.go` below the root, without generated `_templ.go`
  (the same literals again, plus expression tables), tests and
  `.templstack/`. Tailwind reads files as text, so a name in any Go string
  literal counts.
- Names given to `rx.Class` are constants in the template (the generator
  refuses others), so toggled names are always found.
- Missed: names built at run time (`"bg-" + color`), names from data or
  from files outside the sources. `docs/styles.md` tells authors to write
  full names (`map[State]string{Done: "line-through"}`), or list them with
  `@source inline("bg-red-500 bg-green-500")`, or add an `@source` line for
  other files.

### 6. Widened class-name rule (decided)

A class name in `Class`, static or toggled: one or more bytes in `0x21`
to `0x7E` (printable ASCII), none of them `"`, `'`, `` ` ``, `\` or `<`.

- Added: names starting with a digit or a hyphen and a digit, and the
  characters `! # $ & ( ) * + , ; = > ? @ ^ { | } ~`. This covers
  `2xl:flex`, `data-[state=open]:block`, `bg-[#fff]`,
  `w-[calc(100%-1rem)]`, `!p-4`, `*:p-2`, `@md:flex`, `[&>p]:mt-2`.
- Refused as before: empty, white space, control characters (also `0x7F`),
  non-ASCII; and `"`, `'`, `` ` ``, `\`, `<`.
- Why it stays safe: names are constants at generation time, never data;
  the `class` value and the marker value are written with templ's attribute
  escaping, so no character ends the attribute; without white space the
  name is one field of the marker, and the payload after it stays apart;
  the browser applies it with `classList.toggle`, never in a selector or
  as markup. Quotes, backtick and backslash would invite readers to treat
  the value as a string literal somewhere; `<` starts markup. The old
  reason for refusing a leading digit (a selector would need escaping)
  does not apply: Tailwind escapes its own selectors.
- Both sides: Go `^[\x21-\x7E]+$` and not `strings.ContainsAny(name,
  "\"'`\\<")`; JavaScript the same two tests. `names.json` lists every
  added character, the eight names above, and every refused one; both
  sides read it. A round trip test renders a toggle for every valid name of
  the table, decodes the attribute and checks the marker's name field; an
  end-to-end test toggles one class per added character in the browser.
- Static `class="..."` written by templ is not checked and never was;
  `content-['x']` stays possible there.

Rejected: a grammar of Tailwind variants (follows Tailwind's releases,
large); allowing quotes (Tailwind's `content-['x']`), since a static class
covers it.

### 7. Development (decided)

- `watchPattern` adds `.css` and `.mjs`; `ignoreFunc` lets them count and
  ignores `styles_templstack.css` and `styles_templstack.go`. A CSS-only
  edit therefore regenerates (stylesheet included), builds, restarts, and
  the page reloads as today. Reason: no new path; the compile takes well
  under a second.
- Later, not here: swap the stylesheet without a reload (the stable URL is
  ready for it).

### 8. Content security policy (decided)

`style-src 'self'` covers the stylesheet. daisyUI's `radial-progress` and
`countdown` set CSS variables in `style="--value:70"` attributes, and
`rx.Style` writes `style` attributes already; those need `style-src-attr
'unsafe-inline'` or avoiding the patterns. daisyUI's components need no
script. Documented in `docs/security.md` and `docs/styles.md`.

### 9. Commands and names (decided)

New names: `ui.Styles`, `gen.RegisterStyles`, `templstack daisyui`,
`TEMPLSTACK_TAILWIND`, `TEMPLSTACK_TAILWIND_SHA256`, the files
`styles/app.css`, `styles_templstack.css`, `styles_templstack.go`. No
flags.

### 10. Out of scope (decided)

A theme switch or theme cookie (no dependency on `add-sessions`), a
component kit over daisyUI, a pure-Go Tailwind compiler, other CSS tools.

## Risks / Trade-offs

- [First run downloads about 100 MB] → once per version per machine;
  offline and CI use `TEMPLSTACK_TAILWIND` or a cached directory.
- [CI that regenerates and diffs needs the compiler] → cache
  `UserCacheDir/templstack`; the committed CSS keeps plain `go build` free.
- [Same version, different platforms, different CSS] → not expected
  (same release); a test compares nothing across platforms, so a diff
  would show in review.
- [Rolling deploy: an old page asks for an old hash] → 404 until it loads
  the new document; a document load fetches the new link.
- [GitHub moves or deletes a release asset] → the error names
  `TEMPLSTACK_TAILWIND`; the pin can be moved by the update tool.
- [Wider class names reach other code] → only the class attribute, the
  marker and `classList` see them; the table and the round trip test pin it.
- [Loader and `//go:embed`] → the root package is type-checked with
  `styles_templstack.go`; the loader must not fail on an embed pattern
  whose file is not written yet (task 4.3 verifies a fresh clone).

## Migration Plan

Additive. An application opts in by adding `styles/app.css` and
`@ui.Styles()`, then runs `templstack generate`. Rollback: delete the entry;
the next generate removes both generated files, and `@ui.Styles()` must go
too (it fails without a stylesheet). The wider class rule accepts
everything the old one did.

## Decided Questions

All three are **decided** as recommended (owner, 2026-12-12); the specs
follow them.

1. **Command name for vendoring.** Options: (a) `templstack daisyui`;
   (b) `templstack vendor daisyui`. Decided: (a), one word, one job.
   Affects: "Vendoring daisyUI" in `styles`.
2. **Applications without a route tree** (hand-mounted `ui.Assets()`).
   Options: (a) not in this change; (b) `styles/app.css` beside any package
   with templates, the application importing it. Decided: (a); every
   example and the documentation use route trees. Affects: "Entry file opts
   in".
3. **An unknown fingerprint.** Options: (a) 404; (b) the current stylesheet
   with `no-cache`. Decided: (a); (b) would let a stale page apply new
   CSS to old markup silently. Affects: "Stylesheet served".
