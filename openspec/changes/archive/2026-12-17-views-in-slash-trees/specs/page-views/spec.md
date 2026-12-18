# Spec Delta

## RENAMED Requirements

- FROM: `### Requirement: Explain says a slash tree's pages navigate through the server`
- TO: `### Requirement: Explain says a slash tree's views navigate in the browser`

## MODIFIED Requirements

### Requirement: Views named for navigation
With `ui.ServerNavigation(false)`, `pages.js` SHALL export `views`, the
module of each navigable view by page pattern: reads not null and a 64-bit
`int`. For a tree whose addresses end in a slash it SHALL say so after
`views` with `export const slash = true;`, for the browser to send a
navigation to the address the server answers. With the default it SHALL be
the page list alone.

#### Scenario: The export
- **WHEN** views are on and a tree has a navigable view, one whose reads are null and an unregistered one
- **THEN** `views` names the first alone

#### Scenario: No export
- **WHEN** the switch is the default, or `int` is narrower
- **THEN** `pages.js` is the page list, byte for byte

#### Scenario: A slash tree
- **WHEN** views are on and a tree whose addresses end in a slash has navigable views
- **THEN** `pages.js` names them as for any tree and ends with `export const slash = true;` after `views`, and a tree without the slash form says nothing of it

### Requirement: Explain says a slash tree's views navigate in the browser
For a page with a view in a tree whose addresses end in a slash
(`//templstack:slash`), `templstack generate -explain` SHALL print the
verdict of any page with a view: `SSR+CSR` when its reads are known before
rendering, counting it as a view that navigates in the browser; a page that
stops keeps its stop. It SHALL NOT say that the tree's addresses end in a
slash.

#### Scenario: The pages of a slash tree
- **WHEN** `-explain` and `-explain=all` run over the examples, which hold a slash tree with a page
- **THEN** its pages with a view print `SSR+CSR`, as the pinned goldens have it, and the navigable count of the examples equals their count of pages with a view

## ADDED Requirements

### Requirement: The view navigation in a slash tree
In a tree whose addresses end in a slash, a view navigation and a page data
request SHALL be answered at the page's slash address as in any tree: the
frame document for the view navigation, the page data request's checks for
the other. The same request to the page's address without the final slash
SHALL be answered with the tree's redirect, `308` to the slash address, as a
submission would.

#### Scenario: The slash address
- **WHEN** `POST /posts/2/` is sent as a view navigation with the frame on screen to a slash tree whose page `/posts/{id}` has a named view
- **THEN** the answer is 200 with `X-Templstack-View: 1` and an empty region, and the page data request to `/posts/2/` with no reads is refused with 400

#### Scenario: The other form
- **WHEN** the view navigation, or the page data request, is sent to `/posts/2`
- **THEN** each is answered 308 to `/posts/2/`
