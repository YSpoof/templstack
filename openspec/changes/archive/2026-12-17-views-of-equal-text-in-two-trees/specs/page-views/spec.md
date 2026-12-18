## MODIFIED Requirements

### Requirement: Where views are served
`view-X.js` in the runtime directory SHALL answer the view's module only in
development mode or with `ui.ServerNavigation(false)`, only for a view of
the request's tree; otherwise it SHALL answer 404 `no-store`. A guarded view
SHALL be served through its group's chain, `private, no-cache`; with views
on, any other SHALL be public and immutable. Views of two route trees whose
texts are equal, so whose content names are equal, SHALL each be served to
their own tree: the module of that name answers a tree's request with the view
that tree serves, never with another tree's view.

#### Scenario: Production
- **WHEN** `GET view-X.js` arrives without development mode and with the default
- **THEN** the answer is 404 `no-store`

#### Scenario: Development
- **WHEN** `GET view-X.js` of the tree's view arrives in development mode
- **THEN** the answer is 200; a POST is 405, and a refusing chain refuses it

#### Scenario: Served for navigation
- **WHEN** views are on and `GET view-X.js` arrives in production
- **THEN** a view of no group is answered immutable without its chain, a guarded one through its chain, private and revalidated

#### Scenario: Equal text in two trees
- **WHEN** a tree `web` and a tree `lan` each register a view whose text is `<h1>Home</h1>`, so that both views have one module name
- **THEN** that name names two views, and the module is served to `web` as `web`'s view and to `lan` as `lan`'s (`ui` `TestViewSameTextTwoTrees`)
