# Proposal

## Why

- A middleware that refreshes an expired access token inside
  `ui.OncePerRequest` (the provider revokes the used refresh token) set the new
  cookies, and a page render that failed afterwards answered 500 without them:
  the visitor was signed out at the next request. The documentation said such
  cookies stay with the kept value; the code dropped them on any 5xx answer.
- A call of `ui.OncePerRequest` from inside its own `fn` for the same key
  waited for itself: the request hung for ever, with no message.

## What Changes

- An answer with a 5xx status carries the cookies a kept `fn` of
  `ui.OncePerRequest` set, on every path that writes cookies, with the deletion
  of the session's cookie; every other cookie is still dropped.
- A call for a key from inside that key's own `fn`, directly or through the
  `fn` of another key, panics with a message naming the key; calls for one key
  from two goroutines of a request still wait for each other.

## Impact

A 5xx answer may now carry `Set-Cookie`, only with cookies a kept function set.
An application whose `fn` called `OncePerRequest` for its own key hung; it now
panics.
