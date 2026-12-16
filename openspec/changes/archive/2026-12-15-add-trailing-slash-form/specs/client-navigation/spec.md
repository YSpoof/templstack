## MODIFIED Requirements

### Requirement: The page list
The browser SHALL learn the application's pages from the module
`/_templstack/pages.js` of the handler that served the page, whose patterns
and registration the `routing` capability specifies (requirement "Page list
for client navigation"). A link SHALL be a page of the application when its
path, without one trailing slash other than the root's, matches a pattern; a
parameter segment SHALL match any non-empty segment.

#### Scenario: Parameter value the server refuses
- **WHEN** `/posts/{}` is in the list and a visitor clicks a link to `/posts/abc` for a page with an integer parameter
- **THEN** the destination is fetched and the server's not-found page is shown in place

#### Scenario: Unknown path
- **WHEN** a visitor clicks a link to `/nothing-here`, which matches no pattern
- **THEN** the browser loads it as a document and shows the server's not-found page

#### Scenario: Page of another tree
- **WHEN** a page served by `lan.Handler()` links to `/admin`, a page of another tree, and the visitor hovers and clicks it
- **THEN** nothing is prefetched or fetched in place, and `/admin` loads as a document

#### Scenario: Other form of a page address
- **WHEN** `/about` is in the list and a visitor clicks a link to `/about/`, or a slash tree's page links to `/about`
- **THEN** the destination is fetched in place, the server's redirect to the tree's form is followed in place, and the address bar ends at that form

### Requirement: Which links are current
A link SHALL be current when it is an `a` or `area` with `href`, of the
page's origin and of scheme `http` or `https`, with no `#` in its URL, and
its path, compared segment by segment with each segment percent-decoded and
one trailing empty segment dropped, is the path on screen (exact) or a
prefix of it (prefix). The query SHALL be ignored. The table
`browser/testdata/current.json` SHALL pin the rule.

#### Scenario: Exact
- **WHEN** the page on screen is `/posts?page=2` and a link points to `/posts`
- **THEN** the link is current

#### Scenario: Fragment
- **WHEN** the page on screen is `/about` and a link points to `/about#team`
- **THEN** the link is not current

#### Scenario: Prefix by segments
- **WHEN** the page on screen is `/posts/7` and links to `/posts` and `/post` ask for prefix matching
- **THEN** the link to `/posts` is current and the link to `/post` is not

#### Scenario: Encoded path
- **WHEN** the page on screen is `/caf%C3%A9` and a link points to `/café`
- **THEN** the link is current

#### Scenario: Trailing slash
- **WHEN** the page on screen is `/posts/` and a link points to `/posts`, or the page is `/posts` and the link `/posts/`
- **THEN** the link is current

#### Scenario: Prefix in a slash tree
- **WHEN** the page on screen is `/posts/1/` and a link to `/posts/` asks for prefix matching
- **THEN** the link is current
