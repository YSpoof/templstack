## Why

A form without `ui.Action` writes the page's path and query into its `action`.
In a layout that address was part of the frame digest, so every navigation
under a layout with such a form (a sign-out button in a header) replaced the
body and started the layout's `State` again.

## What Changes

- The frame digest leaves out the value of the `action` of a form without
  `ui.Action`, for a page that names its visitor and for one that does not.
  That the form has the attribute, and everything else of it, counts.
- After every navigation in place, and after a change of URL state that
  rewrites the address, the runtime writes each such form's `action` for the
  address shown, as the server would, forms in the region, in kept elements,
  in templates and in open shadow trees included.
- An action a script wrote, a form with `ui.Action` and a form without the
  framework's marker are left alone.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: ADDED "The frame leaves out the address in a form's
  action".
- `forms`: ADDED "A form's action follows the address shown".

## Impact

`internal/render/live.go` (`CutsAddress`), `rx/ref/form.go` (`FormRef`),
`browser/formMarker.js` (`addressForms`, `noteForm`), `browser/formAction.js`
(`formQuery`), `browser/navigatePage.js`, `browser/urlState.js`,
`browser/runtime.js`, `browser/keepPage.js`, `browser/navigateApi.js`,
`browser/form.js`, `browser/current.js` (`shownUrl`), `browser/dom.js`,
`internal/browsercases/account`, `docs/forms.md`, `docs/layouts.md`,
`docs/urlstate.md`. Specification only: no code is changed here.
