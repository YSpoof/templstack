## ADDED Requirements

### Requirement: A form post's failure is plain
A failure answered to a form post, a document's or the runtime's, and to any
request other than a `GET`, `HEAD` or view navigation SHALL be the plain answer
of its status with `Cache-Control: no-store`, never the error page, decided by
the same function as for a path that names no page ("An error answer follows
Accept" of `routing`). A form post to a page whose function ends in `NoPage` or
`ui.Fail(404)`, or that its guard refuses with `ui.ErrorPage(w, r, 404)`, SHALL
answer as a post to a path that names no page: the plain `404 page not found`,
alike in status, body and every header but `Date`. The runtime reports a
failed submission with the answer's status.

#### Scenario: A post to a page that names nothing
- **WHEN** a placed form is posted as a document and in place to `/hidden/nothing`, to a page its guard refuses with `ui.ErrorPage(404)`, to a page whose function ends in `NoPage` and to one that ends in `Fail(404)`, in a tree with an error page
- **THEN** the first answer is the plain `404 page not found\n` with `Cache-Control: no-store`, and the other three equal it in status, body and every header but `Date` (`ui` `TestFormPostToNoPageAnswersAsUnknown`)
