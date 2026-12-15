# url-state Specification

## Purpose

Keeps a search term, a filter, a sort order or a page number in the URL's
query: a signal declared with `Query` starts from the page request's URL on
the server and is written back to the address bar in the browser, so it
survives a reload, can be shared as a link, and back undoes it.

## Requirements

### Requirement: Declaring URL state
`Query(ctx, key, initial)` SHALL return a signal of the render, of type
`int`, `float64`, `string` or `bool`, that is used like a signal of `State`
(`Bind`, expressions, effects, handlers, shard arguments) and whose value
lives in the page URL's query under `key`.

#### Scenario: Bound search box
- **WHEN** a page declares `{{ q := Query(ctx, "q", "") }}` and renders `<input { Bind(q)... }>`
- **THEN** the field follows `q` as for any bound signal

#### Scenario: Unsupported type
- **WHEN** a template declares `Query(ctx, "f", []string{})`
- **THEN** generation fails with a message that names the four allowed types

### Requirement: Keys of URL state
A key SHALL be a constant string of an ASCII letter followed by ASCII
letters, digits, `-`, `_` and `.`, at most 32 bytes, by the same rule in the
generator, the render and the browser, pinned in one shared table. One render
SHALL declare a key at most once, counting `Query` and `QueryFlag` together;
a second declaration SHALL fail the render with a message that names the
key.

#### Scenario: Reserved form
- **WHEN** a template declares `Query(ctx, "_form", "")`
- **THEN** generation fails and names the key rule

#### Scenario: Key declared twice
- **WHEN** a layout and its page both declare `Query(ctx, "q", "")`
- **THEN** the render fails with a message naming `q`

#### Scenario: A flag and a value on one key
- **WHEN** a page declares `Query(ctx, "add", "")` and `QueryFlag(ctx, "add")`
- **THEN** the render fails with a message naming `add`

### Requirement: Initial value from the request
The server SHALL start URL state from the page request's URL: when exactly
one well-formed pair carries the key and its value is in the type's text
form within the length limit, the signal SHALL start from that value;
otherwise (absent, repeated, malformed, not canonical, too long) from
`initial`. An invalid value SHALL never cause an error status.

#### Scenario: Value in the URL
- **WHEN** `/search?q=go+lang&page=2` is requested and the page declares `q` as `string` and `page` as `int`
- **THEN** the page renders with `q` equal to `go lang` and `page` equal to 2

#### Scenario: Invalid value
- **WHEN** `/search?page=02` is requested and `page` is declared with initial value 1
- **THEN** the page renders with status 200 and `page` equal to 1

#### Scenario: Repeated key
- **WHEN** `/search?q=a&q=b` is requested
- **THEN** `q` starts from its initial value

### Requirement: Text forms of URL state
The server and the browser SHALL parse a query and write a value by one rule,
pinned in one shared table read by the tests of both: pairs split at `&` and
at the first `=`, `+` as space, percent escapes as UTF-8, a pair with a
malformed escape, invalid UTF-8 or `;` skipped; an `int` in canonical
decimal, a `float64` in the value codec's text form, a `bool` as `true` or
`false`, a `string` as itself; at most 1024 bytes per decoded value.

#### Scenario: Same verdict on both sides
- **WHEN** the shared table holds the raw query `n=%ZZ&n=5` for an `int` key `n`
- **THEN** the server and the browser both read 5

#### Scenario: Float text
- **WHEN** the URL holds `x=1.50` for a `float64` key `x` with initial value 0
- **THEN** both sides read 0

### Requirement: Where URL state is declared
URL state SHALL be declared in a page render outside every shard. A
declaration inside a shard's own render SHALL fail that render, and the
generator SHALL refuse it where it sees it in a shard component, both with a
message that says to declare it in the page and pass it as an argument.
Without a request (a context made for a test), the initial value SHALL be
used.

#### Scenario: Declared in a shard
- **WHEN** a shard component declares `Query(ctx, "q", "")`
- **THEN** generation fails with a message that says to pass the signal as an argument

#### Scenario: Passed as a shard argument
- **WHEN** the page declares `q` and passes it to a shard, and the visitor changes `q`
- **THEN** the shard is rendered again with the new value

### Requirement: URL state in the page is checked strictly
The browser SHALL bind a signal to the URL only from an entry of a signal
table that carries the page's token, or the token of the shard answer it came
with, or from an entry inside a marker that carries that token, and that names the key, a scalar type and an initial value of that
type. It SHALL refuse a second signal bound to the same key and an entry
that binds a known signal differently; an entry without a binding SHALL
reuse the signal as it is.

#### Scenario: Forged binding
- **WHEN** content placed as data carries a marker or a signal table without the token that binds a signal to `q`
- **THEN** the address bar never follows that signal

#### Scenario: Shard content
- **WHEN** a shard rendered again writes the entry of its argument `q` without a binding
- **THEN** `q` stays bound to the URL

### Requirement: Changes are written back
A change of URL state SHALL replace the current history entry's URL 300 ms
after the last change, never add an entry. The key's pair SHALL be set where
it was, or appended; it SHALL be removed when the value equals the initial
value. Other pairs SHALL keep their text and order and the fragment SHALL
stay. A value whose text exceeds the length limit SHALL NOT be written and
SHALL be reported once in the console; the signal keeps it.

