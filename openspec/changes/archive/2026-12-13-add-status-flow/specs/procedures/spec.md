## ADDED Requirements

### Requirement: Procedure failures chosen by the application
`cx.Fail(status)` inside a procedure SHALL make the call answer with that
status, `Cache-Control: no-store`, and as body only the status text as Go's
`http.StatusText` gives it, or the number when there is none, as
`http.Error` writes it (`text/plain`, one line). The procedure
SHALL still return its value, which SHALL be ignored. A later `cx.Fail` SHALL
replace an earlier one, a `cx.Redirect` SHALL win over it, and a panic SHALL
still give a 500. A chosen status SHALL NOT be logged.

#### Scenario: Refused request
- **WHEN** a procedure finds that the visitor may not delete a post and calls `cx.Fail(403)`
- **THEN** the response has status 403, `Cache-Control: no-store` and the body `Forbidden`

#### Scenario: Value ignored
- **WHEN** a procedure calls `cx.Fail(409)` and returns `"saved"`
- **THEN** the response does not contain `saved`

#### Scenario: Redirect wins
- **WHEN** a procedure calls `cx.Fail(401)` and then `cx.Redirect("/login")`
- **THEN** the response is the redirect answer to `/login`

#### Scenario: Panic after failure
- **WHEN** a procedure calls `cx.Fail(403)` and then panics
- **THEN** the response has status 500

### Requirement: Chosen failures in the browser
A call answered with a status chosen by `cx.Fail` SHALL fail in the browser as
any call answered with an error status: the handler SHALL stop at the call,
the failure SHALL be reported in the console, `p.Failed()` SHALL be
`status N`, and no text of the server's choosing SHALL reach `Failed()`.

#### Scenario: Forbidden call
- **WHEN** a handler runs `remove.Call(id); done.Set(true)` and the procedure calls `cx.Fail(403)`
- **THEN** `done` is not set, `remove.Pending()` is `false` and `remove.Failed()` is `status 403`
