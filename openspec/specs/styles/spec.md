# styles Specification

## Purpose

Lets an application style its pages with Tailwind CSS, and daisyUI when
asked, without Node: a pinned compiler builds one stylesheet during
generation, and the framework serves and links it.

## Requirements

### Requirement: Entry file opts in
A route tree SHALL use styles only when the file `styles/app.css` exists in
its root (the directory with `app.templ`). Without it, generation SHALL NOT
look for, download or run a compiler and SHALL NOT write a stylesheet.

#### Scenario: No entry file
- **WHEN** `templstack generate` runs on a route tree without `styles/app.css`, with no network
- **THEN** it succeeds, makes no request and writes no `styles_templstack.css` or `styles_templstack.go`

#### Scenario: Entry file added
- **WHEN** `styles/app.css` is added to the root of a route tree and `templstack generate` runs
- **THEN** `styles_templstack.css` and `styles_templstack.go` are written into the root directory

### Requirement: Stylesheet built during generation
When the entry file exists, generation SHALL build it with the compiler
after the tree's templates are generated, minified, and write
`styles_templstack.css` (a generated-file header, then the compiler's
output) and `styles_templstack.go` (which embeds it) with the rest of the
tree: through a temporary file and a rename, skipping a file whose content
would not change.

#### Scenario: Unchanged stylesheet
- **WHEN** `templstack generate` runs twice without a change
- **THEN** the second run rewrites neither file

#### Scenario: Class added in a template
- **WHEN** a `.templ` file of the tree gains the class `text-red-500` and `templstack generate` runs
- **THEN** `styles_templstack.css` holds a rule for `.text-red-500`

### Requirement: Stylesheet failure keeps the tree
When the compiler fails, the tree SHALL count as failed: no file of the
tree changes, the run exits with 1, and the compiler's error SHALL be
printed after `styles/app.css: tailwindcss: `.

#### Scenario: Syntax error in the entry file
- **WHEN** `styles/app.css` holds `@import "missing.css";` and `templstack generate` runs
- **THEN** it exits with 1, prints a line starting with `styles/app.css: tailwindcss: `, and no file of the tree, Go or CSS, changes

### Requirement: Stale stylesheet files removed
When the entry file is gone, generation SHALL remove `styles_templstack.css`
and `styles_templstack.go` of the root when each starts with its generated
header or is empty, and SHALL keep a file of that name that is not empty and
has no header. An empty file of one of those names in a directory that gets no
stylesheet SHALL be removed.

#### Scenario: Entry removed
- **WHEN** `styles/app.css` is deleted and `templstack generate` runs
- **THEN** both generated files are removed

#### Scenario: Hand-written file with the name
- **WHEN** the root holds a hand-written `styles_templstack.css` without the header and no entry file
- **THEN** generation keeps it

#### Scenario: Empty files where no stylesheet is written
- **WHEN** empty files of both names stand in directories of a tree below its root, and the command runs
- **THEN** they are removed (`cmd/templstack` `TestEmptyFilesStopNoRun`)

### Requirement: Pinned compiler downloaded and verified
Without `TEMPLSTACK_TAILWIND`, the compiler SHALL be the pinned Tailwind
release for the platform, taken from the user cache directory or downloaded
there once, under a file lock, and used only when its SHA-256 equals the
checksum compiled into `templstack`. A cached file that is not a regular
file with that checksum SHALL be removed and downloaded again. A line on
standard error SHALL announce a download.

#### Scenario: Poisoned cache
- **WHEN** the cached compiler's content or a symbolic link at its path differs from the pinned release
- **THEN** generation removes it, downloads the pinned asset again and uses that

#### Scenario: First use
- **WHEN** an application with an entry file is generated on a machine without the compiler in the cache
- **THEN** the pinned asset for the platform is downloaded once, verified, made executable and used, and a second run makes no request

#### Scenario: Wrong checksum
- **WHEN** the download's SHA-256 differs from the pinned one
- **THEN** generation fails with an error naming both sums, and no file is left in the cache: the download went to a temporary file that is renamed into place only after its checksum matched

#### Scenario: Parallel first runs
- **WHEN** two `templstack generate` processes need the compiler at the same time
- **THEN** it is downloaded once and both use it

### Requirement: Installed compiler instead of the download
`TEMPLSTACK_TAILWIND` SHALL name a compiler (a path, or a name looked up in
`PATH`) used instead of the download. It SHALL be accepted only when its
SHA-256 equals a pinned checksum or the value of
`TEMPLSTACK_TAILWIND_SHA256`; otherwise generation SHALL fail with a
message giving the file's sum and the variable to set.

