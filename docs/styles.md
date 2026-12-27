# Styles: Tailwind CSS and daisyUI

An application gets Tailwind CSS, and daisyUI on request, without Node: the
standalone Tailwind compiler builds one stylesheet when `templstack generate`
or `templstack dev` runs, and the framework serves and links it.

## Setup

Add the entry file `styles/app.css` to the root of the route tree (the
directory with `app.templ`):

```css
/* styles/app.css */
@import "tailwindcss" source(none);
@source "../**/*.templ";
@source "../**/*.go";
@source not "../**/*_templ.go";
@source not "../**/*_test.go";
@source not "../.templstack";
```

Put `@ui.Styles()` in the head of the layout, before `@ui.Scripts()`, whose
preload links start some forty module requests: the stylesheet, which the
page waits for, is then asked for first:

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
			{ children... }
		</body>
	</html>
}
```

Then run `templstack generate` (or `templstack dev`). Without `styles/app.css`
nothing of this happens: no compiler is looked for or downloaded, no file is
written. Applications without a route tree are not covered.

## What generation writes

After the templates of a tree are generated, the compiler runs in the root as
`tailwindcss -i styles/app.css --minify`. Building runs the project's own code:
a plugin the entry names (`@plugin "./x.mjs"`, or any path or package) runs as
JavaScript inside the compiler with your privileges and environment, so treat
`templstack generate` on a clone you do not trust like `go generate`. Two files
are written into the root, with the rest of the tree (a tree is written whole
or not at all):

- `styles_templstack.css`: a generated-file header and the compiler's output;
- `styles_templstack.go`: embeds it and registers it with
  `gen.RegisterStyles` from `init`.

Commit both: a clone then builds with `go build` alone, with no compiler and no
network. A file whose content would not change is not rewritten. When the
compiler fails, the run exits with 1, prints its error after
`styles/app.css: tailwindcss: `, and no file of the tree changes. A compiler run
that takes longer than 5 minutes, or writes a stylesheet larger than 64 MiB,
fails the same way (`no result within 5m0s`, `a stylesheet larger than 67108864
bytes`); of its standard error the first 64 KiB are kept. When the entry
is removed, the next run removes both files if they start with their header; a
hand-written file of that name stays. A program has one stylesheet: two
different ones registered panic at start.

`templstack dev` rebuilds on a change to a `.css` or `.mjs` file too, and the
page reloads; the built files cause no rebuild (`docs/dev.md`).

## The compiler

By default the compiler is the pinned Tailwind release for the platform
(`internal/styles/pins.go`), kept in the user cache directory below
`templstack/tailwindcss-VERSION/` (on Linux `~/.cache`). The first run that
needs it downloads it from the release on GitHub, about 100 MB, and says so on
standard error:

```
templstack: downloading tailwindcss v4.3.5 (tailwindcss-linux-x64) into /home/you/.cache/templstack/tailwindcss-v4.3.5
```

The download is checked against the SHA-256 compiled into `templstack` before it
is made executable and renamed into place; a mismatch leaves nothing behind and
names both sums. The cached compiler is hashed again before every build, also
in a long-running `templstack dev`. The cache directories are created `0700`. A
version directory, judged where a symbolic link leads, the directory it lies
in, or the one the link stands in, that other users can write or that belongs
to another user than you or root is refused with a message: make it `0700` or
remove it, or name an installed compiler. Parallel runs wait for each other
through a lock file in that directory. On Linux the musl build is taken when `/lib/ld-musl-x86_64.so.1` or
`/lib/ld-musl-aarch64.so.1` exists (Alpine, postmarketOS). Supported: Linux and
macOS on x64 and arm64, Windows on x64.

Offline, in CI, or on another platform, name an installed compiler:

```
TEMPLSTACK_TAILWIND=/usr/local/bin/tailwindcss templstack generate
```

It is a path or a name looked up in `PATH`, and nothing is downloaded. It is
accepted only when its SHA-256 equals a pinned one; another build is refused
with `tailwindcss at PATH is not tailwindcss VERSION (sha256 SUM); set
TEMPLSTACK_TAILWIND_SHA256=SUM to use it anyway`. Setting that variable vouches
for it. The built CSS is committed, so it should not depend on who built it.

## Which classes are found

The entry above turns Tailwind's automatic detection off and scans the `.templ`
and `.go` files below the root, without generated `_templ.go` files, tests and
`.templstack/`. Tailwind reads those files as text, not as Go or templ: any word
in them that is a class name counts, in a string literal, a comment, page text
or a `<style>` block alike. The CSS `transform:` in a
template's `<style>` gives a `.transform` rule, and the word `fixed` in Go code
a `.fixed` rule; with daisyUI the word "toggle" in a page's text gives its
`.toggle` rule. The cost is a few unused rules in the stylesheet. Names given
to `Class` are constants in the template, so toggled classes are always found.

Missed: names built at run time (`"bg-" + color`), names from data, names in
files outside the sources. Write full names (`map[State]string{Done:
"line-through"}`), list them in the entry with `@source inline("bg-red-500
bg-green-500");`, or add an `@source` line for other files.

## Several route trees

A program has one stylesheet, built from one entry. Give `styles/app.css` to
one tree; the pages of the other trees link the same stylesheet with
`@ui.Styles()` and get it from their own `Handler()`. A second entry in another
tree builds a second stylesheet, and when the two differ the program panics at
start: `ui/gen: RegisterStyles: a second, different stylesheet; a program has
one (styles/app.css of its route tree)`.

The entry scans the files below its own root only, so classes used only in
another tree, in attached packages or in a shared package outside the root
are missing. Add `@source` lines for those directories, relative to the
entry, with the same exclusions:

```css
@source "../../admin/**/*.{templ,go}";
@source not "../../admin/**/*_templ.go";
@source not "../../admin/**/*_test.go";
@source not "../../admin/.templstack";
@source "../../features/**/*.{templ,go}";
@source not "../../features/**/*_templ.go";
@source not "../../features/**/*_test.go";
```

## Serving

`@ui.Styles()` writes `<link rel="stylesheet" href="/_templstack/styles-HASH.css">`,
`HASH` from the stylesheet's SHA-256. `ui.Assets()` serves that URL with
`Cache-Control: public, max-age=31536000, immutable`, and
`/_templstack/styles.css` with `no-cache`, both as `text/css; charset=utf-8`
with an ETag and `X-Content-Type-Options: nosniff`, for `GET` and `HEAD`,
gzip-compressed to a browser that accepts gzip (`Vary: Accept-Encoding`);
another method is answered 405 with `Allow: GET, HEAD`. Another `HASH` answers
404: a page of an older build loads the new document anyway. A program without a
stylesheet answers 404 at both addresses. In development mode
(`TEMPLSTACK_DEV=1`) the link names `/_templstack/styles.css`. In a program
without a stylesheet `@ui.Styles()` fails the render with `ui.Styles: no
stylesheet in this program; add styles/app.css beside app.templ and run
templstack generate`.

The link counts in the head digest like any stylesheet: pages of one build share
it and are shown in place; a page without `@ui.Styles()` and one with it load as
documents (`docs/navigation.md`).

## daisyUI

daisyUI is opt-in. In the route tree, run:

```
templstack daisyui [directory]
```

It downloads `daisyui.mjs` and `daisyui-theme.mjs` of the pinned release,
verifies both before writing either, and writes them into `styles/`. A file with
other content is replaced (an update) and keeps its mode; a symbolic link, a
named pipe or a device at the name is replaced by a new file, whose mode is what
your umask leaves of `0666`. It refuses outside a route tree and
without `styles/app.css`, or where that is no regular file, before it downloads
anything. A route tree has `app.templ` at its root: create it
first, or the command stops with `<directory> is not in a route tree: no
app.templ in it or above it`. It never edits the entry; when the entry does not load
`"./daisyui.mjs"` yet it prints the lines to add:

```
templstack: wrote styles/daisyui.mjs, styles/daisyui-theme.mjs (daisyUI v5.8.3)
add to styles/app.css:
@plugin "./daisyui.mjs" {
  themes: light --default, dark --prefersdark;
}
```

When a file had other content it is replaced and the line names it, and when
both already hold the pinned release nothing is written:

```
templstack: updated styles/daisyui.mjs (daisyUI v5.8.3)
templstack: styles/daisyui.mjs, styles/daisyui-theme.mjs unchanged (daisyUI v5.8.3)
```

Commit both files. Exit codes: 0, 1 on a failure, 2 on wrong usage.

Adding daisyUI to an existing application can restyle elements whose classes
carry the name of a daisyUI component: `btn`, `card`, `join`, `status`,
`toggle`, `badge`, `table`, `menu`, `link` and others. A `<p class="status">`
becomes a status dot, a button with `class="join"` is laid out as a join group,
a `.toggle` button gets switch styling. To keep such names, give daisyUI a
prefix in the entry (daisyui.com/docs/config, the pinned v5.8.3 supports it):
`prefix: "d-";` inside the `@plugin "./daisyui.mjs" { ... }` block makes its
classes `d-btn`, `d-card` and so on.

After the command, `styles/app.css` reads, with the lines it printed added at
the end (daisyUI's own instructions for the standalone compiler,
daisyui.com/docs/install/standalone, write the same `@plugin` line; the
themes block is from daisyui.com/docs/themes):

```css
@import "tailwindcss" source(none);
@source "../**/*.templ";
@source "../**/*.go";
@source not "../**/*_templ.go";
@source not "../**/*_test.go";
@source not "../.templstack";
@plugin "./daisyui.mjs" {
  themes: light --default, dark --prefersdark;
}
```

The line `themes: light --default, dark --prefersdark;` makes `light` the
default theme and `dark` the theme for a visitor whose system asks for a dark
look (`prefers-color-scheme: dark`): the theme follows the system setting with
no code. `@plugin "./daisyui.mjs";` alone enables the same two themes. Other
built-in themes join the list (`themes: light --default, dark --prefersdark,
cupcake;`) and apply with `data-theme="cupcake"` on an element. A custom theme
uses the second file:

```css
@plugin "./daisyui-theme.mjs" {
  name: "mytheme";
  default: true;
  --color-primary: oklch(55% 0.3 240);
}
```

The entry above scans only `.templ` and `.go` files, so the two `.mjs` files are
never read for class names; daisyUI's guide adds `@source not
"./daisyui{,*}.mjs";` for an entry that scans everything. A manual theme switch
is the application's own business.

A note for tests: daisyUI's open modal runs a scroll-driven animation
(`set-page-has-scroll`) that never finishes. A test that waits until no
animation runs must skip animations whose `animation.timeline` is not the
document timeline.

## Content security policy

`style-src 'self'` covers the stylesheet. A `rx.Style` with at least one
reactive pair works under a strict policy through the style object
(`docs/reactivity.md`, "Style under a strict policy"). A `rx.Style` with static
declarations alone writes a plain `style` attribute, and daisyUI's
`radial-progress` and `countdown` set CSS variables in `style` attributes
(`style="--value:70"`); those need `style-src-attr 'unsafe-inline'`, or avoid
the patterns. daisyUI's components need no script.

## Updating the pins

A maintainer runs `go run ./internal/styles/pin -tailwind v4.3 -daisyui v5.8`
(`vX.Y` for the newest patch, or `vX.Y.Z`), reviews the diff of
`internal/styles/pins.go` and commits it. The tool reads the releases from the
GitHub API and takes the SHA-256 GitHub publishes for each asset; by default it
also downloads every asset and compares (`-download=false` skips that).
