## ADDED Requirements

### Requirement: A form's action in a render the browser makes
`formAction.js` SHALL build the action of a form from the address the page is
at (`location.pathname` and `location.search`, or a view navigation's
destination) as the server's `FormAction` writes it for the request of the
same address, byte for byte: the path as the request holds it, as Go escapes
it again; the query's pairs as written, empty pairs and the pairs of keys
`_form` and `_key` (compared unescaped, a plus a space) removed; then
`_form=NAME` and, for an instance, `_key=KEY`, the key query-escaped; a
fragment never. A target that would name another host (`//...`) or a shard's
own request (a decoded path that starts with `/_templstack/`) SHALL give an
action of the query alone, `?_form=NAME`. A malformed escape SHALL never
throw. The cases are `browser/testdata/formaction.json`, read by both sides.

#### Scenario: Every case of the table
- **WHEN** each case of `formaction.json` runs through the server's `FormAction` and the browser's `formAction`
- **THEN** both give the case's action

#### Scenario: A browser's location
- **WHEN** a target is not marked raw
- **THEN** it is what a browser's `location` holds for that address

#### Scenario: An empty search
- **WHEN** the address has an empty search
- **THEN** it has no query

### Requirement: Forms and raw HTML in a render the browser makes
The builder of a render in the browser SHALL write, once `formRender.js` is
loaded, `{ f.Attrs()... }` (`formAttrs`: `method="post"`, the action, the
`enctype` of a multipart form and the marker `data-ts-form`), `{ f.Field(path)...
}` (`formField`, with the generator's kind: `value`, `hidden`, `checked`, `name`
or empty), `{ f.ErrorFor(path)... }` (`errorFor`: `aria-live="polite"` and the
id, the id alone when quiet) and `@templ.Raw(s)` (`raw`: `s` unescaped), byte
for byte as the server's templ code writes them, and the translated
`f.Values(initial)` (`$.formValues`) and `f.At(key)` (`$.formAt`). A form
without a descriptor in the page's table SHALL fail the render. A field SHALL
show, while its instance shows an error for its path, `aria-invalid` and
`aria-describedby`; on a page that shows a failed submission (member `o`) it
SHALL give back what was sent: `value` from the first text sent (a hidden
input only when it is not empty), `checked` where the texts sent hold the
element's own value; `f.Values` SHALL give back the input of that submission,
decoded as the type, else the initial values. `f.At` SHALL refuse, with a
panic naming the form, a key that is not 1 to 128 bytes of UTF-8 without
control characters, and an instance that has a key already. A `<script>`
element in `templ.Raw` SHALL be reported once in development, never in
production: it runs on a first load, never after a render in the browser. The
marker of a form SHALL grow only as far as the form needs, as the server's
`FormDescriptor.Marker` writes it. The generator writes `$.formValues` and
`$.formAt` in translated expressions; it does not write `b.formAttrs`,
`b.formField`, `b.errorFor` or `b.raw` yet.

#### Scenario: The server's markup
- **WHEN** the browser writes `f.Attrs()`, `f.Field(path)` of each kind and `f.ErrorFor(path)` for the forms of `formrender.json`
- **THEN** each equals the server's, which `ui/formrender_test.go` writes (`UPDATE_GOLDEN=1`)

#### Scenario: A view navigation's address
- **WHEN** a form's attributes are written in a view navigation to `/next?a=1` while `/on/screen` is shown
- **THEN** the action is `/next?a=1&_form=NAME`

#### Scenario: A form without a descriptor
- **WHEN** a render writes the attributes of a form the table carries no descriptor of
- **THEN** it fails with `no descriptor`

#### Scenario: Errors shown
- **WHEN** the instance shows errors for `Title`
- **THEN** its field has `aria-invalid="true"`, `aria-describedby` and a marker that carries the errors, and a field with no error has none of them

#### Scenario: A failed submission's controls
- **WHEN** the page shows a failed submission that sent `Title`, `Agree=on` and `Tags=x,y`
- **THEN** the controls give back `value`, `checked` and `checked` for the matching own values, a hidden input without a text has none, and `f.Values` gives back the input

#### Scenario: f.At and its refusals
- **WHEN** `f.At` is given `a b/é` or 128 bytes, or `""`, 129 bytes, a control character, `U+0085` or a lone surrogate, or an instance with a key
- **THEN** the first two bind the instance, and each of the others panics naming the form; `U+2028` is no control character

#### Scenario: Raw HTML
- **WHEN** `templ.Raw` writes markup with a script element, in production and in development, twice
- **THEN** the markup is written as it is, production says nothing, and development reports it once

#### Scenario: The marker's growth
- **WHEN** a form has no direct fields, no sensitive fields, no shards and no resources, is multipart, has an instance key, or declares shards or resources
- **THEN** its marker is `[NAME]`, `[NAME, LIMIT]`, `[NAME, LIMIT, KEY]` or the longer form up to `[NAME, LIMIT, KEY, FIELDS, SENSITIVE, SHARDS, RESOURCES]`, as the server's

