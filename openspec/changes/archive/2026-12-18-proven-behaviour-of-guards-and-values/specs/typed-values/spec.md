## MODIFIED Requirements

### Requirement: File fields do not travel
A field of type `*multipart.FileHeader`, `[]*multipart.FileHeader`,
`ui.StoredFile` or `[]ui.StoredFile` SHALL be left out of a struct's
descriptor, encoding and decoding, at any depth and for every struct, by one
predicate: the struct travels with its other fields, and a struct whose every
field is left out is the empty struct. The browser has no value for a file and
a form never gives one back. Decoding SHALL give a left-out field its zero
value, and an object that carries one SHALL be refused as strictly as any
unknown field (`unknown field "Cover"`). A sensitive field of the same struct
SHALL stay in the descriptor and travel blank, as before. A field left out
SHALL be left out at every depth: in a nested struct and in the elements of a
slice of structs.

#### Scenario: Descriptor, encoding and decoding
- **WHEN** a struct with `Title`, a sensitive `Secret`, a file field, a slice of them, a stored file field, a slice of them and a nested struct holding a stored file field is described, encoded for the browser and decoded back
- **THEN** the descriptor is `{Title:t,Secret:t,Album:{}}`, the encoding is `{"Title":"t","Secret":"","Album":{}}`, the decoding is the struct with `Title` alone, and an object that also carries `Cover` is refused with `unknown field "Cover"` (`internal/render` `TestLeftOutFieldsDoNotTravel`)

#### Scenario: Nested and in a slice
- **WHEN** a struct holding a file field and a stored file field two levels down, and a slice of structs whose elements hold a slice of files and a stored file field, is described, encoded and decoded
- **THEN** the descriptor is `{Name:t,Outer:{Inner:{Label:t}},Rows:[{Note:t}]}`, the encoding holds `Name`, `Label` and the `Note` of each row alone, and the decoding gives the value back with those fields (`internal/render` `TestLeftOutNestedFieldsDoNotTravel`)

#### Scenario: The decoder refuses a left-out field
- **WHEN** a value that carries a left-out field is decoded: a file two levels down, a stored file two levels down, a slice of files in a row, a stored file in the second row
- **THEN** each is refused with the path of the field, `field Outer: field Inner: unknown field "Photo"`, `field Outer: field Inner: unknown field "Back"`, `field Rows: element 0: unknown field "Files"` and `field Rows: element 1: unknown field "Cover"` (`internal/render` `TestLeftOutNestedFieldsDoNotTravel`)
