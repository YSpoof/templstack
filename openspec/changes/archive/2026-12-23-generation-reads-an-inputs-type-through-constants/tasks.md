## 1. Reading a type

- [x] 1.1 A type is followed through constants, functions and methods of the package, locals and conditions in the tag (`internal/templgen` `TestLiteralTypes`)
- [x] 1.2 A component's parameter is followed to the call, also of an exported component or one used as a value, and not one the component sets (`internal/templgen` `TestLiteralTypes`, `TestLiteralParameterSetToItself`)
- [x] 1.3 Attributes written there, held in a local, grown by keys, returned or joined are followed; without a `type` they leave the tag's own (`internal/templgen` `TestLiteralTypes`)
- [x] 1.4 Methods, bindings, components that render themselves and other holders of a map leave a value uncertain (`internal/templgen` `TestLiteralTypes`)
- [x] 1.5 What only some builds compile is uncertain (`internal/templgen` `TestLiteralTypesOfOtherBuilds`)
- [x] 1.6 The first `name` and `type` in render order count, character references of constants decoded (`internal/templgen` `TestLiteralTypes`)
- [x] 1.7 A password seen registers the names seen, and what that does not cover withholds the values (`internal/templgen` `TestLiteralTypes`, `TestLiteralPasswords`)
- [x] 1.8 On a page, a type a function gives withholds nothing (`internal/templgen/pagetest` `TestLiteralPasswordsWithheld`, `pagetest.typed`)
- [x] 1.9 What a component that renders itself passes within its cycle is a guess, for the type and the name (`internal/templgen` `TestLiteralTypes`)
- [x] 1.10 A path of `f.Field` on a password input that is only a guess is registered and withholds (`internal/templgen` `TestLiteralTypesOfOtherBuilds`)

## 2. The notes

- [x] 2.1 Both notes say first what a visitor sees (`internal/templgen` `TestWithheldNoteText`, `TestWithheldNoteGeneric`; `cmd/templstack` `TestWithheldValuesNote`)
- [x] 2.2 Where values are withheld, the server's HTML still shows what was typed (`internal/templgen/pagetest` `TestLiteralPasswordsWithheld`, `pagetest.loose`)

## 3. Docs

- [x] 3.1 `docs/formfields.md` ("A password input written by hand") and `docs/securityforms.md`: no test, read against the code