#### Scenario: Offline with an installed compiler
- **WHEN** `TEMPLSTACK_TAILWIND` names a copy of the pinned release and there is no network
- **THEN** generation builds the stylesheet with it and makes no request

#### Scenario: Other version refused
- **WHEN** `TEMPLSTACK_TAILWIND` names another build and `TEMPLSTACK_TAILWIND_SHA256` is not set
- **THEN** generation fails with `tailwindcss at PATH is not tailwindcss VERSION (sha256 SUM); set TEMPLSTACK_TAILWIND_SHA256=SUM to use it anyway`

#### Scenario: Other version vouched for
- **WHEN** `TEMPLSTACK_TAILWIND_SHA256` holds the sum of the file named by `TEMPLSTACK_TAILWIND`
- **THEN** generation uses it

### Requirement: Unsupported platform
On a platform without a pinned asset and without `TEMPLSTACK_TAILWIND`,
generation of a tree with an entry file SHALL fail with an error naming
`TEMPLSTACK_TAILWIND`. On Linux the musl asset SHALL be chosen when the
musl dynamic loader exists.

#### Scenario: FreeBSD
- **WHEN** an application with an entry file is generated on FreeBSD without `TEMPLSTACK_TAILWIND`
- **THEN** generation fails and the message names `TEMPLSTACK_TAILWIND`

#### Scenario: Alpine
- **WHEN** generation runs on Linux x64 where `/lib/ld-musl-x86_64.so.1` exists
- **THEN** the asset `tailwindcss-linux-x64-musl` is used

### Requirement: Built stylesheet in the program
The generated Go file SHALL embed the built stylesheet and register it when
the program starts, so a program built with `go build` alone, without a
compiler, serves it. Registering a different stylesheet a second time SHALL
panic at start.

#### Scenario: Clone without the compiler
- **WHEN** a clone with the committed generated files is built with `go build` on a machine without the compiler or network
- **THEN** the program serves the stylesheet

### Requirement: Stylesheet served
The assets handler SHALL serve the stylesheet at
`/_templstack/styles-HASH.css` (HASH from its SHA-256) with
`Cache-Control: public, max-age=31536000, immutable`, and at
`/_templstack/styles.css` with `no-cache`, both as `text/css;
charset=utf-8` with an ETag, for GET and HEAD. Another HASH, or a program
without a stylesheet, SHALL answer 404.

#### Scenario: Fingerprinted file
- **WHEN** the browser requests the URL that `@ui.Styles()` wrote outside development mode
- **THEN** it receives the stylesheet with the immutable cache header

#### Scenario: Old fingerprint
- **WHEN** a request names a HASH that is not the current stylesheet's
- **THEN** the answer is 404

#### Scenario: Revalidation
- **WHEN** `/_templstack/styles.css` is requested with the ETag it was served with
- **THEN** the answer is 304

### Requirement: Stylesheet link
`@ui.Styles()` SHALL write `<link rel="stylesheet" href="URL">`, with the
fingerprinted URL, and in development mode (`TEMPLSTACK_DEV=1`) the stable
`/_templstack/styles.css`. In a program without a stylesheet it SHALL fail
the render with an error naming `styles/app.css` and `templstack generate`.

#### Scenario: Pages swap in place
- **WHEN** two pages whose layout has `@ui.Styles()` are rendered by one build and a link between them is followed
- **THEN** their head digests are equal and the page is shown in place

#### Scenario: Development link
- **WHEN** the application runs with `TEMPLSTACK_DEV=1` and the stylesheet is rebuilt
- **THEN** the link written by `@ui.Styles()` keeps the href `/_templstack/styles.css`

#### Scenario: No stylesheet built
- **WHEN** a layout with `@ui.Styles()` renders in a program without a stylesheet
- **THEN** the render fails and the error names `styles/app.css` and `templstack generate`

### Requirement: Vendoring daisyUI
`templstack daisyui [directory]` SHALL download the pinned daisyUI files
`daisyui.mjs` and `daisyui-theme.mjs`, verify both checksums before writing
either, and write them into `styles/` of the enclosing route tree, replacing a
file whose content differs. It SHALL refuse outside a route tree and without
`styles/app.css`. Nothing else SHALL download daisyUI.

