## ADDED Requirements

### Requirement: A page answered as a document load sets no cookie of its render
The short answer to a navigation in place that the runtime loads as a document
("A flash survives a navigation shown as a document", capability
`flash-messages`) SHALL carry none of the cookies the page's render set, a
session `ui.StartSession` started included, as the document load renders the
page again: those a middleware set before the page and those of a
`ui.OncePerRequest` function SHALL stay. A render SHALL NOT start a session:
sessions are started by a procedure or a form's function.

#### Scenario: A render's cookie
- **WHEN** a page whose render sets the cookie `seen` is requested as a navigation naming another head digest
- **THEN** the 204 answer carries no `Set-Cookie` (`ui` `TestFlashSurvivesNavigationToAnotherHead`)
