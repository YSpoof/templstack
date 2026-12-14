## ADDED Requirements

### Requirement: Page head from a component
`ui.Head()` SHALL be a component that a page, a layout or an error page
places anywhere, with children. In a page render it SHALL write nothing where
it stands; its children SHALL render with the render's context and be placed
in the document's head after the whole page has rendered. Values in the
children SHALL be escaped as anywhere else. Outside a page render (no page
handler around it) it SHALL write nothing and not fail.

#### Scenario: Title set by a page
- **WHEN** a page inside the root layout of `examples/pagehead` renders `@ui.Head() { <title>{ t }</title> }` with `t` holding `First post`
- **THEN** the document's head holds `<title>First post</title>` and the body holds nothing from `ui.Head`

#### Scenario: Escaped value
- **WHEN** a page renders `@ui.Head() { <meta name="description" content={ d }/> }` with `d` holding `"><script>x</script>`
- **THEN** the head holds one `meta` element whose `content` is that text, and no `script` element from it

#### Scenario: Go page function
- **WHEN** a Go page function returns `ui.Wrap(ui.Head(), title)` with `title` rendering `<title>Report</title>`
- **THEN** the document's title is `Report`

#### Scenario: Component rendered alone
- **WHEN** a component holding `ui.Head` is rendered with templ outside a page handler
- **THEN** the output holds nothing from `ui.Head` and the render succeeds

### Requirement: What page head may hold
The content of `ui.Head` SHALL hold only `title` elements, `meta` elements
that the head digest leaves out, and `link` elements that the head digest
leaves out, with white space and comments between them, which SHALL be
dropped. Attribute values SHALL be classified after decoding character
references, as the browser reads them.

#### Scenario: Canonical and Open Graph accepted
- **WHEN** a page renders `@ui.Head()` with `<link rel="canonical" href="/posts/1"/>`, `<meta property="og:title" content="A"/>` and a comment
- **THEN** the head holds both elements, no comment from it, and the page's head digest equals that of the same page without `ui.Head`

### Requirement: Refused page head content
Any other content of `ui.Head` SHALL fail the render, answered as any failing
page (500, the error page), with an error naming it: an element the digest
counts, saying it counts toward the head digest and belongs in the layout's
head; another element, text, or an unclosed tag or comment, listing what is
allowed; a reactive value, saying the head does not update it.

#### Scenario: Stylesheet refused
- **WHEN** a page renders `@ui.Head() { <link rel="stylesheet" href="/a.css"/> }`
- **THEN** the response has status 500, the log names `<link rel="stylesheet"` and the head digest, and the error page is shown

#### Scenario: Script refused
- **WHEN** a page renders `@ui.Head() { <script src="/x.js"></script> }`
- **THEN** the render fails with an error naming `<script>`

#### Scenario: Body element refused
- **WHEN** a page renders `@ui.Head() { <div>x</div> }`
- **THEN** the render fails with an error naming `<div>` and listing title, descriptive meta and link

#### Scenario: Reactive attribute refused
- **WHEN** a page renders `@ui.Head() { <meta name="description" content={ s.Get() }/> }` with `s` a signal
- **THEN** the render fails with an error saying the head does not update a reactive value

#### Scenario: Behavior meta refused
- **WHEN** a page renders `@ui.Head() { <meta http-equiv="refresh" content="5"/> }`
- **THEN** the render fails with an error naming the `meta` element and the head digest

#### Scenario: Encoded stylesheet refused
- **WHEN** a page renders `@ui.Head() { <link rel="&#115;tylesheet" href="/a.css"/> }`
- **THEN** the render fails with an error naming the `link` element and the head digest

#### Scenario: Link with an event attribute refused
- **WHEN** a page renders `@ui.Head() { <link rel="canonical" href="/x" onload="go()"/> }`
- **THEN** the render fails with an error naming the `link` element and the head digest

### Requirement: Precedence in the page head
Each `ui.Head` SHALL be one block, in render order. A document SHALL hold at
most one `title` from the head and blocks: the last one rendered. A block
SHALL replace every earlier element with a key it holds and keep its own
repeated elements. A `title` or a descriptive `meta` written directly in the
head SHALL be the earliest block. A `link` written directly in the head
SHALL stay where it is.

#### Scenario: Page overrides the layout
- **WHEN** the root layout's head holds `@ui.Head() { <title>Site</title> }` before `{ children... }` and the page renders `@ui.Head() { <title>Post</title> }`
- **THEN** the document holds one `title`, `Post`

#### Scenario: Default kept
- **WHEN** the layout's `ui.Head` sets a `description` and the page's `ui.Head` sets only a `title`
- **THEN** the document holds the page's title and the layout's description

