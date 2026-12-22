## ADDED Requirements

### Requirement: The runtime posts a form to its action
The runtime SHALL post a form whose marker has an action (a form declared
with `ui.Action`, requirement "The marker and the descriptor carry the
action" of `forms`) in place to that action with `_form` and, for an
instance, `_key` appended as the server writes them, resolved against the
document, from every page: its upload hooks go there too, and not to the
document's URL. A 422's errors SHALL show in the form on screen, and a stay
SHALL navigate nowhere. A marker whose action is not an action of the page's
origin SHALL be refused as a malformed marker: the form is not bound and
nothing is posted. Where the page's table describes the form, the marker's
action, or its lack of one, SHALL equal the descriptor's, else the binding is
skipped as a malformed marker is, with a console error; without a descriptor
(a page without a view) the marker decides.

#### Scenario: From any page
- **WHEN** a form with the marker `["add",0,"",[],[],[],[],0,"/?save"]` is submitted at `http://localhost/items?x=1#top` and at `http://localhost/missing/path`, answered with 422 holding `{"errors":{"Email":"is taken"}}`, submitted again and answered with a stay
- **THEN** both submissions are posted to `http://localhost/?save&_form=add`, the 422 sets the error `is taken` on `Email` and clears `Name`'s, and the stay navigates nowhere and fails nothing (`browser` `form.stay.test.mjs`: `a form with an action posts there from any page, shows its errors and stays`)

#### Scenario: An instance and a forged action
- **WHEN** a form with the marker `["add",0,"k 1",[],[],[],[],0,"/"]` is submitted, and one with the marker `["add",0,"",[],[],[],[],0,"//evil.test/"]`
- **THEN** the first posts to `http://localhost/?_form=add&_key=k+1` and the second is not bound, so nothing is posted (`browser` `form.stay.test.mjs`: `an instance's action carries its key; a forged action binds nothing`)

#### Scenario: The hooks go to the action
- **WHEN** a form with the marker `["post",0,"",["Cover","Files"],[],[],[],0,"/"]` uploads its files
- **THEN** its `begin` and `complete` hooks and its submission are posted to `http://localhost/?_form=post&_upload=begin`, `...&_upload=complete` and `http://localhost/?_form=post` (`browser` `form.direct.test.mjs`: `the hooks and the submission of a form with an action go to the action`)

#### Scenario: A marker that is not its descriptor's
- **WHEN** a page whose table describes `fa.equal` with the action `/`, `fa.other` with `/`, `fa.added` with none and `fa.dropped` with `/` holds forms with the marker actions `/`, `/evil`, `/evil` and none, and a form with the marker action `/x` that the table does not describe, each submitted in place at `http://localhost/items`
- **THEN** the first posts to `http://localhost/?_form=fa.equal`, the next three are skipped with a console error and post nothing, and the last posts to `http://localhost/x?_form=fa.none` (`browser` `formAction.test.mjs`: `a marker's action must be its descriptor's`)