#### Scenario: Typing
- **WHEN** a visitor on `/search?sort=new` types `go` into the field bound to `q`
- **THEN** 300 ms after the last key the address is `/search?sort=new&q=go`, and history holds no new entry

#### Scenario: Back to the initial value
- **WHEN** the visitor clears the field
- **THEN** the address becomes `/search?sort=new`

### Requirement: Writes are spaced
Two writes of URL state SHALL be at least one second apart, and nothing SHALL
be written while a navigation in place is under way. A write the browser
refuses SHALL be reported once in the console and SHALL stop nothing.

#### Scenario: A value that keeps changing
- **WHEN** a bound value changes every 400 ms for 30 seconds
- **THEN** the address is written at most once a second, and holds the last value at the end

### Requirement: Pending writes and navigation
A write not yet made SHALL be made at once when the runtime starts a
navigation and when the page is hidden, and SHALL be dropped when back or
forward changes the current entry first.

#### Scenario: Link right after typing
- **WHEN** the visitor types into the field bound to `q` and clicks a link to another page within 300 ms, then goes back
- **THEN** the entry gone back to holds the typed value and shows it

### Requirement: Back and forward between URL states
Back or forward to an entry of the page on screen that differs from the
current URL only in the page's URL-state keys SHALL set each such signal
from the entry's URL (its initial value when absent or invalid), restore the
entry's scroll position, and fetch nothing.

#### Scenario: Back to the previous page number
- **WHEN** a visitor on `/posts?page=2`, reached by a link from `/posts`, goes back
- **THEN** `page` is 1, the shards that take it render again, and the page itself is not fetched

### Requirement: Links that change only URL state
A link or GET form followed in place whose destination has the page's path,
no fragment, and differs from the current URL only in the page's URL-state
keys SHALL add a history entry (or replace it when asked), set the signals
from the destination, keep the scroll position, fetch and prefetch nothing,
and fire `templstack:navigate`. Any other destination SHALL be navigated as
before.

#### Scenario: Pager link
- **WHEN** a visitor on `/posts` clicks `<a href="/posts?page=2">` and `/posts` declares `page`
- **THEN** the address is `/posts?page=2`, `page` is 2, a history entry was added and no request for `/posts?page=2` was made

#### Scenario: Another parameter
- **WHEN** the link is `/posts?page=2&tag=go` and `tag` is not declared
- **THEN** the destination is fetched and shown as for any link

### Requirement: Go and Replace to URL state
`ui.Go` and `ui.Replace` to a destination that differs from the current URL
only in the page's URL-state keys SHALL set the signals from the destination
without a fetch, adding or replacing the history entry, and SHALL resolve as
any navigation shown.

#### Scenario: Next page from a handler
- **WHEN** a handler on `/posts` runs `ui.Go("/posts?page=2")` and `/posts` declares `page`
- **THEN** `page` is 2, a history entry was added and no request for the page was made

### Requirement: URL-state changes keep the document
A navigation that changes only URL state SHALL set no pending mark and SHALL
NOT ask the leave guard: the document and its unsaved input stay.

#### Scenario: Guarded page
- **WHEN** a leave guard is true and the visitor follows a pager link that changes only `page`
- **THEN** no confirmation appears and the signals are set

### Requirement: URL state without JavaScript
The server render of a URL SHALL reflect its URL state, so a visitor without
JavaScript and a search engine get the state the URL names.

#### Scenario: Shared link
- **WHEN** a client without JavaScript requests `/search?q=go`
- **THEN** the response shows the results for `go`

### Requirement: Presence flags
`QueryFlag(ctx, key)` SHALL return a `bool` signal of the render that is URL
state under `key` by presence: true when the address holds exactly one
well-formed pair with the key, whatever its value; false otherwise (none,
repeated, over the length limit). Both sides SHALL read it by one rule,
pinned in the shared table. Its key and place SHALL follow `Query`'s rules.

#### Scenario: Empty value
- **WHEN** `/?add=` is requested and the page declares `QueryFlag(ctx, "add")`
- **THEN** the page renders with the flag true

#### Scenario: Absent key
- **WHEN** `/` is requested
- **THEN** the flag is false

#### Scenario: Any value
- **WHEN** `/?add=false` is requested
- **THEN** the flag is true

#### Scenario: Repeated flag
- **WHEN** `/?add&add=1` is requested
- **THEN** the flag is false on the server and in the browser

### Requirement: Writing a presence flag
Setting a flag true SHALL write the key with an empty value (`key=`) where
its pair was, or appended, unless the address already reads true, which
SHALL be left as it is; setting it false SHALL remove every pair of the key.
History entries, the spacing of writes, pending writes, back and forward and
links that change only URL state SHALL treat a flag as any URL state.

#### Scenario: Open
- **WHEN** a handler on `/` runs `add.Set(true)`
- **THEN** 300 ms later the address is `/?add=`, and history holds no new entry

#### Scenario: Close
- **WHEN** the flag is set false on `/?sort=new&add=`
- **THEN** the address becomes `/?sort=new`

#### Scenario: A value is kept
- **WHEN** the address is `/?add=1` and the flag, true, is set true again or another key is written
- **THEN** the pair stays `add=1`

#### Scenario: Link to the flag
- **WHEN** a visitor on `/` clicks `<a href="/?add=">`
- **THEN** the flag is true, a history entry was added and the page was not fetched; back sets it false
