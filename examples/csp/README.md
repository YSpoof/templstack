# Content security policy

A policy with a nonce tells the browser to run only scripts that carry this
response's nonce. The framework sends no security headers: the application
does, around the generated handler. With the nonce in the render's context,
`@ui.Scripts()` writes it on the framework's script element.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/csp
```

Try: reload and read the `Content-Security-Policy` header in the network tab:
the nonce is new on every response and is the one on the page's `<script>`
(view the source). The shard loads after the page, so the runtime ran and
fetched under the policy. Add `<script>alert(1)</script>` to `app.templ` and
the console reports it blocked: it carries no nonce.

- `policy.go`: `withPolicy`, the wrapper: a new nonce from `crypto/rand`, the
  header, and `templ.WithNonce` on the request's context; `app` is the
  generated `Handler()` behind it, which `main.go` serves.
- `app.templ`: the page, with a deferred shard; the default document around
  it writes `@ui.Scripts()`.
- `greeting.go`: the shard.
- `csp_test.go`: the nonce in the header and on the script, new for each
  request, what the policy allows and forbids, the header on the shard's
  answer and on the browser files too.
- `csp_e2e_test.go` (build tag `e2e`, run by `scripts/e2e.sh`): headless
  Chrome enforces the policy; the runtime started and the shard arrived, its
  HTML through the runtime's Trusted Types policy. No test script runs in the
  page.

No nonce is needed either: `script-src 'self'` is tested too, with the policy
in `docs/security.md` (`browser/e2e/csp_e2e_test.go`).

A page that uses `rx.Style` or daisyUI's `radial-progress` writes `style`
attributes, which need `style-src-attr 'unsafe-inline'`. The policy requires
Trusted Types (`require-trusted-types-for 'script'`) and allows the runtime's
one policy (`trusted-types templstack`), through which the HTML of shards and
of navigation in place passes; a script of your own that writes HTML needs a
policy of its own, named in `trusted-types` too. Read `docs/security.md` (What
is not there). After editing, regenerate:
`go run ./cmd/templstack generate examples/csp`.
