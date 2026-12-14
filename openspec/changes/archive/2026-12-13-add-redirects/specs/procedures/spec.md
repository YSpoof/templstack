## ADDED Requirements

### Requirement: Procedure redirects
`cx.Redirect(to)` inside a procedure SHALL make the call answer 204 with
`X-Templstack-Redirect` holding the destination, `Cache-Control: no-store` and
no body. The procedure SHALL still return its value, which SHALL be ignored.
A second call of `cx.Redirect` SHALL replace the first. A destination the
destination rule refuses SHALL give a 500 without detail, logged. A procedure
that panics after calling `cx.Redirect` SHALL still give a 500.

#### Scenario: Sign-in procedure
- **WHEN** a procedure checks a password and calls `cx.Redirect("/account")`
- **THEN** the response is a 204 with `X-Templstack-Redirect: /account`, `Cache-Control: no-store` and no body

#### Scenario: Return value ignored
- **WHEN** a procedure calls `cx.Redirect("/a")` and returns `7`
- **THEN** the response holds no result

#### Scenario: Refused destination
- **WHEN** a procedure calls `cx.Redirect("//evil.example")`
- **THEN** the response is a 500 without the destination in its body and the log names it

#### Scenario: Panic after redirect
- **WHEN** a procedure calls `cx.Redirect("/a")` and then panics
- **THEN** the response is a 500

### Requirement: Redirected calls in the browser
A call whose answer carries `X-Templstack-Redirect` SHALL reject with an error
named `redirected`. That error SHALL stop the handler at the call, as any
rejection does, and SHALL NOT be reported in the console or set `Failed()`.
`Pending()` SHALL stay `true` until the destination is shown or the document
load starts. A destination the browser's check refuses SHALL end the call
without navigation, with one console error, and `Pending()` SHALL then be
`false`.

#### Scenario: Handler stops
- **WHEN** a handler runs `signIn.Call(u.Get(), p.Get()); done.Set(true)` and the procedure redirects
- **THEN** `done` is not set and nothing is logged

#### Scenario: Pending until the page changes
- **WHEN** a procedure call answers with a redirect to a page that takes a moment to fetch
- **THEN** `signIn.Pending()` is `true` until the destination is shown

#### Scenario: Failure state untouched
- **WHEN** a call redirects
- **THEN** `signIn.Failed()` is unchanged

#### Scenario: Refused destination in the browser
- **WHEN** a call answers with `X-Templstack-Redirect: javascript:alert(1)`
- **THEN** nothing navigates, one console error is logged, and `Pending()` is `false`

### Requirement: Call redirects are trusted without the build header
The redirect answer of the framework's own call endpoint, reached by a
request that carries `X-Templstack-Request`, SHALL be followed without
`X-Templstack-Page`; the destination's form SHALL still be checked again. The
destination SHALL be handled by the one function of every navigation, with
a new history entry.

#### Scenario: No build header needed
- **WHEN** a call answers 204 with `X-Templstack-Redirect: /account` and no `X-Templstack-Page`
- **THEN** the browser goes to `/account`

## MODIFIED Requirements

### Requirement: Failures
When the request fails, the server function panics, or the server rejects the
request, the handler SHALL stop at the call, the failure SHALL be reported in
the browser's console, and the rest of the page SHALL keep working. The
response SHALL NOT reveal the panic's message. A call that redirected is not
a failure: it stops the handler with the rejection `redirected`, which SHALL
NOT be reported in the console and SHALL NOT change `Failed()`.

#### Scenario: Panic on the server
- **WHEN** a procedure panics
- **THEN** the response has status 500 without the panic text, the statements after the call do not run, and other handlers still work

#### Scenario: Redirect is not a failure
- **WHEN** a procedure calls `cx.Redirect("/account")`
- **THEN** the statements after the call do not run and nothing is reported in the console
