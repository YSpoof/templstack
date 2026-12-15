## 1. Server

- [x] 1.1 `render.ValidFormKey`, `render.FormKeyOf`, `FormOutcome.Key`, `FormOutcomeOf(ctx, name, key)`, `FormAction` with the key, `WithoutFormQuery` dropping `_key` (`internal/render/form.go`)
- [x] 1.2 `Form[T].At`, the key in the form value, `cx.FormKey()` (`ui/form.go`)
- [x] 1.3 The 400 for a bad `_key`, the outcome with the key (`ui/formserve.go`)
- [x] 1.4 Marker, capture and table forms of an instance (`rx/ref/form.go`, `internal/render/payload.go`, `table.go`, `tableread.go`)
- [x] 1.5 Go tests: `At` panics, the action, the 400, the outcome on its instance only, the wire forms, keyless goldens unchanged

## 2. Browser

- [x] 2.1 `signalTable.js`: keyed form entries, uniqueness per name and key, the reference `[NAME, KEY]`
- [x] 2.2 `form.js`: the keyed marker, state per name and key, `_key` in the URL
- [x] 2.3 Shared data `signaltable.json`; node tests of two instances

## 3. Tools and tests

- [x] 3.1 `uitest.Client.Submit` with an instance; test
- [x] 3.2 Generator and transpile: an instance as receiver and capture (golden), `At` in an expression rejected with a hint
- [x] 3.3 Chrome end-to-end test: three rows, errors and busy on one row, two rows at once, the same without JavaScript

## 4. Example and docs

- [x] 4.1 Example with rows that each hold an instance; README
- [x] 4.2 `docs/forms.md` "One form, many instances"; `docs/reference.md`
