## MODIFIED Requirements

### Requirement: Breaking out of layouts
`//templstack:page root` SHALL render the page inside the root layout only, and
`//templstack:page bare` inside no application layout, in the framework's
default document (`page-rendering`). The same words on `//templstack:layout`
SHALL apply to every page below that layout: `root` places the layout directly
inside the root layout, `bare` makes it the outermost one. A tree without a
root layout, a route with no layout and an error page without layouts SHALL
render in the default document, every one of them a page with a page region
(`Page.Region`) and, when views are on, a view listed in `TreeSpec.Views`. A
support package of its own SHALL provide `Document(children C) C` beside
`Wrap` and `PageRegion`.

#### Scenario: Bare page
- **WHEN** `print.templ` in `posts` marks its page `//templstack:page bare`
- **THEN** `GET /posts/print` renders the page with no application layout, in the default document, and the generated handler writes `Document(PageRegion(Print()))`

#### Scenario: Root only
- **WHEN** a page in `posts` is marked `//templstack:page root`
- **THEN** it is rendered inside the root layout and not inside the `posts` layout

#### Scenario: Bare layout
- **WHEN** the layout of `admin` is marked `//templstack:layout bare`
- **THEN** the pages below `admin` are rendered inside that layout only

#### Scenario: A tree without a root layout
- **WHEN** a tree has no root layout
- **THEN** each page and the error page are written `Document(PageRegion(...))`, every page has a region and the bare page is in `TreeSpec.Views`

#### Scenario: Error page without layouts
- **WHEN** a tree has an error page and no layout
- **THEN** the handler writes `Document(PageRegion(Oops(status)))` for it