A `styles/app.css` that is not a regular file SHALL be refused before any
download. A named pipe or a device at a daisyUI file's name, also through a
link, SHALL NOT be read and SHALL be replaced. A file the command writes SHALL
get the mode the umask leaves of `0666`, except that a regular file standing
at the name itself SHALL keep its mode; a link or any other file there SHALL
NOT pass a mode on.

#### Scenario: First vendoring
- **WHEN** `templstack daisyui` runs in a route tree with `styles/app.css`
- **THEN** both files are written into `styles/` and the command exits with 0

#### Scenario: Checksum mismatch
- **WHEN** one downloaded file does not match its pinned checksum
- **THEN** the command exits with 1 and writes neither file

#### Scenario: No entry file
- **WHEN** `templstack daisyui` runs in a route tree without `styles/app.css`
- **THEN** it exits with 1, names `styles/app.css` and downloads nothing

#### Scenario: An entry that is a pipe
- **WHEN** `styles/app.css` is a named pipe
- **THEN** the command exits 1 with `styles/app.css is not a regular file` without any request (`cmd/templstack` `TestDaisyuiEntryIsAPipe`)

#### Scenario: A pipe at a file's name
- **WHEN** a named pipe stands at `styles/daisyui.mjs`
- **THEN** the command ends and the downloaded file replaces the pipe (`internal/styles` `TestDaisyuiReadsNoPipe`)

#### Scenario: The mode of a new file
- **WHEN** the command runs under a umask of `077` or `002`
- **THEN** the files have mode `0600` or `0664` (`internal/styles` `TestDaisyuiNewFileMode`)

#### Scenario: The mode of a replaced file
- **WHEN** a `daisyui.mjs` of mode `0600` holds other content
- **THEN** it is replaced and keeps `0600` (`internal/styles` `TestDaisyui`)

#### Scenario: A link passes no mode on
- **WHEN** `daisyui.mjs` is a link to `/dev/null` and the umask is `077`
- **THEN** it is replaced by a regular file of mode `0600` (`internal/styles` `TestDaisyuiLinkModeNotKept`)

### Requirement: Lines to add printed, entry never edited
`templstack daisyui` SHALL NOT change `styles/app.css`. When the file does
not contain `"./daisyui.mjs"`, the command SHALL print the `@plugin` block
that loads daisyUI with the themes `light --default` and `dark
--prefersdark`.

#### Scenario: Entry without daisyUI
- **WHEN** `templstack daisyui` runs and `styles/app.css` does not load `./daisyui.mjs`
- **THEN** it prints `@plugin "./daisyui.mjs" {`, the themes line and `}`, and `styles/app.css` is unchanged

#### Scenario: Entry already loads it
- **WHEN** `styles/app.css` already contains `@plugin "./daisyui.mjs"`
- **THEN** the command prints no lines to add

### Requirement: The compiler cache is private
The compiler cache's version directory, `templstack/tailwindcss-VERSION` under
the user cache directory, SHALL be created `0700` where missing and its path
resolved once, after that, and the compiler SHALL be checked, hashed,
downloaded and run by the resolved path. The resolved directory, its parent,
and the directory the path as written stands in SHALL each belong to the user
the command runs as or to root, and SHALL NOT be writable by group or others;
else the command SHALL fail before it downloads or runs anything, naming the
directory and `TEMPLSTACK_TAILWIND`. This SHALL NOT apply on Windows, nor to a
compiler that `TEMPLSTACK_TAILWIND` names.

#### Scenario: A directory others can write
- **WHEN** the cache is created and then the version directory is made `0777` or `0720`, or its parent `0707`
- **THEN** both directories were created `0700`, and each later use fails saying the directory is writable by other users (`internal/styles` `TestCacheDirectoryPrivate`)

#### Scenario: Another user's directory
- **WHEN** the cache directories belong to another user than the one the command runs as
- **THEN** the command fails saying the directory belongs to another user (`internal/styles` `TestCacheDirectoryOwner`)

#### Scenario: A link into an open directory
- **WHEN** the version directory is a link to a directory whose parent has mode `0777`
- **THEN** the command fails naming that parent and downloads nothing into it (`internal/styles` `TestCacheDirectoryLinked`)

#### Scenario: A link of the user's own
- **WHEN** the version directory is a link to a private directory, and later the directory the link stands in is made `0777`
- **THEN** the path returned is the resolved one, and then the command fails naming the directory of the link (`internal/styles` `TestTailwindLinkedVersionDirectory`)
