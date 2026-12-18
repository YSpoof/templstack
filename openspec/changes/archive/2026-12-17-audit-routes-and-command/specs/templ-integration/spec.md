## ADDED Requirements

### Requirement: -json belongs to -explain=all
`templstack generate -json`, alone or with `-explain` or with `-mark`, SHALL be
wrong usage: the usage line (`usage: templstack generate [-explain |
-explain=all [-json] | -mark] [directory...]`) on standard error, exit status 2,
nothing on standard output, and nothing generated, so a script that reads the
JSON never gets an empty answer with exit status 0.

#### Scenario: -json without -explain=all
- **WHEN** `templstack generate -json`, `generate -explain -json` or `generate -mark -json` runs over a route tree
- **THEN** the exit status is 2, standard output is empty, the usage line is printed, and no file is generated (`cmd/templstack` `TestJSONUsage`)

### Requirement: A linked app.templ is an error
An `app.templ` that is a symbolic link SHALL be an error naming it, with exit
status 1, for `generate`, `generate DIRECTORY`, `-explain` and `-mark`, since
the command reads no template through a link and its directory would otherwise
be the root of a route tree that gets no handler and no check of the universal
rule. The message SHALL be `app.templ is a symbolic link, and links are not
read: its route tree would get no handler`.

#### Scenario: A link to a template
- **WHEN** `app.templ` links to a template and `posts/index.templ` holds a page that breaks the universal rule
- **THEN** each of the four commands prints the message, standard output is empty and the exit status is 1 (`cmd/templstack` `TestLinkedRootFileRefused`)

### Requirement: Control characters are printed as text
`templstack generate`, `templstack daisyui` and the generation of `templstack
dev` SHALL write every control character of what they print from the tree (a
file's or directory's name, the reason after `//templstack:server`, a pattern
of `.gitignore`, a compiler's message) except the line feed and the tab as
`\u00XX`, and every byte that is not UTF-8 as `\xXX`; a name inside a message
SHALL have the line feed and the tab written so too. `-json` SHALL carry the
reason as it is, escaped by JSON.

#### Scenario: A reason with escape sequences
- **WHEN** a page is marked `//templstack:server ok \x1b[2J\x1b]0;owned\x07 gone \u009b1m\x7f` and `-explain` or `-explain=all` runs
- **THEN** standard output holds `SSR: //templstack:server ok \u001b[2J\u001b]0;owned\u0007 gone \u009b1m\u007f` and no control character (`cmd/templstack` `TestReasonControlCharactersAsText`)

#### Scenario: The reason in JSON
- **WHEN** `-explain=all -json` runs over the same page
- **THEN** the page's `reason` is the text as written and the output holds no control character (`cmd/templstack` `TestReasonControlCharactersAsText`)

#### Scenario: A file name
- **WHEN** a template is named `out\x1b[31m\nfake.templ:1:1: fine/x.templ` and another `bad\x1b[2J\xff.templ`
- **THEN** standard error holds `bad\u001b[2J\xff.templ:1:1: the name of a template may use letters, digits, '-', '_', '.' and '~': rename it` and `out\u001b[31m\u000afake.templ:1:1: fine/x.templ:4:7: undefined: missing`, and nothing else (`cmd/templstack` `TestNameControlCharactersAsText`)

#### Scenario: The characters kept
- **WHEN** text with U+FFFD, the line feed and the tab is printed
- **THEN** U+FFFD is kept, the line feed and the tab are kept where the caller keeps them, and `\x00 \x1b \x7f U+0085 U+009b` are written as `\u0000` and the like (`cmd/templstack` `TestVisible`)

### Requirement: Only a regular file is read at a generated file's name
The write phase and the generator SHALL read only a regular file, also through
a link, at the name of a generated file (`name_templ.go`,
`routes_templstack.go`). A named pipe or a device there SHALL NOT be read, since
the read might never end: the write phase SHALL replace it with the generated
file as it replaces a link, and the removal of stale files SHALL leave it.

#### Scenario: Write phase
- **WHEN** a named pipe stands at the name of a file to write and another at the name of a generated file to remove
- **THEN** the call returns within seconds, the first is replaced by a regular file with the new content, and the second is left a pipe (`cmd/templstack` `TestWritePhaseReadsNoPipe`)

#### Scenario: Generation over a pipe
- **WHEN** `templstack generate` runs over a tree where a named pipe stands at `posts/post_templ.go`
- **THEN** it ends with exit status 0 and the file is a regular file holding the generated function (`cmd/templstack` `TestGeneratedNameTakenByPipe`)
