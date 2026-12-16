# Design

## Context

`f.Attrs()`, `f.Error(x)` and `f.Values(v)` are rewritten by
`internal/templgen/forms.go` to `ref.FormRef`, `ref.FormError` and
`ref.FormValues`, which read the failed submission the render shows
(`render.FormOutcome`). In the browser, `f.Error(x)` is a translated
expression that reads the form instance's state in `browser/form.js`
(`formState(...).shown`); the `<form>` marker `data-ts-form` binds the
submission, which replaces that state on a 422 and clears one key on an
edit. Translation of expressions is not used here: the attributes `Field`
writes depend on the element, which only the generator sees.

## Goals / Non-Goals

**Goals:** one spread per control for its name, kept value and aria
attributes; one id per error element; sensitive fields cleared on every
path that gives values back; the explicit style unchanged.

**Non-Goals:** the selected option of a `<select>` and the text of a
`<textarea>` (content, not attributes: the author writes them from
`Values`); an initial value for `Field` without a failed submission (edit
forms write `value={ v.X }`, which `Field` leaves alone); rows' fields as
sensitive fields; a warning for `value={ v.Password }` (the generator does
not connect a `Values` variable to its form, and `Values` gives the zero
value anyway).

## Decisions

- **Rewrite with the element's facts.** `f.Field(path)` becomes
  `ref.FormField(ctx, f, path, kind, own)`: `kind` is `value` (a text-like
  input without its own `value`), `checked` (a checkbox or radio without its
  own `checked`), `hidden` (value, no aria attributes), `name` (a hidden
  input with its own value) or `""` (select, textarea, password, file, or an
  element whose own value wins); `own` is the option's `value` (constant,
  expression, or `"on"`). The element's type and value come from the
  attribute pass of `check.go`; written inside a condition they are refused.
  Alternative, a runtime-only helper: it cannot see the element. The `own`
  expression is evaluated twice (the attribute and the argument): the
  rewrite cannot bind it without changing templ's output.
- **One state, one more marker.** `Field` writes `data-ts-field` with
  `[CAPTURE, PATH, ID]`, CAPTURE the form as an expression's payload
  captures it, so the page's table holds the instance's errors; `bind.js`
  hands it to `bindField` in `form.js`, whose effect reads the same
  `formState(...).shown` that `f.Error` reads and sets or removes
  `aria-invalid` and `aria-describedby`. Its first run only subscribes, as a
  reactive text does: the server's attributes are trusted. The state starts
  from the table's errors whatever binds first, the `<form>` marker
  included, which also fixes an older defect: after a document 422 an edit
  did not clear the rendered error.
  Alternative, scanning the form's controls from `bindForm`: an unknown
  `data-ts-` attribute is reported by `bind.js` anyway, and the scan would
  miss controls added later.
- **`aria-describedby` only with an error.** It then names an element that
  holds text; a reference to an empty element says nothing and one to a
  missing element is a broken reference. `aria-invalid` likewise: absent is
  false.
- **`aria-live="polite"` on `ErrorFor`.** Focus moves to the first control
  in error only when it was elsewhere; Enter in the only field in error
  leaves it there, and a changed description of the focused element is not
  read. An element with its own `role` or `aria-live` keeps it: the
  generator rewrites the spread to the id alone. Polite announcements queue,
  so several errors are read one after the other.
- **An author's `aria-describedby` stays refused.** Merging needs the
  author's constant attribute removed from templ's output and passed to
  `Field`, a change of the template tree before generation (more than 25
  lines); a hint goes in the label instead.
- **The id.** `ts:` + name + `:` + path, with `:` + the key query-escaped
  before the path for an instance: names and paths hold no `:`, the escaped
  key no white space and no `:`, and keyless ids hold one `:` less, so ids are
  unique and valid.
- **Value text.** The text sent, kept per name by the decoding
  (`FormValues.Texts`) and carried by the outcome unless `ui.Again` replaced
  the input: `0` and `abc` come back as typed, and an option is checked only
  when its own text was sent. After `Again`, the input's value (a number in
  its shortest form, nothing for the zero value). A password input never
  gets a value.
- **Sensitive.** `render.SetSensitive` marks fields at start, and the form
  keeps their sorted paths (one hook, `render.FormSpec`, gives a form's
  fields and those paths); the input a page shows again (`render.Shown`,
  formerly `WithoutFiles`) zeroes them as it clears files. `FormRef`'s
  marker carries the paths as a fifth item, `[NAME, LIMIT, KEY, FIELDS,
  SENSITIVE]` (`FIELDS` `[]` without direct uploads); `bindForm` empties
  those controls after a 422 and after a stay with `keep`, then sends
  `input` and `change` so a bound signal follows.

## Risks / Trade-offs

- [`Field` gives no initial value] → documented; edit forms keep their own
  `value={ v.X }`, which `Field` leaves alone.
- [A radio or checkbox `value` written through a signal becomes a spread
  the generator does not see as `value`] → it is compared as `on`; rare,
  noted here only.
