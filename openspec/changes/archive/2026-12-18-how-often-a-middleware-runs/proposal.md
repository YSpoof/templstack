# Proposal

## Why

One HTTP request may pass several middleware chains (its own, then the chain
of each resource it reads), and no spec said how often a root middleware runs,
what a later run sees of an earlier one, or what the framework's own entries
hand to the application's wrapper. An application that refreshes an access
token in a middleware ran into it: the refresh ran twice with the same expired
cookie and the second, failed run signed the visitor out. Tests of two
applications also proved behaviour no requirement stated.

## What Changes

- The rule is written: a middleware runs once for the request's own chain,
  then once per distinct resource read, per kind of request (a table).
- What a later run sees: one record per HTTP request (`ui.Cookie`,
  `ui.Session` see what an earlier run set; `r.Cookie` stays as it arrived);
  a page chain's context values reach no resource's run.
- `ui.OncePerRequest[T](ctx, key, fn)` keeps a value for the HTTP request,
  across every run of every chain; `fn` runs once; a panic of `fn` keeps
  nothing.
- A wrapper around `Handler()` reaches every function the framework runs: its
  context values, deadline and cancellation, on every path.
- `ui.SnapshotVisitor` in a directory's middleware is safe off a page render.
- A page chain's redirect, a resource's `cx.Redirect` and `cx.Fail` answer a
  view navigation and a page data request; the runtime follows the redirect
  in place, bounded by `maxRedirects`.

## Impact

`ui/once.go` and `internal/render/request.go` (`OncePerRequest`) are new code;
the rest of the change specifies built behaviour proved by new tests
(`ui/middlewareruns_test.go`, `ui/once_test.go`, `ui/tokenrefresh_test.go`,
`ui/wrappercontext_test.go`, `ui/snapshotchain_test.go`,
`ui/viewnavredirect_test.go`, `ui/viewnavresredirect_test.go`,
`browser/test/navigate.viewRedirect.test.mjs`). No generated file changes.
