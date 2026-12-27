## ADDED Requirements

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

## MODIFIED Requirements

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
