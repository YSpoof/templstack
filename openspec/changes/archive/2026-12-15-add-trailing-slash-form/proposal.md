# Proposal

## Why

An application cannot choose whether its page addresses end in `/`: `/about`
answers and `/about/` is a 404 with the error page, with no redirect between
the two forms. Next.js and SvelteKit both offer a `trailingSlash` setting that
picks one form and answers the other with a 308 to it; sites that move from
such a framework, or whose URLs end in `/` by convention, need the same.

## What Changes

- New directive `//templstack:slash`, with no words, above the package clause
  of a file in a route tree's root package: the tree's page addresses end in
  `/`. Anywhere else, with words, or twice in one tree it is an error at
  generation. Without it a tree keeps addresses without a trailing slash.
- A route is file-like when the last segment of its address is a literal that
  holds a `.` (`robots.txt.go`, `feed.xml.templ`); it keeps its exact address
  in both modes.
- The generated handler gets a form step after the canonical-spelling step:
  the other form of a page's address answers 308 to the chosen form, keeping
  the method, body and query (**BREAKING** for default trees: `/about/` was a
  404 with the error page, it is now a 308 to `/about`). A wrong spelling and
  a wrong form give one redirect, 307, to the final address. The runtime's
  navigation in place gets the framework's redirect answer instead.
- In slash mode an endpoint that is not file-like answers both `/api/x` and
  `/api/x/` without a redirect; rest values never hold the final slash;
  middleware, the form action, pages and endpoints see the address as sent.
- Typed links of a slash-mode tree end in `/` for every route that is not
  file-like; `/` stays `/`.
- `Serves` is true for both forms of a page.
- Browser: the page matcher drops one trailing slash before matching, and
  current marks treat `/posts` and `/posts/` alike, in both modes.
- New example `examples/slash`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `routing`: the address form directive, the form step of the generated
  handler, endpoints and file-like routes in slash mode, rest values, typed
  links and `Serves` in slash mode.
- `client-navigation`: the page matcher and current marks ignore one
  trailing slash.

## Impact

- `internal/routes`: discovery of the directive, the generated handler (every
  generated `routes_templstack.go` changes), typed links.
- `ui/gen`, `ui/internal/link`, new `ui/slash.go`: the redirect answer the
  generated handler calls.
- `browser/navigateRules.js`, `browser/current.js` and their shared tables.
- Docs: `docs/routing.md`, `docs/navigation.md`; reference and example index
  lines through the integrator.
