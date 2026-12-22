## MODIFIED Requirements

### Requirement: A form with an action is served at its address alone
A submission of a form with an action, and an upload hook of it
("Hook requests are form requests" of `direct-uploads`), SHALL be served at
the path of `path` alone, compared as the escaped path of the request, which
a route tree has made canonical. At any other path, one that names a page
and one that names none, it SHALL answer as a form name nothing declares
answers, with the same status, body and headers but `Date`, before the form's
function and without running it, in place and without JavaScript. The query
of `path` SHALL be kept and not compared. The form's package's middleware
SHALL still have run at `path`: a form of a guarded directory whose action
names a page outside the guard SHALL answer there as an unknown name, and at
a page inside the guard a visitor the guard refuses SHALL get what an
unknown name gets there, one it admits SHALL be served. The page at `path`
SHALL be the page's address exactly as the tree spells it, with its final
slash in a tree whose addresses end in one: an action beside it SHALL answer
as an unknown name, and in development a warning (`ui: the action of a form
is not its page's address as the tree spells it, so its submissions get 404:
write that one`) naming the form, its action and the address SHALL be logged
once per form, where the request is refused or where the tree redirects the
post to its own spelling, and none without development mode. An action whose
path names no page SHALL answer 404, and in development a warning (`ui: the
action of a form names no page, so its submissions get 404: give ui.Action
the address of a page that serves the form`) SHALL be logged once per form,
and none without development mode. Another spelling of the action's path
SHALL get the redirect of the tree to the canonical one, where the post is
served. A form without an action posted at a path that names no page SHALL
answer as an unknown name does.

#### Scenario: Another path answers as an unknown name
- **WHEN** the form declared with `ui.Action("/?save")` is posted, in place and without JavaScript, at `/other`, `/other?save`, `/missing` and `/other/`, and a name nothing declares is posted at the same addresses
- **THEN** each answer is 404 with the status, body and headers but `Date` of the unknown name's, and the function ran no time (`ui` `TestActionOneAddress`)

#### Scenario: The action's query is not compared
- **WHEN** the same form is posted at `/?_form=uiAction.save`, the query `save` left out
- **THEN** it is served and the destination is `/` (`ui` `TestActionOneAddress`)

#### Scenario: The not-found page's form works at the action
- **WHEN** the form of the not-found page is posted in place at `/?save` and at `/missing/path`
- **THEN** the first is served (204) and the second answers 404 (`ui` `TestActionOnTheNotFoundPage`)

#### Scenario: An upload hook
- **WHEN** the `begin` hook of the form declared with `ui.Action("/")` and `ui.Direct` is posted at `/other` and at `/`
- **THEN** at `/other` it answers as an unknown name does, with the same status, body and headers, and at `/` it is not answered 404 (`ui` `TestActionUploadHooks`)

#### Scenario: A guarded form
- **WHEN** a form of a guarded directory is declared with the action `/pub`, a page outside the guard, and posted there, and another with `/hidden/x`, a page inside it, and posted there by a visitor the guard refuses and by one it admits
- **THEN** the first answers as an unknown name; the second answers as an unknown name for the refused visitor and 204 for the admitted one; the function ran only for the admitted one (`ui` `TestActionOfAGuardedForm`)

#### Scenario: Beside the tree's final slash
- **WHEN** the form declared with `ui.Action("/sa")` is posted at `/sa/?_form=...`, the tree's address of its page, and the form declared with `ui.Action("/sb/?x=1")` at `/sb?x=1&_form=...`, twice each, in development and not
- **THEN** each answer equals an unknown name's 404, and in development one warning per form names the form, its declared action and the tree's address, and none is logged otherwise (`ui` `TestActionBesideTheTreesSlash`)

#### Scenario: Where the tree redirects the post
- **WHEN** a post at `/sa?_form=...` passes the checks and the tree redirects it with 308 to `/sa/?_form=...`, in development
- **THEN** the redirect is written and the warning is logged once with the address `/sa/` (`ui` `TestActionSlashRedirectWarns`)

#### Scenario: An action that names no page
- **WHEN** the form declared with `ui.Action("/nowhere")` is posted twice at `/nowhere`, in development, and the form declared with `ui.Action("/?save")` at `/missing`
- **THEN** both answers are 404, one warning names the form `uiAction.nowhere`, and the post at another path than the action's logs none (`ui` `TestActionNamesNoPage`)

#### Scenario: No warning in production
- **WHEN** the same post is made without development mode
- **THEN** the answer is 404 and nothing is logged (`ui` `TestActionNamesNoPageQuietInProduction`)

#### Scenario: Another spelling of the path
- **WHEN** the form declared with `ui.Action("/other")` is posted at `/%6Fther?_form=...` in a tree with the rules of `ui.Rules`
- **THEN** the answer is 307 to `/other?_form=uiAction.other`, where the post is served with 204 (`ui` `TestActionOtherSpelling`)

#### Scenario: A known form at a path that names no page
- **WHEN** a form without an action and a name nothing declares are posted at `/missing`, in place and without JavaScript, in a tree with error pages and in one without
- **THEN** the two answers are alike in status, body and headers but `Date` (`ui` `TestKnownFormAtAPathThatNamesNoPage`)

#### Scenario: A form at the address of a generated tree
- **WHEN** the form declared with the action `/note`, in the generated tree whose addresses end without a slash (`browser/e2e/formslash/plain`), and the one declared with `/note/`, in the tree whose addresses end in one (`slash`), each the action that is the page's address as its tree spells it, are submitted from `/` as a document and in place, and the page is got
- **THEN** the document submission answers 303 to the address and the in-place one 204 with the redirect to the address, the function ran once for each, the page's form renders `action="ADDRESS?_form=NAME"`, and in development no warning is logged (`ui/uitest` `TestFormActionAtTheTreesAddress`)

#### Scenario: A form beside the slash of a generated tree
- **WHEN** the form declared with the action `/note/`, in the tree whose addresses end without a slash, and the one declared with `/note`, in the tree whose addresses end in a slash, are submitted at their actions as a document and in place, and posted at the tree's address with `_form=NAME`, as a document and in place, and a name nothing declares is posted at that address the same way, in production and then in development
- **THEN** the post at the action's path answers 308 with `Location` the tree's address with `?_form=NAME` and the function ran no time; the post at the tree's address answers 404, equal to the unknown name's in status, every header but `Date` and body; in development one warning (`ui: the action of a form is not its page's address as the tree spells it`) names the form, its action and the tree's address, however many posts, and in production none is logged; the page renders the action as declared, with the final slash the tree does not spell (`ui/uitest` `TestFormActionBesideTheTreesSlash`)
