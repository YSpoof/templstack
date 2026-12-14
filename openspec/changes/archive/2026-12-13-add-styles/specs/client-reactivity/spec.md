# Spec Delta

## MODIFIED Requirements

### Requirement: Class names
A class name in `Class`, static or toggled, SHALL consist of one or more
printable ASCII characters (`0x21` to `0x7E`) other than `"`, `'`, `` ` ``,
`\` and `<`; it MAY start with a digit. White space, control characters
and non-ASCII characters SHALL be refused. The generator, the server and
the browser SHALL apply the same rule, pinned by one shared table. A toggled
name that also appears in the static part SHALL be an error.

#### Scenario: Utility class
- **WHEN** a template writes `Class("card", "md:w-1/2", wide.Get())`
- **THEN** the page renders and the class follows the signal

#### Scenario: Tailwind variants and arbitrary values
- **WHEN** a template toggles each of `2xl:flex`, `data-[state=open]:block`, `bg-[#fff]`, `w-[calc(100%-1rem)]`, `!p-4`, `*:p-2`, `@md:flex` and `[&>p]:mt-2`
- **THEN** the page renders and each class follows its signal in the browser

#### Scenario: Name starting with a digit
- **WHEN** a template toggles the class `9lives`
- **THEN** the page renders and the class follows the signal

#### Scenario: Refused characters
- **WHEN** a template toggles a class name holding a space, a tab, `"`, `'`, `` ` ``, `\`, `<` or `é`
- **THEN** the toggle is refused with an error

#### Scenario: Every added character survives the marker
- **WHEN** a toggle of a name holding any one of `! # $ & ( ) * + , ; = > ? @ ^ { | } ~` is rendered and bound
- **THEN** the browser reads the same name from the marker and toggles exactly that class

#### Scenario: Toggle repeats a static class
- **WHEN** a template writes `Class("card active", "active", on.Get())`
- **THEN** the toggle is refused with an error
