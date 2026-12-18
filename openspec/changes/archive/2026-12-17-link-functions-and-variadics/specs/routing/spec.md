# Spec Delta

## MODIFIED Requirements

### Requirement: Link values escaped and checked
A link function SHALL return the component package's `SafeURL` holding a
path that starts with `/`, every segment escaped as a URL path segment. It
SHALL panic, naming the function and the parameter, for a value the page's
handler refuses: a `string` or rest value that is empty, `.` or `..`, or
holds `/`, `\` or a NUL byte; a named type whose `MarshalText` fails or gives
an empty text, `.`, `..` or `/`, or a text its `UnmarshalText` refuses. Its
doc comment SHALL say so. The message of a panic for a `string` or rest value
SHALL show the value escaped as a path segment and say so, `UsersUserLikes:
parameter user is "a%2Fb" (escaped), which names no page: a value may not be
empty, . or .., or hold /, \ or a NUL byte`, and that of a path a more specific
route or the framework's files serve SHALL show the escaped path, so that the
browser, which runs the links of `string`, `int` and rest parameters, writes the
same message.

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
