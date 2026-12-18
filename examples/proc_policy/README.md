# Procedure policies

A call made while another call of the same procedure is under way is sent at
once, unless the procedure says otherwise: a policy, the last argument where it
is declared. The page has one procedure for each: a like that counts every
click, a payment that is not made twice, a search where the latest query wins,
and edits saved in the order they were made.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/proc_policy
```

Try: click `Like` three times quickly (three likes, whatever order the answers
come in); click `Pay` twice quickly (one payment, the second click is not
sent); type `a`, then `ab` quickly (only `AB` shows; the `a` call is aborted);
click `Save an edit` five times quickly (`1 2 3 4 5`, in order). The network
tab shows what is sent: the dropped click makes no request, the replaced search
shows as cancelled.

- `policies.go`: the four procedures, `ui.NewProc0` and `ui.NewProc1` with
  `ui.Overlap`, `ui.Drop`, `ui.Latest` and `ui.Queue` as the last argument.
  `search` waits on `cx`, so a call that was aborted stops.
- `app.templ`: the page, which the default document wraps; the handlers call the
  procedures, `pay.Pending()` shows `paying…`.
- `proc_policy_test.go`: the policy of each procedure in the page's payload, and
  the server answering every call it receives: the policy is the browser's.

Read `docs/server.md` (Calls that overlap). After editing, regenerate:
`go run ./cmd/templstack generate examples/proc_policy`.
