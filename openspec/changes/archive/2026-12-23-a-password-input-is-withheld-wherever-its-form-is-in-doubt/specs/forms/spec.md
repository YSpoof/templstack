## MODIFIED Requirements

### Requirement: Showing the form again
`ui.Again(in)` returned by a form's function, alone or joined with
`ui.Invalid` errors, SHALL be a failure that shows the input `in` with the
joined errors, none when alone. A runtime submission SHALL get the 422 of
those errors, `{}` when none, logged in development as a warning naming the
form when none, once per form in a process; production logs nothing. Of several `Again` the first SHALL win. A
`cx.Redirect` SHALL win over it; a `cx.Stay` SHALL NOT change it. Where the
failure travels to the browser (member `o`, of the page's table or of the
answer in place), the input `in` SHALL travel whole, also a field no control
shows, but for sensitive fields, password inputs, stored file fields and file
fields: what the function puts in it is shown to the submitter. In place,
only what the browser renders from `f.Values` and `f.Field` shows that input,
and the warning of an `Again` alone SHALL say so.

#### Scenario: Row added without JavaScript
- **WHEN** the visitor, JavaScript off, submits two rows with the button `<button name="Add" value="true" formnovalidate>` and the function returns `ui.Again(in)` with an empty row appended
- **THEN** the page comes back with 422, three rows, the two rows' text, and no error

#### Scenario: Again with the runtime
- **WHEN** the function returns `ui.Again(in)` alone for a runtime submission that asks for no values, in development
- **THEN** the answer is 422 with body `{"errors":{}}`, a warning naming the form is logged, the form's errors are cleared, and the controls keep their values

#### Scenario: Again with the runtime, repeated
- **WHEN** 100 runtime submissions of one form, asking for no values, each get `ui.Again(in)` alone, in production and in development
- **THEN** each answer is 422 with body `{"errors":{}}`, and the log holds no warning in production and one, naming the form, in development (`ui` `TestFormRowsRuntimeWarnsOnce`)

#### Scenario: Again with an error
- **WHEN** the function returns `errors.Join(ui.Again(in), ui.Invalid("Items.0.Price", "is required"))` for a document submission
- **THEN** the page comes back with 422, the input `in`, and the error for `Items.0.Price`

#### Scenario: First Again wins
- **WHEN** the function returns `errors.Join(ui.Again(a), ui.Again(b))` for a document submission
- **THEN** the page is rendered with the input `a`

#### Scenario: Redirect before Again
- **WHEN** the function calls `cx.Redirect("/orders")` and returns `ui.Again(in)` for a document submission
- **THEN** the answer is 303 with `Location: /orders`

#### Scenario: Again after a stay
- **WHEN** the function calls `cx.Stay()` or `cx.Stay(ui.KeepValues)` and returns `ui.Again(in)`
- **THEN** the answer is the failure, not the stay answer

#### Scenario: Row removed in the middle without JavaScript
- **WHEN** the visitor, JavaScript off, removes the second of three rows and the function returns `ui.Again(in)` without it
- **THEN** the page comes back with the two rows named `Items.0` and `Items.1`, and sending its fields again is no gap

#### Scenario: Button left to the browser
- **WHEN** the runtime runs and the visitor clicks `<button name="Add" value="true" formmethod="post" formnovalidate>`
- **THEN** the runtime does not handle the submit, the browser posts the form, and the page comes back with the row added

