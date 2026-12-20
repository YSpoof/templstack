# Tasks

- [x] 1 A generic component's `BindAt` over rows of a type parameter builds, through a component that passes its parameters on and through one of another package generic over the key (`TestGenericBindAt`, page `Home`)
- [x] 2 A field the generator cannot follow builds and is left to the render (`TestGenericBindAt`, page `Named`)
- [x] 3 Each call is checked by its row type, with `BindAt`'s messages prefixed by the call: misspelt field, `Key`, a field of another type, through a component that passes the field on, a row with no `Key`, rows that are not a slice of structs, a key of another type, a constant field in the component, a call with the rows in options (`TestErrors`, case `genericbindat`)
- [x] 4 Rows read from a struct of options stop the block with the message of `stopRowsTypeParam` (`TestGenericBindAt`, page `Opts`)
- [x] 5 One generic input over two row types and an `int` and a `string` key renders in the browser as on the server (`TestSiblingSteps`, case `GenericRows`)
- [x] 6 Documentation: `docs/bindings.md` "A field of a row, by key", `docs/structure.md`
