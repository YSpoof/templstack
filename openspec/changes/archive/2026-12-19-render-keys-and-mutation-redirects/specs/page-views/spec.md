## MODIFIED Requirements

### Requirement: URL state and stored state in a view the browser renders
A view's render SHALL start a URL-state signal from the destination URL's
query by the server's rule (`browser/testdata/query.json`): `$.query(b, key,
type, initial)` the value of the key, the initial where the query holds none
of its form, with the binding `["q", key, initial]`, and `$.queryFlag(b, key)`
whether the query holds the key; a render with no URL reads an empty query.
A key the page reads where the browser does not follow it (a render key,
capability `url-state`) SHALL be declared with a last argument `true`,
`$.query(b, key, type, initial, true)` and `$.queryFlag(b, key, true)`, whose
binding carries `"render"` after the initial value (after `"flag"` for a
flag), as the server's entry does. The view's `reads` SHALL take the URL's
query, without `?`, as their last input (`$q`), and a view navigation's
request SHALL keep the query. Once the view is bound its URL state SHALL be
the page's, so a navigation that changes only it, none of its keys a render
key, fetches nothing and the signal follows the address, and one that changes
a render key renders the view again for the new address. `b.stored(kind, key,
type, initial)`, kind `l` or `t`, SHALL render the initial value as the
server does, then the bind SHALL read storage and render its readers again in
the swap's task, and a change SHALL be written back to storage; a storage
signal given to an island SHALL carry the stored value, and the registry's
signal SHALL be the one the view's markers read.

#### Scenario: The query rule
- **WHEN** each row of `query.json` is rendered with its query
- **THEN** `$.query` and `$.queryFlag` give the row's value, and `$.query` with no URL gives the initial

#### Scenario: A navigation with a query
- **WHEN** a view navigation goes to `/a?page=3&add`, `page` and `add` being no render keys
- **THEN** one `POST` goes to `/a?page=3&add`, the reads get `page=3&add`, the view shows `3` and `true`, and the page's URL state is `add` and `page`; a following navigation to `/a?page=4&add` makes no request and shows `4`

#### Scenario: A render key declared by the view
- **WHEN** a view declares `page` with `$.query(b, "page", "i", 1n, true)` and `sort` with `$.query(b, "sort", "t", "")`, and is rendered for `/a?page=2`, then navigated to `/a?page=3` and to `/a?page=3&sort=new`
- **THEN** the second render is one request to `/a?page=3` whose reads get `page=3` and the view shows `3`; the third makes no request, shows `new` for `sort` and keeps `3` (`browser/test/blockIsland.renderKey.test.mjs`: `a view's render key: a navigation that changes it renders the page again for the new address; a followed key changes alone`)

#### Scenario: A storage signal
- **WHEN** a view with a storage signal whose key holds `"y"` is navigated to
- **THEN** the view's render sees the initial `x`, the swap shows `y`, and a change to `z` is written to storage as `"z"`

#### Scenario: A storage signal as an island's argument
- **WHEN** an island is given the storage signal
- **THEN** its request carries `["0:2","t","y"]` and setting the registry's signal changes the text the view shows