#### Scenario: The function's input travels
- **WHEN** the function raises the `Age` sent as `041` by one, sets a sensitive `Secret`, and returns `ui.Again(in)` joined to an error
- **THEN** the page's `f.Values` and member `o` of the answer in place hold `Age` 42 and the text `42`, and `Secret` `""` with no text (`browser/testdata/formvalues.json`, `ui.Again joined to an error: the function's input, its secrets left out`: `ui` `TestFormValuesTable`)

#### Scenario: A field no control shows
- **WHEN** the function of an `Again` fills `Token` and a sensitive `Secret`, of which the page renders no control, and the form is submitted as a document and in place with the header `X-Templstack-Values: 1`
- **THEN** member `o` of both 422 answers holds the text and the value of `Token` and `Secret` `""` with no text (`ui` `TestAgainFieldWithoutAControlTravels`)

### Requirement: The browser renders a failed submission as the server's page does
After a 422, what a template reads from the form's values (`f.Values`,
`f.Field`) and the browser renders SHALL equal what the server's 422 page of
the same state shows, on that page and after an answer in place, with the
default setup as with views on and in development. An expression or a block
that calls them SHALL follow each answer in place, the errors and the values
changing together. A local that holds the result (`{{ v := f.Values(in) }}`)
is the server's value and SHALL NOT change in the browser.

The form SHALL hold the failed submission until an answer shows another state:
an edit, `f.Reset()`, a submission under way, and one that fails without an
answer of the form (network, timeout, 500) SHALL keep it; another 422 SHALL
show the new one, and a 422 without `o` none; a stay, with `ui.KeepValues`
too, and a redirect SHALL give the initial values, and so SHALL a 422 of a
direct upload's hook, the form itself not being submitted. With
`ui.KeepValues` after a 422 page, a control the visitor did not change holds
the submitted value in its `value` attribute only: when a block renders it
again it shows the initial value, as a load of the page would; a control they
changed, or one no block renders again, keeps its text.

#### Scenario: Server and browser render alike
- **WHEN** a form with a text, a number, a sensitive field and rows with a password fails in three ways, as a document and in place, and blocks and texts over `f.Values` and `f.Field` are rendered in the browser again, after a state changed or a block was inserted, with the default, with views on and in development
- **THEN** their content equals the server's 422 page's with those states, a fresh page carries no `o`, and no answer holds the password (`internal/coherence/pages` `TestFailedValues`; `/failedvalues` in `TestPagesCoherence`)

#### Scenario: What reads the values follows each answer
- **WHEN** a form is refused with `ann`, then with `bob`, then stays
- **THEN** a text over the error and `f.Values` shows the initial value, then `is taken:ann`, `is short:bob` and the initial value again, with no state in between (`browser` `form.values.test.mjs`: `what reads the values follows each answer, with its errors`)

#### Scenario: States after a failure
- **WHEN** after a 422, of a document or in place, comes an edit, `f.Reset()`, a submission under way, a network error, a 500, a 422 without values, a stay, a stay that keeps the values, or a redirect
- **THEN** `f.Values` gives the failed submission for the first five and the initial value for the other four (`browser` `form.values.test.mjs`: the tests `… after a 422 page: f.Values gives …` and `… after a 422 in place: f.Values gives …`)

#### Scenario: Kept values after a 422 page
- **WHEN** a 422 page is submitted again, answered with a stay that keeps the values, and a block then renders two of its controls again, one of which the visitor had changed
- **THEN** before the block all three controls keep their text, `f.Field` writes no `value`, and after it the changed one keeps its text, the unchanged one is empty and the one not rendered keeps the submitted value (`browser` `form.values.test.mjs`: `after a 422 page and a stay that keeps the values, a control rendered again shows the initial value unless the visitor changed it`)

#### Scenario: Past the time limit
- **WHEN** after a 422, of a document or in place, another submission runs past the form's time limit
- **THEN** `Failed()` is `timeout` and `f.Values` gives the failed submission (`browser` `form.values.test.mjs`: `a submission past the time limit keeps the values of the 422 before it`)

#### Scenario: A direct upload's hook
- **WHEN** after a 422, of a document or in place, a file is chosen for a direct upload, and its hook answers the next submission 422
- **THEN** the field shows the hook's error, the form is not submitted, and `f.Values` gives the initial values (`browser` `form.values.test.mjs`: `a direct upload hook's 422 gives f.Values the initial values again`)

#### Scenario: A local holds the values
- **WHEN** a block reads `f.Values` through a local `{{ v := f.Values(In{Name: "initial"}) }}` and through a call of its own, and the form is answered in place with `Name` `ann`
- **THEN** the block captures the local's value and shows `initial` for the local and `ann` for the call (`internal/templgen` `TestValuesHeldInALocal`)

