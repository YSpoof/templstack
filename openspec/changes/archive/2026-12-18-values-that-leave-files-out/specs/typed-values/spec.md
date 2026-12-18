## ADDED Requirements

### Requirement: File fields do not travel
A field of type `*multipart.FileHeader`, `[]*multipart.FileHeader`,
`ui.StoredFile` or `[]ui.StoredFile` SHALL be left out of a struct's
descriptor, encoding and decoding, at any depth and for every struct, by one
predicate: the struct travels with its other fields, and a struct whose every
field is left out is the empty struct. The browser has no value for a file and
a form never gives one back. Decoding SHALL give a left-out field its zero
value, and an object that carries one SHALL be refused as strictly as any
unknown field (`unknown field "Cover"`). A sensitive field of the same struct
SHALL stay in the descriptor and travel blank, as before.

#### Scenario: Descriptor, encoding and decoding
- **WHEN** a struct with `Title`, a sensitive `Secret`, a file field, a slice of them, a stored file field, a slice of them and a nested struct holding a stored file field is described, encoded for the browser and decoded back
- **THEN** the descriptor is `{Title:t,Secret:t,Album:{}}`, the encoding is `{"Title":"t","Secret":"","Album":{}}`, the decoding is the struct with `Title` alone, and an object that also carries `Cover` is refused with `unknown field "Cover"` (`internal/render` `TestLeftOutFieldsDoNotTravel`)
