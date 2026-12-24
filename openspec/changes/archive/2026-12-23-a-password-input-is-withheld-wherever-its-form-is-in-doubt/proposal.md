## Why

The render-time scan for password inputs placed each input in one form by its
own reading of the markup. A browser places it elsewhere in malformed or
foreign content (a form in a form, a form's tag in an `svg`, a `noscript`
without scripting), so the text of a password could travel to the page for a
form the scan misread. The development warning of an `Again` alone was also
logged in production.

## What Changes

- The scan reads the page with scripting and without, and cuts comments,
  declarations, tags, names and attributes as the HTML parser does, in time
  linear in the page. A page it cannot read to its end carries no outcome. The
  head digest's scan and `ui.Head` read a leading `=`, comments and raw text
  alike.
- Inside a form, a formatting element, an `svg` or a `math`, what is not closed
  in order puts the page's forms in doubt, and so does an element that may
  leave a marker among the parser's formatting elements.
- On a page whose forms a browser may read otherwise, every password input
  withholds from every form. What both read alike stays per form.
- The warning of an `Again` alone answered in place is a development notice.
- Specified what was built without a scenario: values kept past the time limit
  and dropped by an upload hook's 422, a local holding `f.Values`, the panic of
  a late `gen.WithholdValues`, the notes of `templstack dev`, an input that
  cannot be encoded, a field no control shows after `Again`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `forms`: MODIFIED "Showing the form again", "The browser renders a failed
  submission as the server's page does", "The outcome of a failed submission in
  the page's table", "An input the generator cannot read keeps a form's values
  off the page", "A password input found in the rendered page is left out" and
  "Development tells of a value that travels without a control".
- `client-navigation`: MODIFIED "Which meta and link elements count".

## Impact

`internal/render` (`passwordscan.go`, `passwordnest.go`, `markerparse.go`,
`tableplace.go`), `ui` (`form.go`, `formserve.go`, `head.go`, `pagehead.go`), `docs/formfields.md`, `docs/formsbrowser.md`. On a page whose
forms are in doubt, a text field that shares a name with a password input of
another form is blank after a 422 where the browser renders it, and the
development notice of a value without a control is not reliable there.