### Requirement: The outcome of a failed submission in the page's table
The page of a failed submission SHALL carry member `o`, `[NAME, KEY, TEXTS,
INPUT]`, where the browser may render what the failure gives back: where the
render writes a binding, a block or a derived value that captures the form and is from a table
whose translated code, or that of a component it calls, calls `f.Values` or
writes `f.Field`; on a page the browser renders (`ssr=false`) whose view
reaches the form; and while the browser renders views. It goes by the table,
not by the expression. Any other page SHALL NOT carry `o`, a page without a
failure SHALL never carry it, and no page SHALL carry the values of a form
for which the generator withholds them ("An input the generator cannot read
keeps a form's values off the page"), nor SHALL a page carry `o` whose
password inputs the scan cannot name ("A password input found in the rendered
page is left out"). TEXTS SHALL be the texts sent for the
fields the form declares (a field or row that is not declared, and a row
beyond the ones the input holds, left out), as the controls show them, and
INPUT the input with the sensitive fields blank; no text of a password input,
however it is written, SHALL be in either; a stored file field and a file
field SHALL be in neither: the input SHALL travel without them, as every
struct does (`typed-values`), with its other fields. After `ui.Again` the
texts SHALL be the input's values as `Format` writes them, the zero value too
for a field the submission sent and none for a zero value of a field it did
not send, and none for a nil pointer field. The sensitive fields' values
SHALL appear nowhere in the page. An INPUT that cannot be encoded SHALL travel
as `null` beside the TEXTS, and the page SHALL still render. They are the submitter's own input, in the
answer to their own request, which is `no-store`.

#### Scenario: A failed submission
- **WHEN** `f` fails with `Title` `t<`, `Password` `hunter2`, `Count` `3x`, `Agree`, `Tags` and an item
- **THEN** the table holds the texts of `Title`, `Count`, `Agree`, `Tags` and `Items.0.Name`, the input with `Password` `""`, the reader reads it back, and `hunter2` appears nowhere; with the default, where nothing reads it, nothing

#### Scenario: Again
- **WHEN** the outcome has no texts, as after `ui.Again`, and the submission sent `Yes`, `Count` and `Plan` but not `Other`
- **THEN** the texts are the input's values formatted: `false`, `0` and `pro`, none for `Other` (`internal/render` `TestAgainShowsAFieldSentAtItsZeroValue`; `internal/coherence/blocks` `TestFormSelectsCoherence`)

#### Scenario: A stored file
- **WHEN** the form has a stored file field and a file field, and fails with `Title` `t`
- **THEN** the texts and the input hold `Title` alone, the reference and the file name are in no text, and the input is not `null`: `"o":[["f","",{"Title":["t"]},{"Title":"t"}]]` (`internal/render` `TestOutcomeMemberLeavesStoredOut`; `browser/testdata/signaltable.json`, `failed submission of a form with a stored file field: the input without it`)

#### Scenario: A 422 page
- **WHEN** a sign-in form whose page renders nothing from the failure in the browser fails with the email `a@b` and the password `hunter2`, with the default and with views on
- **THEN** the first page holds no `"o":`; the second holds `"o":[["uiFormField.signIn","",{"Email":["a@b"]},{"Email":"a@b","Password":"","Again":false}]]` and no `hunter2`

#### Scenario: Where the default setup reads it
- **WHEN** with the default, a page whose binding is from a table that reads `f.Values`, or from one that calls a component of a table that does, and one whose table reads only errors, fail a sign-in with `Password=hunter2`, and are loaded without a failure
- **THEN** the 422 pages of the first two carry `o` without `hunter2`, that of the third and the three pages without a failure carry none (`ui` `TestOutcomeInTheDefaultSetup`)

#### Scenario: What a table reads
- **WHEN** tables call `$.formValues`, `b.formField` or `b.formBound`, or call a component of a table that does, in a circle too, or read only `f.error`, and a component's table is registered after its caller's
- **THEN** all but the last kind count as reading the failure, and the later registration is seen (`ui` `TestReadsOutcome`)

#### Scenario: The pages that carry it
- **WHEN** a render of a failed submission, and one without a failure, has a binding of this form that reads it, a binding of another form, a view in the browser that reaches the form, one that reaches another, a view the server navigates, or nothing
- **THEN** `o` is written for the failed renders with a binding of this form or a browser view that reaches it, and for no other (`internal/render` `TestOutcomeMemberWhereItIsRead`)

#### Scenario: A derived value alone reads it
- **WHEN** a page of which only a derived value reads `f.Values`, no text or block capturing the form, fails with the default, on the page and in place, and the state the derived value also reads changes
- **THEN** the browser's text equals the server's 422 page's with that state, and a fresh page carries no `o` (`internal/coherence/pages` `TestDerivedValues`; `/derivedvalues` in `TestPagesCoherence`)

#### Scenario: An input that cannot be encoded
- **WHEN** a form whose input has a field of a named pointer type fails with `Name` and that field, on a document submission and in place
- **THEN** member `o` holds both texts and the input `null`, and the page renders (`ui` `TestFormValuesUnencodableInput`)

### Requirement: An input the generator cannot read keeps a form's values off the page
Where an `<input>` in a form's element, read as above, has a name and may be a
password input, and its type, or its name, is one the generator cannot read (a
computed expression, attributes passed in, a computed attribute name; a
computed name alone beside `f.Field`, which gives the name, does not count),
the generated file SHALL withhold the values of every form of that input type
(`gen.WithholdValues`): the page of a failed submission SHALL carry no `o` for
them, also while the browser renders views, so the browser renders the initial
values again. The answer in place SHALL still carry `o`, without the fields
the runtime names. `templstack generate` SHALL print a note at each such
input, changing neither the exit status nor the other output; `templstack dev`
SHALL print a package's notes on its first generation and then only when they
differ from the last generation's. A registration
after `ui.Assets` ran, or of a value that is no nil pointer, SHALL panic. A form
whose input type the generated code cannot name has nothing to withhold by ("A
password input written by hand is sensitive").

#### Scenario: What withholds
- **WHEN** a form writes a password input with a computed name, an input with a computed type, a reactive type alone, attributes passed in, attributes beside `Field` that write `type="password"`, or a computed attribute name, and others whose written attributes settle a type other than password
- **THEN** the first ones generate `WithholdValues` for the input type with one note at each input, the others neither (`internal/templgen` `TestLiteralPasswords`)

#### Scenario: The note
- **WHEN** `templstack generate` reads a form with a password input of a computed name, and another package with a constant one
- **THEN** the exit status is 0 and standard error holds one note, at the input, saying that every form of that input type keeps its values from the browser on the page of a failed submission (`cmd/templstack` `TestWithheldValuesNote`)

#### Scenario: The page and the answer in place
- **WHEN** a form of a withheld input type fails on a document submission while the browser renders views, and in place with the header `1 Pin`, and another form fails too
- **THEN** the first page has no `o` and no password, the other form's page has `o`, the answer in place has `o` without `Pin`'s text, and a value that is no nil pointer panics (`ui` `TestWithheldValues`; that the runtime names the control: `browser` `form.values.test.mjs`, `a submission asks for the values and names the password controls the form's list does not`)

#### Scenario: A name known at run time, in a closed block
- **WHEN** a page's form has, in a closed block, a password input whose name a function gives, and fails with the default
- **THEN** the page holds neither the password nor `o` (`internal/templgen/pagetest` `TestLiteralPasswordsWithheld`, the form `pagetest.loose`)

#### Scenario: The note in development
- **WHEN** `templstack dev` generates a package with such an input, generates it again unchanged, then after a second such input, then unchanged
- **THEN** the four generations print one note, none, two notes and none (`cmd/templstack` `TestWithheldValuesNoteOncePerDevRerun`)

#### Scenario: A registration after the start
- **WHEN** `gen.WithholdValues` runs after `ui.Assets` ran
- **THEN** it panics with `ui: gen.WithholdValues after ui.Assets: the generated code calls it from init, before the program serves` (`ui` `TestWithholdValuesAfterStart`)

### Requirement: A password input found in the rendered page is left out
Before the page of a failed submission writes its table, the server SHALL scan
the finished HTML for password inputs, however they were written (by hand, by
Go code, in raw HTML, the type in any case and the name escaped, one inside
`noscript` too), and leave each named field, a row's in every row, out of
member `o`, without a panic when the render showed it otherwise. A password
input SHALL withhold from the form it stands in, told by the name in the form
element's marker, any instance of it, and not from another form. One that
stands in no form of the framework (outside a form, in a form without a marker
of the page's token), in a `<template>`, or that carries a `form` attribute
SHALL withhold from every form. The other values SHALL travel. A field that
only this scan or the runtime's header finds is real in the server's
`f.Values` and withheld from the browser's: written with `f.Field` or with a
constant `name` in the form, both sides agree, and the template must not write
it back. A control that was never a password input on the page, in a form for
which generation could register nothing, still travels: `ui.Sensitive` covers
it.

The page SHALL be read as a browser reads it with scripting, where the content
of a `noscript` is raw text, and as one without, where it is markup. Comments,
declarations and tags SHALL end where the HTML parser ends them: a quote opens
a value only right after the `=` of an attribute's name, and `<!`, `<?` or a
`</` that no letter follows ends at the first `>`. A tag's name SHALL end at
white space, `/` or `>` only, with `A` to `Z` alone lowered, and an `=` where
an attribute's name starts SHALL be the name's first character. Of two
attributes of a name the first SHALL count, its character references read. The
placing of the signal table and the readers of markers SHALL cut a document
alike. No form's tag SHALL count in a `template`.

Where either reading finds that a browser may place a control of the page in
another form than the scan does, the page's forms are in doubt, and the rules
above on the form an input stands in do not apply: every password input of the
page SHALL withhold from every form, one too that only a third reading finds,
to which no element's content is raw text. This is so because a browser may
move an input into an earlier form, and a page the runtime fetches and adopts
gives an input to its nearest enclosing form element. The forms are in doubt
for: a form inside a form, or one never closed; a form's start or end tag, or
a `template`, in an `svg`, a `math` or a `select`, where a self-closing one of
these counts as left open; a start tag inside an element of an `svg` or a
`math` that holds HTML (`foreignObject`, `desc`, `annotation-xml`, `mi`, `mo`,
`mn`, `ms`, `mtext`); a CDATA section or a declaration in an `svg`, a `math`
or a `select`; a `<` in the content of a raw text element there; a `<script`
after `<!--` in a script's text; and a tag cut short. An `object`, an `applet`
or a `marquee` anywhere in the page, and a `td`, a `th` or a `caption` in a
`template`, SHALL put them in doubt too, as such an element may leave a marker
that keeps a formatting element open across forms.

Inside a form, a formatting element (`a`, `b`, `big`, `code`, `em`, `font`,
`i`, `nobr`, `s`, `small`, `strike`, `strong`, `tt`, `u`), an `svg` or a
`math`, every element that has an end tag SHALL be closed by it, in order:
an element closed otherwise, or an end tag that closes none, puts the forms in
doubt. A void element of HTML needs no end tag outside an `svg` or a `math`
only: in one, only a `/` ends an element at its start tag. The end tag of a `p`, `li`, `dt`, `dd` or `option` MAY be left out
where HTML allows it, in no formatting element. The forms are in doubt too for
a form in a formatting element, a formatting element in another of its name, a
start tag of HTML that closes the `svg` or `math` it stands in, and more than
512 elements open so. The end tag of a formatting element that closes none
puts them in doubt wherever it stands.

What a browser places as the scan does SHALL stay per form. A password input
written in raw `svg` counts for the form around it, although the browser makes
no control of it there.

The scan SHALL take time linear in the page. Where raw text elements that a
browser may read as markup nest deeper than 8, the scan SHALL stop there, and
as it cannot name the page's password inputs the page's table SHALL carry no
outcome: no submitted value of any field.

#### Scenario: Raw HTML
- **WHEN** a form's page holds, through `templ.Raw`, `<INPUT TYPE='PassWord' name="P&#105;n">` and a password input inside `noscript`, and fails with `hunter2` in both fields
- **THEN** the page holds no `hunter2` and member `o` holds the other values (`internal/templgen/pagetest` `TestLiteralPasswordsWithheld`, the form `pagetest.raw`)

#### Scenario: A field shown otherwise too
- **WHEN** a page shows `Pin` with `Field` as a text control and holds, outside every form, a password input of `Pin` by hand, with a password input of a name that is no field and one inside a comment
- **THEN** `Pin` is left out of member `o` without a panic, and the fields of the other two travel (`ui` `TestPasswordFoundAfterField`)

#### Scenario: Where the input stands
- **WHEN** a password input `Pin` stands in the form `f`, in an instance of it, in another form, in another's `noscript`, outside every form, in a form without a marker or with a forged or broken one, with a `form` attribute, in forms nested as the HTML parser reads them, or in a `<template>`
- **THEN** `Pin` of `f` travels only where the input stands in another marked form, and `Code` always does (`internal/render` `TestPasswordInputsByForm`)

#### Scenario: Two forms that share a field name
- **WHEN** a page holds a form with a password input `Code` and another with a text input `Code`, and each fails
- **THEN** the second's `o` holds `Code`, the first's holds neither its text nor its value (`ui` `TestPasswordInputOfAnotherForm`)

#### Scenario: A form's tag in svg or math
- **WHEN** a page writes a form's start or end tag in an `svg` or a `math`, one inside another or closed by the other's end tag, beside a password input `Pin` of another form or of none
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a form left open in an svg`, `before the real form`, `a form in an svg`, `a form in a math`, `a form in an svg of an svg`, `an end tag of the other kind`, `an end tag in an svg`)

#### Scenario: HTML, a template or CDATA in an svg
- **WHEN** an `svg` is closed from inside its `foreignObject` or `desc`, holds a `template`, or holds a CDATA section that itself holds an end tag or a start tag
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `an svg closed in its own html`, `an svg closed in its desc`, `a template in an svg`, `a cdata section in an svg`, `a title after a cdata section`)

#### Scenario: Raw text of an svg
- **WHEN** a password input stands after markup in the `title` or `style` of an `svg`, or after a self-closing `title` there
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `an input in an svg's title`, `an input in an svg's style`, `an svg's title closed by the svg`)

#### Scenario: A form in a form or never closed
- **WHEN** a page holds a form inside a form or one never closed, also through a table left open
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a form left open`, `a form in a form`, `a form of f in a form`, `a form in a table left open`)

#### Scenario: A select
- **WHEN** a `select` holds a form's start or end tag, a `template` or a `style` with an input
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a form in a select`, `an end tag in a select`, `a template in a select`, `an input in a select's style`)

#### Scenario: Without scripting
- **WHEN** a `noscript` leaves a form, a comment, a `style`, an `svg` or a tag open, or holds a form's end tag, or stands in a `template`
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a form left open in a noscript`, `an end tag in a noscript`, `a comment left open in a noscript`, `a style left open in a noscript`, `an svg left open in a noscript`, `a tag left open in a noscript`, `a noscript in a template`)

#### Scenario: A tag cut short
- **WHEN** the end of a `noscript`, or of a `style` in an `svg`, cuts a tag
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a tag cut by a noscript's end`, `a tag cut by an svg style's end`)

#### Scenario: A script in a script's comment
- **WHEN** a script holds `<!--<script></script>` before its own end
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a script in a script's comment`)

#### Scenario: Declarations and stray quotes
- **WHEN** a password input follows a declaration, an instruction or a broken end tag that holds `<title>` or a form's tag, or a tag with a quote after a stray `=`
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `after a tag in a declaration`, `after a tag in an instruction`, `after a tag in a broken end tag`, `a quote after a stray equals sign`)

#### Scenario: Where a tag ends
- **WHEN** tags hold `>` in quoted values, a quote after a stray `=`, in an unquoted value or in a name, and others have a value in quotes left open
- **THEN** each ends at the first `>` outside a value that the `=` of an attribute's name opened, and an open one takes the rest (`internal/render` `TestTagEnd`)

#### Scenario: What a browser places alike
- **WHEN** a form `g` with a password input `Pin` has before it, after it or in it an icon or a formula in `svg` or `math`, a `select`, a table that holds a form, form tags in `script`, `style`, `textarea`, `title`, `iframe` or a comment, a `noscript` or a `template` with a form, a script's comment or a doctype
- **THEN** `Pin` travels in member `o` of the form `f` each time (`internal/render` `TestPasswordInputsOfReadForms`)

#### Scenario: Raw svg
- **WHEN** a password input `Pin` stands in an `svg` in the form `f`, or in the form `f` after a form written in an `svg`
- **THEN** `Pin` of `f` does not travel (`internal/render` `TestPasswordInputsByForm`, `in an svg in the form` and `after a form written in an svg`)

#### Scenario: Inputs of hand-written components
- **WHEN** a method's component, a shard placed in the form, or children of the component that writes the `<form>` write a password input `Pin`, and the document's submission fails with `hunter2` in it
- **THEN** the 422 page holds no `hunter2`, and member `o` holds `Email` and an empty `Pin` (`ui` `TestPasswordInputsOfHandWrittenComponents`)

#### Scenario: Markup closed in order
- **WHEN** a form `g` with a password input `Pin` has before it, after it or in it formatting elements closed in order, an `svg` or a `math` in a link, blocks in a link, the end tags of `p`, `li`, `dt`, `dd` and `option` left out where HTML allows it, or controls in a formatting element
- **THEN** `Pin` travels in member `o` of the form `f` each time (`internal/render` `TestPasswordInputsOfReadForms`, the rows `formatting elements`, `an icon in a link`, `blocks in a link`, `ends left out`, `a control in a link`)

#### Scenario: A form directly in a table
- **WHEN** a form written directly in a `table` holds `Pin` in the table, or `Pin` follows `</table>`, before or after the form's end tag
- **THEN** `Pin` of `f` is withheld where the form is `f`, and where it is `g` and `Pin` follows `</table>`, and it travels where the form is `g` and closes in the table (`internal/render` `TestPasswordInputsByForm`, the rows `in a form in a table`, `in another in a table`, `after the table of a form in it`, `after the table of another in it`, `after the end tag of a form in it`)

#### Scenario: Elements closed out of order
- **WHEN** elements are closed out of order in a form `g` that holds `Pin`, or outside every form and formatting element before it
- **THEN** `Pin` of `f` is withheld for the first and travels for the second (`internal/render` `TestPasswordInputsByForm`, the rows `in a form of such elements`, `after an end tag in another element`, `after elements closed out of order`)

#### Scenario: An element of a form left open
- **WHEN** the form `f` ends while an element in it is open, and a form `g` written after it holds `Pin` as written
- **THEN** `Pin` is left out of member `o` of the form `f` and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `in an element of f left open`, `in one, g closed by its element`, `in one, g in a table`, `in one, an end tag the parser ignores`, `in one, a self-closing div`, `in one, an end tag after its element`)

