## ADDED Requirements

### Requirement: A form's action follows the address shown
Once a page is bound, after a swap of the page region alone or of the body,
after a change of URL state that rewrites the address without showing a page,
and once the address of a redirect replaces the one asked for, the runtime
SHALL write the `action` of each form of the document that has the framework's
marker and no `ui.Action`, in the layouts and in the page region alike, as the
server writes it for the address now shown, so that a submit the browser makes
itself posts to that address. The forms in elements kept across the
navigation, one that waited for a Component island's content included, in
`<template>` content and in open shadow trees SHALL be written too; those in a
closed shadow tree cannot be reached. It SHALL write only over an `action` the
server wrote, for the address shown before or now, behind a stripped path
prefix, or in a shard (`?_form=NAME`), or the runtime itself wrote last. The
first time it meets a form, an `action` SHALL count as the server's when its
path is the address's, or that path without a prefix, and its query ends with
the form's own `_form=NAME` (and `&_key=KEY`), whatever the query holds before.
Any other `action` is a script's and SHALL stay until a render writes the form
again; a form without one, a form with `ui.Action` and a form
without the framework's marker SHALL be left as they are.

#### Scenario: A region swap
- **WHEN** a layout holds a form, an instance of it, a form with `ui.Action` and a hand-written form, and a navigation from `/a` to `/b`, then to `/b?x=%22&_form=old&&y=1`, replaces the page region alone
- **THEN** the layout's nodes stay; the form's and the instance's actions are those of `/b`, then of `/b?x=%22&y=1`, each ending with its own `_form` (and `_key`); the other two forms are unchanged (`browser/test/navigate.formAction.test.mjs`: `a region swap writes the kept forms' actions for the address shown`)

#### Scenario: A link that changes URL state alone
- **WHEN** a link changes only a key of URL state the page follows
- **THEN** nothing is fetched and the actions of the layouts' and the region's forms are those of the new address (`browser/test/navigate.formAction.test.mjs`: `a change of URL state alone writes the actions of the layouts' and the region's forms`)

#### Scenario: A write of URL state
- **WHEN** a signal of URL state is written to the address, with the navigation installed or before
- **THEN** the actions are those of the new address (`browser/test/navigate.formAction.test.mjs`: `a write of URL state to the address writes the actions`, `a write of URL state before the navigation is installed writes the actions`)

#### Scenario: Actions left alone
- **WHEN** the address goes from `/a?q=1` to `/b?q=2#top` with forms whose action is `/a?q=1&_form=app.out`, `?_form=app.out`, `/elsewhere` or another form's name, forms with a malformed or empty marker, and a marked form without an `action`
- **THEN** the first two get `/b?q=2&_form=app.out` and the others are unchanged (`browser/test/navigate.formAction.test.mjs`: `an action the server did not write is left alone`)

#### Scenario: An action a script wrote
- **WHEN** a script sets the `action` of a layout's form to `/other?_form=app.out`, or to the address the visitor goes to next, before or after the runtime wrote it, and region swaps and a change of URL state follow
- **THEN** each keeps the script's value, and a form no script touched is written each time (`browser/test/navigate.formActionKept.test.mjs`: `an action a script wrote stays, with the form's own _form too; the runtime's own is written again`)

#### Scenario: A script cleaned the address before the page was bound
- **WHEN** the server wrote `/a?utm=1&_form=app.out` into a layout's form, a script replaced the address by `/a` before the runtime bound the page, another form's `action` was then `/other?utm=1&_form=app.out`, and a navigation to `/b` replaces the page region alone
- **THEN** the first form gets `/b?_form=app.out` and the other is unchanged; an `action` a script writes to the first form afterwards, with the page's path and the form's own `_form`, stays (`browser/test/navigate.formActionKept.test.mjs`: `the server's action stays the server's when a script cleaned the address before the page was bound; one to another path is the script's`)

#### Scenario: A stripped path prefix
- **WHEN** a page at `/app/a` holds a form whose `action` the server wrote for `/a` and one whose `action` names `/x`, and the address becomes `/app/a?tab=z`
- **THEN** the first gets `/app/a?tab=z&_form=app.out` and the second is unchanged (`browser/test/navigate.formActionKept.test.mjs`: `the server's action under a path prefix the address has is the server's`)

#### Scenario: A form in a kept element
- **WHEN** an element with `Keep()` that holds a form is carried across a swap of the body, or waits out of the document for a Component island whose first answer takes it
- **THEN** the form's `action` is the one of the page on screen (`browser/test/navigate.formActionKept.test.mjs`: `a form in an element kept across a swap of the body gets the new page's address`, `a form in a kept element that waits for a Component island gets the page's address`; `browser/e2e` `TestKeepAcrossNavigationInTheBrowser`)

#### Scenario: Templates and shadow trees
- **WHEN** a layout holds forms in a `<template>`, in one nested in it, in an open shadow tree, in one nested in it, in a `<template>` of a shadow tree and in a closed shadow tree, and the address changes by a region swap and by URL state
- **THEN** all but the closed tree's get the address shown (`browser/test/navigate.formActionKept.test.mjs`: `the forms in templates and in open shadow trees follow the address, nested ones too; a closed tree is not reached`)

#### Scenario: A redirect
- **WHEN** `/r?tab=z` answers a redirect to `/b?tab=z` and a layout's block that shows the URL state `tab` writes its form again meanwhile, under the History driver and the Navigation API driver, with and without precommit handlers
- **THEN** the form's `action` is `/b?tab=z&_form=app.out` (`browser/test/navigate.formActionKept.test.mjs`: `a form a layout's block writes during a redirect gets the redirect's address`)

#### Scenario: The browser's own submit
- **WHEN** in headless Chrome, after navigations that kept the layout and a write of URL state, the visitor presses a button of a layout's form that has `formtarget`, by the server's render and by the page's view, under each driver
- **THEN** the actions on screen were those the server renders for the address shown, and the form's function runs at that address with `_form` added (`internal/browsercases` `TestLayoutFormFollowsTheAddress`: `apiServer`, `apiView`, `historyServer`, `historyView`)
