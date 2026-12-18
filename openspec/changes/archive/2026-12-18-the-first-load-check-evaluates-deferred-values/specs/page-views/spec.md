## MODIFIED Requirements

### Requirement: The development check on first load
In development, on the first load of a page whose table has member `v` and
whose document has a region, the runtime SHALL render the region with the
view, detached, and report in the console the first difference, a read
only one side made, or a failure, once; it SHALL change nothing on the
page and send no request but the module's. After the render it SHALL evaluate
what the server computes where it is declared and the view defers: each derived
value, each `Effect`'s value and each leave guard's condition, so that what
they read counts as read by the view.

#### Scenario: Equal pages
- **WHEN** a qualifying page loads in development
- **THEN** nothing is reported

#### Scenario: A difference
- **WHEN** a page's view renders a different text
- **THEN** one message names the page and the first differing place

#### Scenario: Reads on one side
- **WHEN** the view reads a set the server did not, or the server read one the view did not
- **THEN** the message names that resource and its arguments, and the page's busy state and error events are untouched

#### Scenario: A derived value the first render does not show
- **WHEN** a resource is read only by a derived value that the view's first render does not show, and the server read it where the `Derived` is declared
- **THEN** nothing is reported and no request is sent (`browser` `blockPage.test.mjs`: `a read of a derived value the first render does not show is the view's`)

#### Scenario: A derived value the server did not read
- **WHEN** a derived value of the view reads a resource the server's render did not read
- **THEN** one message says the browser reads that resource, which the server's render did not read, and no request is sent (`browser` `blockPage.test.mjs`: `a read of a derived value the server did not make is reported`)

#### Scenario: An Effect's value and a leave guard's condition
- **WHEN** the value of an `Effect` reads one resource and the condition of a `ConfirmLeave` another, and the server read both
- **THEN** nothing is reported and no request is sent; when the server read only the guard's, one message names the `Effect`'s (`browser` `blockPage.test.mjs`: `the reads of an Effect's value and a leave guard's condition are the view's`, `a read of an Effect's value the server did not make is reported`)

#### Scenario: Nothing to check
- **WHEN** the page has no member `v`, runs in production, navigates in place, or has no region
- **THEN** no view module is imported

#### Scenario: The block check stays strict
- **WHEN** a block's server markup lacks its rows' comments
- **THEN** the block check reports it; only the page check leaves block and rows comments out

### Requirement: The reads of a view
The generator SHALL write with each view its reads, a function of the
page's parameters listing every read of its first render, or null when a
read depends on what only rendering gives; `-explain` SHALL name the first
such read. The server evaluates the expression of a `Derived(ctx, EXPR)` where
it is declared, an `Effect`'s value and a `ConfirmLeave` condition at render,
so the reads inside them SHALL be listed too, with the arguments of the first
render, whether or not the first render shows the value, at page level and at
the top level of a component rendered at page level; a page whose only such
reads these are SHALL navigate in the browser.

#### Scenario: Reads at page level
- **WHEN** a page reads a resource at page level with its parameter
- **THEN** its view's reads list that read for the parameter

#### Scenario: A read only rendering finds
- **WHEN** a page reads a resource in a branch, a row or a function literal, or with an argument from another read
- **THEN** its reads are null and `-explain` prints `SSR+CSR; CSR navigation through the server:` with the reason and place

#### Scenario: Reads of deferred values
- **WHEN** pages declare a derived value over a resource at page level, in a component rendered at page level, over two resources, shown or only by a closed block, or over a read whose argument is state, and pages run an `Effect` over a resource, over a read whose argument is state, or guard leaving with a condition that reads a resource
- **THEN** each view's reads list those reads, none of the pages stops or navigates through the server (`internal/templgen` `TestDerivedReadsListed`)

#### Scenario: Explain lists such pages as browser navigations
- **WHEN** `-explain=all` runs over that tree
- **THEN** every page is `SSR+CSR` with no reason to navigate through the server (`cmd/templstack` `TestExplainAllDerivedReads`)

## ADDED Requirements

### Requirement: A block opened later shows a derived value alike
A derived value that a block over state shows, closed at the first render, SHALL
read its resource from the results the server's table carries when the block
opens, on a first load and after a navigation the browser renders, and the
block's markup SHALL be the server's for the page opened. The pages coherence
suite SHALL evaluate what the view defers as the check does, and SHALL hold a
page whose derived value only a block shows, shown or hidden, and a page
whose `Effect` and leave guard read resources.

#### Scenario: A first load
- **WHEN** the block of `/derivedhidden` is bound as a first load binds it, then opened
- **THEN** the derived value reads its resource from the table's results and the block's markup equals the server's for `/derivedhidden?shown=true` (`internal/coherence/pages` `TestDerivedOpensOnFirstLoad`)

#### Scenario: A navigation
- **WHEN** the view of `/derivedhidden` is rendered as a navigation the browser renders does, from the results of the reads its module lists, then its block is opened
- **THEN** the markup equals the server's for the page opened (`internal/coherence/pages` `TestDerivedOpensOnNavigation`)

#### Scenario: The coherence pages
- **WHEN** the suite renders `/derivedhidden`, `/derivedhidden?shown=true` and `/effectsreads` on the server and the view in Node
- **THEN** markup, identities and reads agree (`internal/coherence/pages` `TestPagesCoherence`)
