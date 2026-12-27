## MODIFIED Requirements

### Requirement: Link values escaped and checked
A link function SHALL return the component package's `SafeURL` holding a path
that starts with `/`, every segment escaped as a URL path segment. It SHALL
panic, naming the function and the parameter, for a value the page's handler
refuses: a `string`, optional or rest value that is empty, `.` or `..`, holds
`/`, `\` or a NUL byte, or is not valid UTF-8, or in the browser holds a lone
surrogate; a named type whose `MarshalText` fails or gives an empty
text, `.`, `..` or `/`, or a text its `UnmarshalText` refuses. A named type's
text SHALL NOT be refused for its bytes: the link escapes them and the page
hands them to `UnmarshalText` unchanged. Its doc comment SHALL say so. A link
SHALL check and escape its values in time linear in their length, in Go and in
the browser. The
message of a panic for a `string` or rest value SHALL show the value escaped
as a path segment and say so, `UsersUserLikes: parameter user is "a%2Fb"
(escaped), which names no page: a value may not be empty, . or .., hold /, \
or a NUL byte, or be text that is not valid UTF-8`, and that of a path a more specific route or the framework's
files serve SHALL show the escaped path, so that the browser, which runs the
links of `string`, `int` and rest parameters, writes the same message.

#### Scenario: Escaped value
- **WHEN** `UsersUserLikes("a b?#%é")` is called
- **THEN** it returns `/users/a%20b%3F%23%25%C3%A9/likes`

#### Scenario: Refused value
- **WHEN** `UsersUserLikes("a/b")` is called
- **THEN** it panics with a message naming `UsersUserLikes` and `user`

#### Scenario: The value escaped in the message
- **WHEN** `UsersUserLikes` is called with `""`, `.`, `..`, `a/b`, `a\b` and `a` with a NUL byte inside, and `Files("a", "")` and `ApiItemsItem("a", "x/y")` with a rest value the page refuses
- **THEN** the messages read `UsersUserLikes: parameter user is "a%2Fb" (escaped), which names no page`, `... "a%5Cb" (escaped) ...`, `... "a%00b" (escaped) ...`, `Files: parameter path is "" (escaped) ...` and `ApiItemsItem: parameter rest is "x%2Fy" (escaped) ...` (`internal/routes/handlertest` `TestLinkPanics`, `TestLinkOKs`)

#### Scenario: Text the type does not read back
- **WHEN** `TagsTag(tags.Name(s))` is called with a 21-byte `s`, which `Name`'s `UnmarshalText` refuses
- **THEN** it panics with a message naming `TagsTag` and `name`

#### Scenario: Slash alone
- **WHEN** `TagsTag(tags.Name("/"))` is called
- **THEN** it panics with a message naming `TagsTag` and `name`

#### Scenario: A value that is not UTF-8
- **WHEN** a link of a `string`, an optional `string` or a rest parameter is given `"a\xffb"`, and then `"é\uFFFD"`
- **THEN** the first panics with a message that shows `"a%FFb" (escaped)` and its `OK` companion reports `false`, and the second is linked as `%C3%A9%EF%BF%BD` (`internal/routes/handlertest` `TestLinkOfInvalidUTF8`)

#### Scenario: A lone surrogate in the browser
- **WHEN** the translated links of a `string`, an optional `string` and a rest parameter are given a string with a lone surrogate
- **THEN** each throws the panic of the Go link for bytes that are not UTF-8, the value escaped as `%EF%BF%BD` (`internal/transpile` `TestLinksRunNotUTF8`)

#### Scenario: A long value
- **WHEN** a link of a `string` parameter is given 1 MiB of text, text full of U+FFFD and text whose last byte is not valid UTF-8, in Go, and in the browser the same with a lone surrogate at the end and one beside U+FFFD
- **THEN** each is checked within the test's time bound, the valid ones are linked alike on both sides and the others are refused (`internal/routes/handlertest` `TestLinkOfLongText`; `internal/transpile` `TestLinksRunLong`)
