# Proposal

## Why

A page's view module loads when a navigation to the page first goes through
the server: the next one is the browser's. Two ways to the server's answer
skipped that load: a page fetched ahead (on hover, or on a press) was taken
as it was, and a navigation made before the runtime made its view navigation
(the server's `navigateView.js` still loading, a press or a click at once)
never reached the code that starts the load. Such a visitor got the server's
page on every later navigation to it, for the life of the document.

## What Changes

- A navigation that takes a server answer for a route that has a view starts
  the load of that view's module: a page fetched ahead, and a navigation made
  before the view navigation exists (the load starts when it is made).
- The next navigation to that route is rendered by the browser.
- A module that fails to load is imported once; its route stays the server's.

## Capabilities

### Modified Capabilities

- `client-navigation`: a view's module loads after any server answer.

## Out of scope

Loading the modules of views before any navigation (`ssr=false` boots them
already); a module that loads after the click it should have served.
