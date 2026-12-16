# Proposal

## Why

An audit of add-browser-calls-two found `e.TargetMatches` always false for a
click inside a custom element's open shadow root, `ui.BackOr` leaving the
site from an entry the application made, and a few throws on unusual pages
(an `<input>` of another namespace, a position that is not finite, a frame
named `navigation`).

## What Changes

- `e.TargetMatches` matches from the event's target as the handler's
  element sees it: a click inside a custom element's shadow root counts as
  a click on the custom element.
- `ui.BackOr` shows the destination from an entry of the application, whose
  earlier entries the runtime cannot know, and goes back in the frame's own
  history where the Navigation API decided.
- `on.NotEditable` sees fields inside open shadow roots only; an `<input>` of
  another namespace is no field.

## Capabilities

### Modified Capabilities

- `client-reactivity`: "Where the event started", "Going back or elsewhere".
- `browser-runtime`: "Typing is left alone".

## Impact

`browser/handlers.js`, `browser/navigateApi.js`, `browser/navigateHistory.js`,
`browser/navigateDocument.js`, `browser/navigateRules.js`, `browser/expr.js`;
docs. No API change.
