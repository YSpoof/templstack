## ADDED Requirements

### Requirement: A view's forms are placed at navigation
A view navigation SHALL be answered with the frame document only where the
middleware of the package of every form its view reaches ran for the request
the page's chain handed on, as a render of the page by the server checks for
each form it writes (`viewFormsPlaced`). Where one did not, the answer SHALL
be the page's answer to the request, rendered whole, as the server navigation
gives it. A frame document SHALL keep the generation of a live read and the
descriptors of its forms.

#### Scenario: A form behind middleware the chain did not run
- **WHEN** the form of a view is behind middleware the page's chain did not run, and a view navigation asks
- **THEN** the answer equals the `GET` navigation's

#### Scenario: A live read and a form
- **WHEN** a page with a live read and a form is view-navigated to
- **THEN** the frame document holds the generation read before the reads (member `l`) and the form's descriptor (member `d`); with the form behind middleware that did not run, the answer is the server navigation's, but for the generation, which the reads moved

### Requirement: ui.NotFound in a page of a view
A page that calls `ui.NotFound(body)` SHALL answer a document load with 404
and the body, and a server navigation with 404, a frame digest and the body;
a view navigation SHALL be answered 200 with the frame document
(`X-Templstack-View: 1`) and the region left to the browser's render of the
view, which renders the body; the page data request SHALL answer the reads as
for any page. The generator stops a page that calls `ui.NotFound` yet (`calls
ui.NotFound: move the decision into a resource`), so no generated view renders
it.

#### Scenario: A post that is gone
- **WHEN** a page whose region decides from its read that the post is gone calls `ui.NotFound` with a body, and is loaded, navigated to by the server, and by view
- **THEN** the load answers 404 with `<p>no post `, the server navigation 404 with a frame digest, the view navigation 200 with the frame document and none of the body, and the page data request 200 with no view header

### Requirement: The head region of a frame document in two parts
The frame document of a view navigation SHALL write its head region as
`<!--ts^ TOKEN-->BEFORE<!--ts^ TOKEN page-->AFTER<!--/ts^ TOKEN-->`: BEFORE the
head's own elements merged with the layouts' `ui.Head` blocks ahead of the
page region, AFTER the blocks behind it merged; the head of a layout with no
block before is its own elements alone, and the page's own blocks SHALL never
render. A `GET` navigation's region SHALL have no separator. Merging as the
server merges, each block removes the elements before it of a key it holds
and keeps its own repeats, and of the titles left, all from one block, the last
stays; folding the merged BEFORE, the page's blocks and the merged AFTER SHALL
equal folding the head's elements and every block in render order. The key of
an element SHALL be `title`, `meta ` and the first of `name`, `property` and
`itemprop` trimmed and lower-cased (A to Z; `meta` for none), or `link ` and
the tokens of `rel` in lower case joined by a space; `browser/testdata/headmerge.json`
pins the keys and the merges for both sides.

#### Scenario: Before, after and none
- **WHEN** a layout writes a `ui.Head` before the page region and one after it, or only one of them, and the page's block is `<title>Page</title><meta name="description" content="page">`
- **THEN** the frame document's region is the merged prefix, the separator and the merged suffix, as each case lists, and merging the two parts around the page's block gives the `GET` navigation's region

#### Scenario: The split merge equals the merge
- **WHEN** the cases of titles in each part, a title only after the region, repeats inside a block, the same key before and after, several blocks per part and empty blocks are merged whole and in parts
- **THEN** the results are equal

#### Scenario: The tables of both sides
- **WHEN** `headmerge.json`'s key and merge cases run through the server's `headKey` and `mergeHead`, and the browser's
- **THEN** each gives the case's key and merge

### Requirement: The browser renders the head of a view navigation
After a view navigation, `mergeViewHead` SHALL write, in place of everything
between the start and end comments of the frame document's head region, the
elements before its separator, the view's head blocks (`b.head`, one
`[[KEY, HTML], ...]` per `ui.Head` call, in render order) and the elements
after the separator, merged, with the separator removed, so that the swap
shows it as a server navigation's region. A frame document without a head
region in two parts SHALL be left as it is, and the swap copies the title. In
development, the check after a view navigation SHALL compare the head region
too, reporting once where it differs from the server's render of the URL and
nothing where equal. `viewHead.js` SHALL load only with the view navigation.
The builder collects `b.head` (`headBlock`), which the generator does not
write yet: the tests set it in the view.

#### Scenario: Blocks between the layouts' elements
- **WHEN** a view's head blocks are merged with the layouts' elements before and after the page region
- **THEN** the head holds the merge, the separator is gone and the swap takes the region as a server navigation's

#### Scenario: A view without head blocks
- **WHEN** a view has no head blocks
- **THEN** the layouts' elements show and the separator is removed

#### Scenario: No two parts
- **WHEN** the frame document has no head region in two parts
- **THEN** nothing changes

#### Scenario: Loading
- **WHEN** pages.js names no views, or names one
- **THEN** `viewHead.js` does not load in the first case and does in the second

#### Scenario: The development check
- **WHEN** a view's head differs from the server's, and when it equals it
- **THEN** one report is made, and none

