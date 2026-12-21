## ADDED Requirements

### Requirement: A gate tells the form a POST addresses
`ui.FormName(r)` SHALL return the name a `POST` asks for in the `_form` of its
query, the first value, read as the framework reads it, from the method and the
query alone and never from the body, and `""` for any other request: a `GET`,
a `HEAD`, a `POST` without `_form` or with an empty one. A `POST` of a direct
upload's hook (`_upload`) that carries `_form` SHALL get that name; one
without `_form` names no form, the framework answers it before any middleware,
and `FormName` returns `""`. A page data request that is sent with `_form` SHALL
get the name too, though the framework serves it as a data request and runs
no form: a gate then refuses more than it must, never less. A gate that admits
a public page by its path SHALL use it to admit only that page's own forms,
because a form is submitted to any page whose request ran the middleware of the
form's package ("Forms are guarded by their package's middleware"): admitting
a path admits every form its chain covers. The framework does not check that
the page shows the form.

#### Scenario: The name of a POST
- **WHEN** `FormName` is asked about `POST /login?_form=a`, `POST /login?_form=a&_form=b` and `POST /login?_upload=begin&_form=a`
- **THEN** each is `a` (`ui` `TestFormNameOfRequest`)

#### Scenario: Requests that address no form
- **WHEN** `FormName` is asked about `GET` and `HEAD` of `/login?_form=a`, `POST /login`, `POST /login?_form=` and `POST /login?_upload=begin`
- **THEN** each is `""` (`ui` `TestFormNameOfRequest`)

#### Scenario: A page data request without a form name
- **WHEN** `FormName` is asked about a page data request (`POST /login` with the data header set) whose query carries no `_form`
- **THEN** it is `""` (`ui` `TestFormNameOfRequest`)

#### Scenario: The body is not read
- **WHEN** `FormName` is asked about a `POST` whose body holds `_form=body`
- **THEN** the body is unread and `r.Form` unset (`ui` `TestFormNameOfRequest`)

#### Scenario: A gate admits a public page's own form only
- **WHEN** a gate at the root admits `/login` by its path and, for a `POST` there, only the forms its list names (`uiFormNameTest.login`), and `POST /login?_form=uiFormNameTest.close` (a form of the signed-in pages), the upload hook `POST /login?_upload=begin&_form=uiFormNameTest.direct` and `POST /login?_form=uiFormNameTest.login` arrive
- **THEN** the first two answer 403 from the gate, no function runs and no upload begins, and the third answers 303 and its function runs (`ui` `TestFormNameGate`)
