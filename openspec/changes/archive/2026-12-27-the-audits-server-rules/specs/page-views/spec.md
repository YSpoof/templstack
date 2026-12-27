## MODIFIED Requirements

### Requirement: Where views are served
`view-X.js` in the runtime directory SHALL answer the view's module only in
development mode or with `ui.ServerNavigation(false)`, only for a view of the
request's tree; otherwise it SHALL answer the plain 404 with `Cache-Control:
no-store` and without the server's build, as for any unknown name and as a
guard's `ui.ErrorPage(w, r, 404)` refusal of the module. A method other than
GET and HEAD SHALL get that same 404 before the view is looked up and before
any middleware runs, with no 405 and no `Allow`, in development mode too. A
guarded view SHALL be served through its group's chain, `private, no-cache`,
and what that chain answers itself SHALL NOT be stored (guarded-code, "Code
module served behind its middleware"); with views on, any other SHALL be
public and immutable. Views of two route trees whose texts are equal, so whose
content names are equal, SHALL each be served to their own tree: the module of
that name answers a tree's request with the view that tree serves, never with
another tree's view. Where several views one tree serves share a name, the
tree's handler SHALL serve that module when any of them is an `ssr=false`
page's, whichever the registry lists first.

#### Scenario: Production
- **WHEN** `GET view-X.js` arrives without development mode and with the default
- **THEN** the answer is 404 `no-store`, for `GET` and `HEAD`, and so it is with the default after views were on (`ui` `TestViewServing`, `TestViewServedForNavigation`)

#### Scenario: Development
- **WHEN** `GET view-X.js` of the tree's view arrives in development mode
- **THEN** the answer is 200; a POST is the unknown name's 404 with no `Allow`, and a refusing chain refuses it (`ui` `TestViewServing`, `TestViewBehindMiddleware`)

#### Scenario: Served for navigation
- **WHEN** views are on and `GET view-X.js` arrives in production
- **THEN** a view of no group is answered immutable without its chain, a guarded one through its chain, private and revalidated; a `POST` and a name no view has are the unknown name's 404 (`ui` `TestViewServedForNavigation`)

#### Scenario: Equal text in two trees
- **WHEN** a tree `web` and a tree `lan` each register a view whose text is `<h1>Home</h1>`, so that both views have one module name
- **THEN** that name names two views, and the module is served to `web` as `web`'s view and to `lan` as `lan`'s (`ui` `TestViewSameTextTwoTrees`)

#### Scenario: A refused view looks like an unknown one
- **WHEN** a view's guard refuses its module with `ui.ErrorPage(w, r, 404)`, in production with views on and in development mode, and a view name no view has is requested, with every method
- **THEN** the two answers have the same status, body and headers, and a method other than GET and HEAD gets that 404 also where the guard would hand the request on (`ui` `TestAlikePairsCarryTheBuildHeaderAlike`)

#### Scenario: A guard's own answer
- **WHEN** a view's guard answers itself instead of handing the request on
- **THEN** the answer carries `Cache-Control: no-store` unless the guard set one (`ui` `TestModuleRefusalOfTheChainIsNeverStored`)

#### Scenario: Equal text in one tree
- **WHEN** two pages of one tree have views of equal text and one of them is marked `ssr=false`
- **THEN** the name they share is served as the `ssr=false` page's view (`ui` `TestViewSameTextOneTreeBrowserPage`)