### Requirement: Islands in a view the browser renders
A shard placed in a view the browser renders SHALL write the shard's comments
as the server's placement does: `<!--ts# TOKEN NAME 0.N WORDS PAYLOAD-->`,
the instance `0.N` in render order, the placement's word (`Component` as
`defer`, with no content, which the runtime loads after the bind; `Defer`
and `Lazy` with the fallback the view renders), the words of the handle
(`live` as `live=0`, the browser holding no generation), the payload of the
arguments as the server's writer encodes it (a signal as `[ID, TYPE, VALUE]`,
its binding after), the fallback's markup with its markers as the view's, and
the end comment; its fallbacks SHALL take the identities of the region in
render order. A kind other than `component`, `defer` or `lazy`, an empty name,
a word the runtime's reader refuses, a slice or a derived value as argument
SHALL throw. An island inside a block, or in a render without a page view's
slots, SHALL throw: the generator will stop such a page. After the bind the
runtime SHALL load the islands as it loads the server's deferred shards: one
shard request per `Component` and `Defer`, none for `Lazy` until its fallback
comes near the viewport, each carrying the instance the view numbered and its
arguments; a failed load SHALL keep the fallback and set `Failed()`. A live
island SHALL be listed by the page's live connection with generation 0, a
refresh frame SHALL ask for exactly one shard request, and an open frame
without a refresh frame none. The development checks (on the first load and
after a view navigation) SHALL compare the islands' comments, without tokens,
generations and the form of signal entries, skipping a `Component`'s body.
`browser/testdata/islands.json` pins the comments against the server's render
(`rx/ref` `TestIslandsTwins`). The generator does not write `b.island` yet.

#### Scenario: Every case of the table
- **WHEN** the views written by hand for `islands.json` render in the browser
- **THEN** each has a case and writes what the server's placement writes

#### Scenario: Identities in render order
- **WHEN** a view places three islands that declare state
- **THEN** their fallbacks' signals are `"0:0"`, `"0:1"`, `"0:2"`

#### Scenario: A live island
- **WHEN** a view places `["app.cards", "every=5000", "live"]` with `Lazy`
- **THEN** it writes `<!--ts# T app.cards 0.1 lazy every=5000 live=0 []--><!--/ts# T-->`

#### Scenario: A fallback with markers
- **WHEN** a `Defer` fallback holds a reactive text of a state of the view
- **THEN** it renders the marker as the view's, payloads aside, as the server's

#### Scenario: Islands that throw
- **WHEN** an island is placed inside a block, outside a page view's slots, with a kind `later`, an empty name, the word `later` or `every=5`, a slice, or a derived value
- **THEN** it throws, naming the block, the kind, the name, the word, `every`, the slice or the derived value

#### Scenario: Islands after a navigation
- **WHEN** a view with a `Component`, a `Defer` and a `Lazy` is navigated to
- **THEN** one shard request is made for each of the first two, none for the third until it is seen, each with its instance and arguments, and a failed one keeps its fallback and sets `Failed()`

#### Scenario: A live island of a browser render
- **WHEN** the page's live connection opens, and the server answers with a refresh frame for the island, or with an open frame only
- **THEN** the island is listed with generation 0, and exactly one shard request follows the refresh frame and none the open frame

#### Scenario: The checks
- **WHEN** the server's first load and the browser's render are compared, where the islands agree and where a fallback differs
- **THEN** the check is silent in the first case and reports in the second, a `Component`'s content and the empty `defer` being one

### Requirement: URL state and stored state in a view the browser renders
A view's render SHALL start a URL-state signal from the destination URL's
query by the server's rule (`browser/testdata/query.json`): `$.query(b, key,
type, initial)` the value of the key, the initial where the query holds none
of its form, with the binding `["q", key, initial]`, and `$.queryFlag(b, key)`
whether the query holds the key; a render with no URL reads an empty query.
The view's `reads` SHALL take the URL's query, without `?`, as their last
input (`$q`), and a view navigation's request SHALL keep the query. Once the
view is bound its URL state SHALL be the page's, so a navigation that changes
only it fetches nothing and the signal follows the address. `b.stored(kind,
key, type, initial)`, kind `l` or `t`, SHALL render the initial value as the
server does, then the bind SHALL read storage and render its readers again in
the swap's task, and a change SHALL be written back to storage; a storage
signal given to an island SHALL carry the stored value, and the registry's
signal SHALL be the one the view's markers read. The generator does not write `$.query`, `$.queryFlag`, `b.stored` or
`b.snapshot` yet.

#### Scenario: The query rule
- **WHEN** each row of `query.json` is rendered with its query
- **THEN** `$.query` and `$.queryFlag` give the row's value, and `$.query` with no URL gives the initial

#### Scenario: A navigation with a query
- **WHEN** a view navigation goes to `/a?page=3&add`
- **THEN** one `POST` goes to `/a?page=3&add`, the reads get `page=3&add`, the view shows `3` and `true`, and the page's URL state is `add` and `page`; a following navigation to `/a?page=4&add` makes no request and shows `4`

#### Scenario: A storage signal
- **WHEN** a view with a storage signal whose key holds `"y"` is navigated to
- **THEN** the view's render sees the initial `x`, the swap shows `y`, and a change to `z` is written to storage as `"z"`

#### Scenario: A storage signal as an island's argument
- **WHEN** an island is given the storage signal
- **THEN** its request carries `["0:2","t","y"]` and setting the registry's signal changes the text the view shows
