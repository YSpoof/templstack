# Tasks

- [x] 1 The default document writes `<html lang="en-US">` (`ui` `TestDocument`, `TestDocumentLang`)
- [x] 2 `ui.Lang(tag)` sets the language, `ui.Lang("")` restores the default (`ui` `TestDocumentLang`)
- [x] 3 A tag outside the form panics naming it; valid tags are accepted (`ui` `TestLangInvalid`)
- [x] 4 A page under a layout of its own is untouched; the frame digest counts the `lang`, the head digest does not (`ui` `TestLangAndLayouts`)
- [x] 5 Tests and the requirement text expect the default's `lang` (`ui` `TestDocumentRefusesADocument`, `TestDocumentStyles`)
- [x] 6 Documentation: `docs/layouts.md`
