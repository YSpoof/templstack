# Proposal

## Why

A prefetch asked for a link as written, and a click asked for the address
the server answers. A link in the other form of its page's address (`/y` in a
tree whose addresses end in a slash, `/x/` in another) cost two requests: the
hover's, answered with a redirect, and the click's own. The test helpers
`HasView` and `RendersInBrowser` asked the first registered tree that had a
pattern, so with two trees that both have `/` one tree's client got the other
tree's answer.

## What Changes

- The browser forms a prefetch's address as a view navigation forms its own
  (`address` of `navigateView.js`): the link is fetched, and its answer kept,
  at the address the server answers without a redirect; the click asks for the
  same address and takes that answer. This holds for a route with a view, for
  one without a view, and outside a slash tree. A redirect the server answers
  a prefetch with is still followed by the click.
- `Client.HasView` and `Client.RendersInBrowser` answer for the route tree
  the client's handler hands the page's address to, found by a probe request
  that the tree's handler ends before its middleware runs. They fail the test
  when that tree has no page of the pattern; they also fail it when several
  trees have the page and the handler reaches none, a case with no test.

## Capabilities

### Modified Capabilities

- `client-navigation`: the address a prefetch asks for (the sentence on presses of `views-in-slash-trees` stays as that change writes it).
- `test-helpers`: the tree `HasView` and `RendersInBrowser` answer for.

## Out of scope

Prefetch of a link whose page the browser cannot tell the address of (a
file-like page of a slash tree), which stays as written.