#### Scenario: A form in a formatting element
- **WHEN** a form `g` stands in a `b` that opens again inside the form `f`
- **THEN** `Pin` is left out of member `o` of the form `f` and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `in a format opened again in f`)

#### Scenario: A formatting element moves the input
- **WHEN** after the form `f` closed across an open element, a page holds `Pin` where the end tag of a formatting element, a second `a` or `nobr`, or an `svg` closed by HTML moves what was read, also in a `noscript`
- **THEN** `Pin` is left out of member `o` of the form `f` and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `moved by an end tag`, `moved, g closed by a p`, `moved, a list item left open`, `moved, a self-closing div`, `moved by a second link`, `moved by a second nobr`, `moved, an end tag the parser ignores`, `moved, an end tag after its element`, `moved, the element opened again`, `moved, more than three alike`, `moved, an svg closed by html`, `moved, an svg closed by an end tag`, `moved, a self-closing svg`, `moved, an svg closed by an input`, `moved, a slash in a value in an svg`, `moved in a noscript`)

#### Scenario: More open elements than the scan follows
- **WHEN** a form `g` holds a `b` with more than 512 elements open in it before `Pin`
- **THEN** `Pin` is left out of member `o` of the form `f` and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `elements deeper than the scan follows`)

#### Scenario: A doubt after the input
- **WHEN** a form `g` holds `Pin`, and only after it comes a form's tag in an `svg`, markup in an `svg`'s `title` or a form left open
- **THEN** `Pin` is left out of member `o` of the form `f` and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a form in an svg after it`, `markup in an svg's title after`, `a form left open after it`)

