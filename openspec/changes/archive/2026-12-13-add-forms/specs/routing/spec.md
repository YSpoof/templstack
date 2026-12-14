## MODIFIED Requirements

### Requirement: Generated handler
The generator SHALL write a function `Handler() http.Handler` into the root
package. It SHALL serve every page for `GET` and `HEAD`, and for `POST` when
the query's `_form` names a registered form, behind the cross-origin
protection of protected endpoints. It SHALL answer other methods on a page's
URL, and `POST` without `_form`, with 405, serve the framework's browser
files, and answer any other path with 404. Two pages with the same URL SHALL
be an error at generation.

#### Scenario: Whole application
- **WHEN** a program serves `Handler()`
- **THEN** every page of the tree and the browser runtime are reachable without further setup

#### Scenario: Wrong method
- **WHEN** `POST /about` is requested without `_form` and `/about` is a page
- **THEN** the response is 405

#### Scenario: Wrong method and wrong value type
- **WHEN** `POST /posts/abc` is requested without `_form` and `/posts/{id}` is a page with an `int` parameter
- **THEN** the response is 405

#### Scenario: Form submission on a page URL
- **WHEN** `POST /about?_form=signup` is requested, `/about` is a page and `signup` a registered form
- **THEN** the form's submission is served

#### Scenario: Wrong method on no page
- **WHEN** `POST /nothing-here` is requested and no page has that URL
- **THEN** the response is 404

#### Scenario: Endpoint meeting a page's POST
- **WHEN** a page `/users/{name}` and an endpoint `//templstack:handler POST` at `/{section}/admin` are in one tree
- **THEN** generation fails, naming both, as http.ServeMux could not tell which serves `POST /users/admin`

#### Scenario: Conflict
- **WHEN** `posts.templ` in the root and `posts/index.templ` both hold a page
- **THEN** generation fails and names both files