#### Scenario: Literal title in the layout
- **WHEN** the layout writes `<title>Site</title>` directly in its head and the page renders `@ui.Head() { <title>Post</title> }`
- **THEN** the document holds one `title`, `Post`

#### Scenario: Repeated property in one block
- **WHEN** the layout's block holds one `og:image` and the page's block holds two
- **THEN** the document holds the page's two `og:image` elements and not the layout's

#### Scenario: Nested layouts
- **WHEN** the root layout, the `posts` layout and the page each set a `title` with `ui.Head`
- **THEN** the document's title is the page's

### Requirement: Keys in the page head
The key of a `meta` element SHALL be its `name`, else its `property`, else
its `itemprop`, compared in ASCII lower case without surrounding white space.
The key of a `link` element SHALL be its `rel` tokens, compared the same way.

#### Scenario: Name in another case
- **WHEN** the layout's block holds `<meta name="Description" content="A"/>` and the page's block `<meta name="description" content="B"/>`
- **THEN** the document holds one description, `B`

#### Scenario: Property and name differ
- **WHEN** the layout's block holds `<meta property="og:title" content="A"/>` and the page's block `<meta name="title" content="B"/>`
- **THEN** the document holds both elements

### Requirement: Head region
When a page render placed `ui.Scripts` or `ui.Head`, the server SHALL write
the head's `title` and descriptive `meta` elements, merged with the blocks of
`ui.Head` by precedence, as one region at the end of the head, between two
marker comments that carry the render's token; the elements SHALL NOT remain
at their former places. The region SHALL NOT change the head digest. A page
render with neither SHALL be written unchanged.

#### Scenario: Region at the end of the head
- **WHEN** the home page of `examples/pagehead` is rendered
- **THEN** the head ends with a start marker, `<title>Page head</title>`, the root layout's description `meta` and an end marker, both markers carrying the token the script element announces, and the head holds no other `title`

#### Scenario: Digest unchanged
- **WHEN** two pages of one layout set different titles and descriptions with `ui.Head`
- **THEN** their head digests are equal

#### Scenario: Plain render unchanged
- **WHEN** a page whose head has neither `ui.Scripts` nor `ui.Head` is rendered
- **THEN** its output equals the output without this feature

### Requirement: Template content in the head
The content of a `template` in the head SHALL NOT be read as head elements:
it SHALL stay in the template and count toward the head digest as written.

#### Scenario: Title inside a template
- **WHEN** a layout's head holds `<template><title>In</title></template>` and `<title>Out</title>`
- **THEN** the region holds `<title>Out</title>` only and the template keeps its title

### Requirement: Page head needs a readable head
When `ui.Head` was used and the document has no head element before its
body, or a head the server cannot read (an unclosed comment, tag or raw
text, or text other than white space in the head), the render SHALL fail with an error
saying so. Without `ui.Head`, such a document SHALL render as before.

#### Scenario: Unreadable head
- **WHEN** a layout's head holds an unclosed comment and the page renders `@ui.Head() { <title>x</title> }`
- **THEN** the render fails with an error saying the head cannot be read

#### Scenario: Text in the head
- **WHEN** a layout writes text in its head and the page renders `@ui.Head() { <title>x</title> }`
- **THEN** the render fails with an error saying the head cannot be read

#### Scenario: No head element
- **WHEN** a `bare` page without a head element renders `@ui.Head() { <title>x</title> }`
- **THEN** the render fails with an error saying the document has no head element

### Requirement: Where page head is refused
`ui.Head` inside a shard SHALL fail the render, in a page render and in a
shard request alike, with an error saying a shard cannot change the head.
`ui.Head` inside the children of another `ui.Head` SHALL fail the render.

#### Scenario: Shard in a page
- **WHEN** a shard placed in a page renders `@ui.Head() { <title>x</title> }`
- **THEN** the page render fails with an error saying a shard cannot change the head

#### Scenario: Shard request
- **WHEN** a shard request renders a shard component that holds `ui.Head`
- **THEN** the shard response is a failure and holds none of the content

#### Scenario: Nested
- **WHEN** a page renders `@ui.Head() { @ui.Head() { <title>x</title> } }`
- **THEN** the render fails with an error naming `ui.Head` inside `ui.Head`

### Requirement: Page head of error pages
An error page SHALL set its head with `ui.Head` as a page does. The blocks of
a page that failed or named no page SHALL NOT reach the error page's
document.

#### Scenario: Not-found title
- **WHEN** a path names no page and the error page renders `@ui.Head() { <title>Not found</title> }`
- **THEN** the 404 response's title is `Not found`

#### Scenario: Failed page's title dropped
- **WHEN** a page renders `@ui.Head() { <title>Post</title> }` and then fails
- **THEN** the 500 response's error page holds no `Post` title