#### Scenario: A name a browser reads as another
- **WHEN** a form's end tag or a `title`'s tag holds a control byte after its name, or a tag is named `title` with `İ` for its `i`
- **THEN** `Pin` is left out of member `o` of the form `f` and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a control byte in a form's end tag`, `a control byte in a title's tag`, `a letter that lowers to an i`)

#### Scenario: Types and attributes named with an equals sign
- **WHEN** `Pin` has two `type` attributes, a `type` written with a character reference, or an attribute named `=type` or `==type` before its `type`
- **THEN** `Pin` of `f` is withheld from the form it counts for exactly when the first attribute named `type` reads `password` (`internal/render` `TestPasswordInputsByForm`, the rows `of two types, password first`, `of two types, password last`, `of a type with a reference`, `an attribute named =type`, `one named =type after a value`, `one named =type after a slash`, `one named =type of another`, `one named =type, no password`, `two equals signs before a name`)

#### Scenario: Names and attributes as a browser cuts them
- **WHEN** tags hold `/` between attributes, quotes, `<`, control bytes or a leading `=` in names, or names with white space or letters beyond ASCII
- **THEN** the attributes and the tag's name are those the HTML tokenizer reads (`internal/render` `TestAttributes`, `TestTagName`)

#### Scenario: The signal table in a page cut alike
- **WHEN** a page holds `</body>` in a declaration, or a control byte in the name of a `</body>` end tag or of a `title` start tag
- **THEN** the signal table is placed where a browser reads the body's end (`internal/render` `TestPlaceTable`, the rows `declaration`, `a control byte in the end tag's name`, `a control byte in a raw text element's name`)

#### Scenario: Raw text elements never closed
- **WHEN** a page holds 20000 `title` elements never closed, one in another to a browser, in an `svg`, in a page in doubt or after many open elements, before a password input `Pin`
- **THEN** each page is scanned within 2 s and its table carries no member `o` (`internal/render` `TestPasswordScanManyRawTexts`)

#### Scenario: Deeper than the scan reads
- **WHEN** raw text elements that are markup to a browser nest deeper than 8 around a comment or a quote in a `textarea` that hides `Pin` from the page's other readings, or after a quote in a script, and on another page one level less deep
- **THEN** the first pages' tables carry no member `o` and no notice of a value without a control is due, and the last carries `o` without `Pin` (`internal/render` `TestPasswordInputsDeeperThanRead`, the rows `a comment in a textarea`, `a quote in a textarea`, `after a quote in a script`, `less deep`)

#### Scenario: A formatting element in another of its name
- **WHEN** a page holds one of `a`, `b`, `big`, `code`, `em`, `font`, `i`, `nobr`, `s`, `small`, `strike`, `strong`, `tt`, `u` inside another of its name, both closed in order, before a form `g` with a password input `Pin`
- **THEN** `Pin` of `g` is left out of member `o` of the form `f`, and the table still carries `o` (`internal/render` `TestPasswordNestingInDoubt`, the rows `a second NAME` for each of those names)

#### Scenario: A stray end tag of a formatting element
- **WHEN** the end tag of one of those names, which closes none, stands outside every form, before `g`
- **THEN** `Pin` of `g` is left out of member `o` of the form `f`, and the table still carries `o` (`internal/render` `TestPasswordNestingInDoubt`, the rows `an end tag of no NAME` for each of those names)

#### Scenario: HTML that closes an svg or a math
- **WHEN** an `svg` or a `math` holds a self-closing start tag of one of `b`, `big`, `blockquote`, `body`, `br`, `center`, `code`, `dd`, `div`, `dl`, `dt`, `em`, `embed`, `h1`, `h2`, `h3`, `h4`, `h5`, `h6`, `head`, `hr`, `i`, `img`, `li`, `listing`, `menu`, `meta`, `nobr`, `ol`, `p`, `pre`, `ruby`, `s`, `small`, `span`, `strong`, `strike`, `sub`, `sup`, `table`, `tt`, `u`, `ul`, `var`, `font` before `g`
- **THEN** `Pin` of `g` is left out of member `o` of the form `f`, and the table still carries `o` (`internal/render` `TestPasswordNestingInDoubt`, the rows `an svg closed by NAME` and `a math closed by NAME` for each of those names)

#### Scenario: A slash that closes no element
- **WHEN** a self-closing `div` stands in a form or a `b`, a self-closing `g` in an `svg` in a `select`, a `/` ends an unquoted value in an `svg` or a `math`, or a void element of HTML in an `svg` is left open, before `g`
- **THEN** `Pin` of `g` is left out of member `o` of the form `f`, and the table still carries `o` (`internal/render` `TestPasswordNestingInDoubt`, the rows `a self-closing div in a form`, `a self-closing div in a format`, `a self-closing g in a select`, `a slash in a value in an svg`, `a slash in a value in a math`, `a void element of html in an svg, open`)

#### Scenario: One element closed out of order
- **WHEN** before `g`, a form, a formatting element, an `svg` or a `math` holds a list item left open in a `b`, an end tag out of order or without its start tag, or a cell or a row left open
- **THEN** `Pin` of `g` is left out of member `o` of the form `f`, and the table still carries `o` (`internal/render` `TestPasswordNestingInDoubt`, the rows `a list item left open in a format`, `a last list item left open in a format`, `an svg closed late`, `a math closed late`, `an end tag out of order in a form`, `an end tag out of order in a format`, `an end tag without its start tag`, `a cell left open in a form`, `a row left open in a form`, `a cell left open before another in a form`)

#### Scenario: A form in a format, and too many elements
- **WHEN** before `g`, a form stands in a `b`, or a `b` holds more than 512 open elements, each closed in order
- **THEN** `Pin` of `g` is left out of member `o` of the form `f`, and the table still carries `o` (`internal/render` `TestPasswordNestingInDoubt`, the rows `a form in a formatting element`, `more open elements than it holds`)

#### Scenario: An element that leaves a marker
- **WHEN** before `g`, a page holds an `object`, an `applet` or a `marquee`, in a `template` or not, or a `template` with a `td`, a `th` or a `caption`
- **THEN** `Pin` of `g` is left out of member `o` of the form `f`, and the table still carries `o` (`internal/render` `TestPasswordNestingInDoubt`, the rows `a cell in a template`, `a heading cell in a template`, `a caption in a template` and `an element NAME` and `an element NAME in a template` for `object`, `applet` and `marquee`)

#### Scenario: A marker keeps a formatting element open
- **WHEN** markup closed in order leaves a `b` in the parser's list of formatting elements, by an `object` a row closes or left in a `template`, or by a cell left in a `template`, and the form `f` closes before a form `g` with `Pin`
- **THEN** `Pin` does not travel (`internal/render` `TestPasswordInputsAfterMarkers`, the rows `an object a row closes`, `an object left in a template`, `a cell left in a template`, `a format left in a template`)

#### Scenario: Elements closed in order
- **WHEN** markup closes its elements in order, an `svg`'s by a `/` too, leaves out the end tags HTML allows outside a formatting element, or holds a void element of HTML, or an `image` or `source` with its end tag in an `svg`
- **THEN** the order of its elements is in no doubt and nothing stays open (`internal/render` `TestOpenElements`; `TestPasswordInputsOfReadForms`, the row `an image in an svg`)

### Requirement: Development tells of a value that travels without a control
In development the server SHALL log, once per form, the fields whose non-empty
text member `o` of a 422 page holds although the page renders no control of
that instance named so, a row's once without its index, with the form's name,
the advice to name a secret in `ui.Sensitive`, and no value. Production SHALL
NOT log it.

On a page whose forms are in doubt ("A password input found in the rendered
page is left out") a control of any form SHALL count as naming the field, so
the log may stay silent about a field that another form names.

#### Scenario: Once, in development
- **WHEN** a failed submission sends `Extra=x`, for which the page renders no control, in production, then in development with `Extra` empty, then twice with a value
- **THEN** one warning is logged, in development, naming `Extra` and the form and no value (`ui` `TestUnshownFieldsLogged`)

#### Scenario: What counts as a control
- **WHEN** a page renders no control, controls of another form, inputs, selects, textareas and buttons of the form's names, or a password input and an element that is no control
- **THEN** the unshown fields are all, all, none, and the two row fields, and none when `o` does not travel (`internal/render` `TestUnshownFields`)
