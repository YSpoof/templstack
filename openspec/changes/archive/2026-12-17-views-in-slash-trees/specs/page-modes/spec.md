# Spec Delta

## MODIFIED Requirements

### Requirement: CheckModes at start-up
The route handler SHALL call `CheckModes` once at start-up, after every
package registered its views, when its tree has an `ssr=false` page. It SHALL
panic, naming the route and the tree, with `ui: route PATTERN of tree PATH is
ssr=false, but WHY: nothing would fill its page region`, WHY being `it has no
registered view`, `its view navigates through the server: its reads are not
known before it renders`, or `int is narrower than 64 bits here, so the
browser cannot read its parameters`. A `csr=false` route needs none. A tree
whose addresses end in a slash SHALL NOT be a reason. Registering a tree
SHALL panic for a mode that is neither `csr=false` nor `ssr=false`, and for a
mode of a route that is no page of the tree.

#### Scenario: Pages the browser can render
- **WHEN** `CheckModes` runs over a tree with an `ssr=false` page that has a view, and one with a `csr=false` page that has none
- **THEN** it does not panic

#### Scenario: No view
- **WHEN** the `ssr=false` page's view is not registered
- **THEN** it panics naming `route /tool`, the tree, `ssr=false` and `no registered view`

#### Scenario: A view that navigates through the server
- **WHEN** the view's reads are not known before rendering
- **THEN** it panics naming `route /tool` and `navigates through the server`

#### Scenario: A slash tree
- **WHEN** the tree's addresses end in a slash and its `ssr=false` page has a view that navigates
- **THEN** it does not panic

#### Scenario: A mode that is none, a route that is no page
- **WHEN** a tree is registered with the mode `ssr=true`, or with a mode for a route that is no page
- **THEN** registration panics naming the mode and the route

## ADDED Requirements

### Requirement: An ssr=false page in a slash tree
An `ssr=false` page MAY be in a tree whose addresses end in a slash. With the
default `ui.ServerNavigation(true)`, `pages.js` of such a tree SHALL name the
views of its `ssr=false` pages, say that its addresses end in a slash and
list the pages in `csr`.

#### Scenario: The list
- **WHEN** a slash tree has the pages `/a` and `/tool`, the second marked `ssr=false`, and views are off
- **THEN** `pages.js` is the page list, `export const views` naming `/tool` alone, `export const slash = true;` and `export const csr = ["/tool"];`, in that order
