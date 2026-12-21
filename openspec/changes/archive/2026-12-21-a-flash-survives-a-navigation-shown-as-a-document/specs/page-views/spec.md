## ADDED Requirements

### Requirement: A view navigation names the head on screen
The page data request of a view navigation, a prefetch of it included, SHALL
carry `X-Templstack-Head` with the head digest of the page on screen, as the
page's `GET` navigation does, and its answer SHALL be the one `GET` navigation
would get: `204 No Content` with the build and no redirect (capability
`flash-messages`, "A flash survives a navigation shown as a document") when the
page's head differs, and the runtime SHALL then load the destination as a
document. A prefetch given that answer anyway SHALL be dropped as a decline:
the click sends its own request.

#### Scenario: Headers of the data request
- **WHEN** a link to a page with a view is followed in place
- **THEN** the one `POST` carries `X-Templstack-Navigate: 1`, `X-Templstack-Head` with the head digest on screen, the frame, the visitor and the build (`browser/test/navigate.view.test.mjs`: `a view navigation sends one page data request with the reads, the frame, the visitor and the head on screen`)

#### Scenario: Short answer under the History driver
- **WHEN** the data request of a link is answered 204 with this build and no redirect
- **THEN** one `POST` was sent, it carried the head on screen, and the destination loads as a document (`browser/test/navigate.viewDocument.test.mjs`: `history: a view navigation sends the head on screen; answered short, it loads the destination as a document`)

#### Scenario: Short answer under the Navigation API driver
- **WHEN** the data request of a link, after the first navigation to the route has loaded the view's module, is answered the same way
- **THEN** one `POST` was sent, it carried the head on screen, and the destination loads as a document (`browser/test/navigate.viewDocument.test.mjs`: `api: a view navigation sends the head on screen; answered short, it loads the destination as a document`)

#### Scenario: A view prefetch
- **WHEN** a hover prefetch of the data request is answered 204 with no redirect
- **THEN** it carried `X-Templstack-Prefetch: 1` and the head on screen, it is dropped, the click sends a second `POST`, and the page is rendered by the browser with no document load (`browser/test/navigate.viewDocument.test.mjs`: `a view prefetch sends the head too; answered short, it is dropped as declined: the click sends its own request`)
