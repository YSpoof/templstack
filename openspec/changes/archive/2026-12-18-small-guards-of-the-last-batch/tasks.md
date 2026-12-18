# Tasks

- [x] 1.1 A bare `aria-NAME` warns, not another bare attribute: `TestAriaStateBare` (`internal/templgen/ariastatesbare_test.go`)
- [x] 1.2 A `templ.Attributes` literal with an `aria-*` key of a bool value, in a spread or a component call, the three messages: `TestAriaStateLiteral`
- [x] 1.3 What is not read (a variable, a call, a string value, other keys, computed keys): `TestAriaStateKnownLimits` (`ariastateslimits_test.go`)
- [x] 2.1 `uitest.Client.DirectHook`, each hook, for the plain client, another viewer and the owner: `TestDirectHook` (`ui/uitest/directhook_test.go`, fixture `ownedup`)
- [x] 2.2 `DirectHook` misuse fails the test: `TestDirectHookMisuse`
- [x] 3.1 A second `ui.ErrorPage` call writes nothing and logs one warning: `TestErrorPageCalledTwice` (`ui/errorpagemisuse_test.go`); a call after the middleware wrote: `TestErrorPageAfterTheMiddlewareWrote`
- [x] 4.1 `docs/templates.md`; `openspec validate --all --strict`
