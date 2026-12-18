# Spec Delta

## ADDED Requirements

### Requirement: Forms in a view or a block
A block or a view SHALL build with `{ f.Attrs()... }`, `{ f.Field(path)... }` and `{ f.ErrorFor(path)... }` of a form `f` that is a variable (a package form, a local `{{ rf := f.At(key) }}` or a parameter of a component), written by `b.formAttrs(f)`, `b.formField(f, path, kind, own)` and `b.errorFor(f, path, quiet)`, with `kind` and `own` as the server's `FormField` writes them for the element and `quiet` for an `ErrorFor` beside a `role` or `aria-live`. The path SHALL be a constant, or `f.Name(rows, i, field)` with constant rows and field. The browser's render SHALL equal the server's, payloads aside, on a normal render and on the page of a failed submission (the errors of the form and of an instance, the texts sent for each control, `f.Values` after `ui.Again`), for a control of every kind: text-like input, number, checkbox and radio with an own value, hidden input, select, textarea, a sensitive field and a password input, a row of a list by `f.Name`, and a form passed to a component. A block that writes a form's attributes, or calls a component that does, SHALL note the form's descriptor before it opens (`ref.UseForm`), so that the page's table carries it. A view's forms SHALL be captured as payloads are. The form's module (`formRender.js`) SHALL load only for a page whose view or blocks write a form.

#### Scenario: A block at several addresses
- **WHEN** a block that writes a form's attributes, controls, an error, a row's field, an instance and a form passed to a component renders at `/`, `/a/b?x=1&_form=old&y=%20`, `/a%7Cb/%C3%A9?q` and `//evil.example/x`
- **THEN** the browser's render equals the server's at each address (`Forms`)

#### Scenario: A page with forms, normally and after a failed submission
- **WHEN** a page writes a form with a control of every kind, the rows of one, an instance in a block, a form passed to a component and a form shown again with its input, and is rendered normally, after a failed submission of the form, of an instance, and after `ui.Again`
- **THEN** the view's render of the page region equals the server's each time (`/forms`)

#### Scenario: A descriptor for a block
- **WHEN** `ref.UseForm` gets a form, and when it gets anything else
- **THEN** the page's table carries the form's descriptor, and the second call panics

#### Scenario: In a browser
- **WHEN** a visitor navigates in place to `/join` (a page with a form), submits it with errors, then correctly
- **THEN** the form's action is `/join?_form=forms.join`, its module is loaded once, and only for `/join`; the errors show in place with `aria-invalid` and `aria-describedby`; the valid submission redirects with its flash

### Requirement: A view navigation writes a form's action for its destination
While a view navigation renders, the page's address for `formAction` SHALL be the destination's, not the address of the page left. An instance of a form (`f.At(key)`) in the browser SHALL start from the errors the page's table holds for it.

#### Scenario: A navigation to a page with a form
- **WHEN** the visitor navigates in place from `/` to `/join`
- **THEN** the form's action is `/join?_form=forms.join`

#### Scenario: An instance with errors
- **WHEN** a failed submission of the instance `x y` of a form is shown, and the view renders the page
- **THEN** the instance shows the errors of the table, as the server's page does (`POST /forms?q=1&_form=pages.profile&_key=x+y`)

### Requirement: What a form's spreads refuse in a view or a block
A block or a view that writes a form construct the browser cannot reproduce SHALL stop, naming the rewrite: a spread of `Attrs`, `Field` or `ErrorFor` of a form that is no variable, as `spreads the attributes of HELD.FORM, which is no variable: bind the form first, {{ rf := f.At(key) }}, or pass it as a parameter`; `Field` with a path the generator cannot follow, as `spreads f.Field(path) with a path the generator cannot follow: write a constant path, or f.Name with constant parts`; `Field` on a checkbox or radio whose constant value its field reads differently, as `spreads f.Field("X") on a checkbox or radio whose value "V" its field reads as C: write value="C", as a failed submission writes it back`; one whose value is of a type its field may read in another form, as `... whose value, of type T, its field of type U may read in another form: write a value of the field's type`; one of a `float64` field, as `... on a checkbox or radio of a field of type float64, whose values a failed submission writes back in a form the browser does not compare: use a string or an int field`. A page that stops so SHALL have no view and its verdict SHALL name the construct and its place.

#### Scenario: Each stop
- **WHEN** a block spreads `answers.Field("Agree")` on a checkbox with no value, `Field("Score")` on a checkbox of a `float64` field, `Field("Count")` on a checkbox of an `int` field whose value is a string, `Field(path)` with a variable path, the attributes of `held.Form`, and `Field("Picks")` on a checkbox of value `"01"` for an `int` field
- **THEN** the structure is rendered once on the server, each warning with the stop above, in that order (`forms.templ` of `TestWarnings`)

#### Scenario: A page's verdict
- **WHEN** a page writes a checkbox of a `bool` field without a value
- **THEN** `-explain` says `server: spreads profile.Field("Agree") on a checkbox or radio whose value "on" its field reads as true: write value="true", as a failed submission writes it back (at profilestop.templ:9:28)`

## MODIFIED Requirements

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
`FormDescriptor.Marker` writes it. The generator writes `b.formAttrs`,
`b.formField`, `b.errorFor`, `b.raw`, `$.formValues` and `$.formAt` for the
constructs of "Forms in a view or a block" and "templ.Raw in a view or a
block" (`page-views`).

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
