# Proposal

## Why

A tree whose addresses end in a slash (`//templstack:slash`) was left out of
the navigations the browser renders: `pages.js` named none of its views, the
browser could not tell the address the server answers, and an `ssr=false`
page in such a tree was refused at start-up. Its pages navigated through the
server, and its link without the final slash cost a redirect on top.

## What Changes

- `pages.js` names the views of a slash tree as of any tree, and says the
  tree is one after `views`: `export const slash = true;`.
- The browser sends a view navigation of a slash tree to the page's address
  with its final slash, which the address bar and the history keep. A link
  written without it is sent to the slash address at once, in one request;
  outside a slash tree a link's final slash is dropped the same way. The
  server's redirect of a request to the other form is unchanged.
- A page whose last segment is a name with a dot (`/feed.xml`) in a slash
  tree goes through the server: the browser cannot tell its form.
- The path parameters the browser reads at the slash form equal the server's:
  one table, `browser/testdata/slashpaths.json`, read in Node and in Go.
- An `ssr=false` page may be in a slash tree: `CheckModes` no longer panics
  for it.
- `templstack generate -explain` no longer says a slash tree's views navigate
  through the server.
- Prefetch on press treats a slash route with a view as any route with a view.

## Capabilities

### New Capabilities

### Modified Capabilities

- `page-views`: views named for a slash tree, the verdict, the view
  navigation at the slash form.
- `page-modes`: `CheckModes` and `ssr=false` in a slash tree.
- `client-navigation`: view navigations in a slash tree, the address of a
  view navigation, presses.
- `routing`: the browser and the server agree on a slash tree's addresses.

## Impact

`ui/view.go`, `ui/pagemode.go`, `ui/viewnav.go`, `browser/navigateView.js`,
`browser/navigatePage.js`, `browser/testdata/slashpaths.json`,
`cmd/templstack/run.go`, `examples/slash`; `docs/pageviews.md`,
`docs/reference.md`.
