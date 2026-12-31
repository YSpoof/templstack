## Why

After a sign-in by a plain form the first page finds the mark of the session
change, tells the other tabs and then knew no tag. The next page another tab
opened for the same session was news to it, though nothing had changed. After
a server restart that tab, told `gone refresh`, then only marked itself instead
of leading to the login. The page that finds the mark is mostly the one the
change led to, whose own tag is the fresh one.

## What Changes

- A document that starts and finds the mark still sends one message with the
  tag null, and now keeps the tag of the visitor its page names.
- The page may be older than the change, and a change may keep the session's id:
  the first equal tag it hears makes it ask its live parts again, once, without
  counting as news for the refresh of a page whose session is gone.
- One whose page names no visitor, or that a shared cache may keep, still knows
  no tag: two such pages could not tell an old session from a new one.
- Nothing changes for a change an answer's header tells of, nor for a page shown
  again from the back-forward cache: the tab knows no tag then.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `live-shards`: MODIFIED "What a tab does with another tab's news", "A page
  that finds the mark tells the other tabs".

## Impact

`browser/sessionNews.js`, `docs/ownsessions.md`. No API changes.