### Requirement: formRender.js loads only where used
A module of generated code SHALL import `formRender.js` only when its source
calls `b.formAttrs`, `b.formField`, `b.errorFor`, `b.raw`, `$.formValues` or
`$.formAt`, once per table, counting only the tables of the keys served: an
application that writes none never loads it, and before it loads the builder
has none of those methods.

#### Scenario: Import only where used
- **WHEN** `exprs.js` is written for tables without and with those calls
- **THEN** it imports `formRender.js` once after `expr.js` for the second and not for the first

#### Scenario: Lazy methods
- **WHEN** the builder is created before and after `formRender.js` loads
- **THEN** it has no form method before; after, it has each, `b.raw` writes unescaped, and `$.formValues` and `$.formAt` run

### Requirement: Descriptors of the forms of a page in its table
A page's signal table SHALL carry member `d`, the descriptors of the forms
the render used and, while the browser renders views (in development, or
when the page data request is served, or for a route the browser renders
whatever the setting), of the forms the route's view reaches, each once,
sorted by name, as `[NAME, MULTIPART, LIMIT, DIRECT, SENSITIVE, SHARDS,
RESOURCES]` with `null` for a list the form does not declare; the table's
reader SHALL read it back. A form noted while the table is paused SHALL not
count. The first load of a page and the frame document of a view navigation
SHALL hold it while views navigate, and no page SHALL hold `d` with the
default setting. A view's handles SHALL name each form as its capture,
`[NAME, {}]` or `[NAME, KEY, {}]`, which the browser decodes as a form's, and
the view's forms SHALL be recorded, each once, sorted.

#### Scenario: Forms noted and the view's
- **WHEN** a render notes forms `b`, `a`, `b` and the route's view reaches `c` and `a`
- **THEN** member `d` holds `a` and `b` while the browser renders no view, and `a`, `b` and `c` with its descriptors while it does; a render with no form noted holds none

#### Scenario: A route the browser renders
- **WHEN** the render's route is one the browser renders whatever the setting
- **THEN** the view's forms are written in member `d`

#### Scenario: The first load and the frame answer
- **WHEN** a view that holds `uiFormRender.plain` and `uiFormRender.upload` is loaded and navigated to, and then the default is set
- **THEN** both answers hold `"d":[["uiFormRender.plain",false,0,null,null,null,null],["uiFormRender.upload",true,1048576,null,null,null,null]]`, and a page under the default holds none

#### Scenario: A view's handles
- **WHEN** a view's handles are an instance of a form, a resource, and two forms
- **THEN** the payload is `[["uiFormRender.secret","x",{}],"uiResourceTest.how",["uiFormRender.plain",{}],["uiFormRender.secret",{}]]` and the view's forms are `uiFormRender.plain` and `uiFormRender.secret`

#### Scenario: The table's members together
- **WHEN** a page reads a live resource, has a view with a form and shows a failed submission
- **THEN** one table holds `r`, `l`, `d` and `o`, the reader reads each back, and it matches `browser/testdata/tablemembers.json`

### Requirement: The outcome of a failed submission in the page's table
While the browser renders views, the page of a failed submission SHALL carry
member `o`, `[NAME, KEY, TEXTS, INPUT]`: the texts sent for the fields the
form declares (a field or row that is not declared, and a row beyond the ones
the input holds, left out), as the controls show them, and the input with the
sensitive fields blank; a stored file field SHALL be in neither (its input
`null`). After `ui.Again` the texts SHALL be the input's values as `Format`
writes them. The sensitive fields' values SHALL appear nowhere in the page.
Under the default setting no page SHALL carry `o`.

#### Scenario: A failed submission
- **WHEN** `f` fails with `Title` `t<`, `Password` `hunter2`, `Count` `3x`, `Agree`, `Tags` and an item
- **THEN** the table holds the texts of `Title`, `Count`, `Agree`, `Tags` and `Items.0.Name`, the input with `Password` `""`, the reader reads it back, and `hunter2` appears nowhere; with the default, nothing

#### Scenario: Again
- **WHEN** the outcome has no texts, as after `ui.Again`
- **THEN** the texts are the input's values formatted

#### Scenario: A stored file
- **WHEN** the form has a stored file field
- **THEN** its reference is in no text, and the input is `null`

#### Scenario: A 422 page
- **WHEN** a sign-in form fails with the email `a@b` and the password `hunter2`, with the default and with views on
- **THEN** the first page holds no `"o":`; the second holds `"o":[["uiFormField.signIn","",{"Email":["a@b"]},{"Email":"a@b","Password":"","Again":false}]]` and no `hunter2`
