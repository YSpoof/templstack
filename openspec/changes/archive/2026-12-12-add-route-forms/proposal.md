# Proposal

## Why

The route tree covers pages, layouts, `string` and `int` parameters and one
not-found page. A comparison with SvelteKit, Next.js, Astro, React Router and
Nuxt showed what real applications need beyond that: one error page for
missing paths and failed renders, rest and optional parameters, parameters of
the application's own types, groups that share a layout without a URL
segment, pages outside the layouts, and plain HTTP endpoints in the same
tree. The user chose to add these and keep the routing model.

## What Changes

- Error page: `//templstack:error` above `templ Oops(status int)` renders for a
  path that names no page (404) and for a page whose render fails (500); the
  nearest one going up the tree, inside the layouts of its directory and
  above. **BREAKING**: `//templstack:notfound` is removed; generation names the new
  directive.
- Rest parameter: a last parameter of type `[]string`, zero or more segments.
- Optional parameter: a last parameter of pointer type.
- Typed parameters: any named type whose pointer implements
  `encoding.TextUnmarshaler`.
- Groups: `//templstack:group` on a directory's package adds no URL segment.
- Breaking out of layouts: `//templstack:page root`, `//templstack:page bare`, and the
  same words on `//templstack:layout`.
- Endpoints: `//templstack:handler` above `func Name(w http.ResponseWriter, r
  *http.Request, params...)`, with URL and parameters like a page's, no
  layouts, and an optional method list.
- Page list: optional parameters register both paths, a rest parameter
  registers `/files/{...}`; the browser's matcher follows.

Not in this change: a command that prints the route table; falling through
to other routes when a typed parameter does not parse.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `routing` (introduced by the unarchived change `add-routing`): the error
  page replaces the not-found page; new parameter forms, groups, layout
  escapes, endpoints and page-list patterns.
- `client-navigation` (introduced by the unarchived change `add-navigation`):
  the matcher reads the new patterns.

## Impact

- Code: `internal/routes` (discovery, checks, emission), `ui` (the error page
  around a failed render), `browser/navigatePage.js` (matcher), the example,
  `docs/routing.md`.
- Public API: directives `//templstack:error`, `//templstack:group`, `//templstack:handler`,
  the words `root` and `bare` on `//templstack:page` and `//templstack:layout`;
  `//templstack:notfound` removed.
- Archive order: after `add-routing` and `add-navigation`.
