## MODIFIED Requirements

### Requirement: A password input written by hand is sensitive
An `<input>` written inside the element that spreads `f.Attrs()`, in a branch
or a loop, among the children given to a component, or in a component of the
same package that it calls, whose parameters are followed to the call, whose
`type` generation sees to be `password` among its values ("What a hand-written
input registers and withholds"), the word in any case and with outer spaces,
SHALL register every `name` generation sees for it by the form's input type as
a password input written with `Field` is ("A password input is never given
back"): the field is sensitive in every form of that input. A `name` is a
constant, `f.Name` with constant parts (a row's field with its index), or a
component's parameter given one. A name that is no field of the input, an input
without a name, one outside the form's element and one in which generation sees
no `password` SHALL register nothing. A component of another package, also one
placed in the form, a method component, a component rendered as a value, what
another build compiles in place of a component's file, children given to a
component that writes the `<form>` itself, a shard inside the form and raw HTML
are not followed: the page's scan and the runtime cover a password input the
page renders. Where the generated code cannot name the form's input type
(generic, declared in a function, unexported in another package), nothing SHALL
be registered or withheld, `templstack generate` SHALL print a note that names
`ui.Sensitive`, and no block or view SHALL stop for the hand-written input, also
through a generic form helper; `f.Field` of a password input stops as before.

#### Scenario: What registers
- **WHEN** templates write password inputs by hand with a constant name, in a branch, with a type or a name that a condition chooses, in a loop by `f.Name`, in a component of the package, among a component's children, in two forms, in a generic form's component, and beside a spread or a bound `type` after a written `type="password"`, and others outside the form, of another type, without a name or with a name that is no field
- **THEN** each file registers the former's paths under its form's input type and none of the latter's (`internal/templgen` `TestLiteralPasswords`)

#### Scenario: A password among the values generation follows
- **WHEN** an input `Pin` takes `password`, in capitals or with outer spaces, among its types from a literal spread, one that writes its name too, a function, a local, a key added to attributes, attributes in a local or returned by a function, a closure that sets a function's local, or a component's parameter, also beside a spread of `f.Field`
- **THEN** each file registers `Pin`, withholds nothing and has no note (`internal/templgen` `TestLiteralTypes`, the rows `a literal's password`, `a literal's name and password`, `a function that may be password`, `a local that may be password`, `a closure sets the result`, `a component's password`, `attributes in a local, a password`, `a password added`, `attributes two returns give`, `attributes of one, a password`, `a password beside Field`)

#### Scenario: Nowhere in the 422 page
- **WHEN** a page whose form writes `Pin` by hand, rows' `Pin` through a component and `Hidden` in a closed block fails on a document submission with `hunter2` in each, with the default
- **THEN** the page holds no `hunter2`, member `o` holds the other values, and the descriptor lists `Hidden`, `Pin` and `Users.Pin` as sensitive (`internal/templgen/pagetest` `TestLiteralPasswordsWithheld`, the form `pagetest.literal`)

#### Scenario: An input type that cannot be named
- **WHEN** a form of a generic input type writes password inputs by hand, with constant names or a computed one, itself or through a generic form's component
- **THEN** nothing is registered or withheld and one note at each says that it cannot be registered, names the input type and `ui.Sensitive` (`internal/templgen` `TestLiteralPasswords`, the rows `an input type without a name`, `a computed name there`, `a generic form's, of such a type`)

#### Scenario: A block that calls such a form
- **WHEN** a block calls a generic form with a hand-written password input, with a form of a named input type and with one of a generic type
- **THEN** generation gives no warning of a stopped block for either (`internal/templgen` `TestLiteralPasswordOfUnnamedTypeBuilds`)

### Requirement: An input the generator cannot read keeps a form's values off the page
Where an `<input>` in a form's element, read as above, may be a password input
that registering does not cover ("What a hand-written input registers and
withholds": a computed name, a type generation cannot read for certain with no
`password` read for certain, attributes passed in, a computed attribute name;
what the tag writes after a `name` and a `type` that are settled does not
count), the generated file SHALL withhold the values of every form of that input type
(`gen.WithholdValues`): the page of a failed submission SHALL carry no `o` for
them, also while the browser renders views, so the browser renders the initial
values again. The answer in place SHALL still carry `o`, without the fields
the runtime names. `templstack generate` SHALL print a note at each such
input, changing neither the exit status nor the other output; `templstack dev`
SHALL print a package's notes on its first generation and then only when they
differ from the last generation's. A registration
after `ui.Assets` ran, or of a value that is no nil pointer, SHALL panic. A form
whose input type the generated code cannot name has nothing to withhold by ("A
password input written by hand is sensitive").

#### Scenario: What withholds
- **WHEN** a form writes a password input with a computed name, an input whose type comes from another package's function, a reactive type alone, attributes passed in that write `type="password"`, attributes beside `Field` whose `type` cannot be followed, or a computed attribute name, and others whose written attributes settle a type other than password
- **THEN** the first ones generate `WithholdValues` for the input type with one note at each input, the attributes passed in also registering the input's name, and the others neither (`internal/templgen` `TestLiteralPasswords`)

#### Scenario: The note
- **WHEN** `templstack generate` reads a form with a password input of a computed name, and another package with a constant one
- **THEN** the exit status is 0 and standard error holds one note, at the input, which says first that the browser shows the form's initial values, not what was typed (`cmd/templstack` `TestWithheldValuesNote`)

#### Scenario: The page and the answer in place
- **WHEN** a form of a withheld input type fails on a document submission while the browser renders views, and in place with the header `1 Pin`, and another form fails too
- **THEN** the first page has no `o` and no password, the other form's page has `o`, the answer in place has `o` without `Pin`'s text, and a value that is no nil pointer panics (`ui` `TestWithheldValues`; that the runtime names the control: `browser` `form.values.test.mjs`, `a submission asks for the values and names the password controls the form's list does not`)

#### Scenario: A name known at run time, in a closed block
- **WHEN** a page's form has, in a closed block, a password input whose name a function gives, and fails with the default
- **THEN** the page holds neither the password nor `o`, and its HTML still shows the typed email and its error (`internal/templgen/pagetest` `TestLiteralPasswordsWithheld`, the form `pagetest.loose`)

#### Scenario: The note in development
- **WHEN** `templstack dev` generates a package with such an input, generates it again unchanged, then after a second such input, then unchanged
- **THEN** the four generations print one note, none, two notes and none (`cmd/templstack` `TestWithheldValuesNoteOncePerDevRerun`)

#### Scenario: A registration after the start
- **WHEN** `gen.WithholdValues` runs after `ui.Assets` ran
- **THEN** it panics with `ui: gen.WithholdValues after ui.Assets: the generated code calls it from init, before the program serves` (`ui` `TestWithholdValuesAfterStart`)

## ADDED Requirements

### Requirement: Generation reads a hand-written input's type through constants
For an `<input>` in a form's element, read as "A password input written by hand
is sensitive" states, generation SHALL take as the input's types every value
its `type` may have, and SHALL follow to them: a constant in the tag; `if`
attributes in the tag, each branch; a constant expression; a call of a function
or method of the same package, through every `return`; a local variable of the
template or function, through its declaration and all its assignments; and a
parameter of a component called in the form, to the argument of that
`@comp(args)` call, also for a component that is exported or also used as a
value. The attributes spread on the input SHALL be followed the same way: a
`templ.Attributes` literal or one of an unnamed map type; a local variable that
holds them, with the keys added to it; a function of the package that returns
such; and `Join` of them.

A value SHALL be read for certain only where it is of the type `string` or an
untyped constant, is the same in every build (no function and no constant of a
file with build constraints), and is not the parameter of a component that
renders itself. A parameter is read for certain only where it is a `string`
passed on its own that the component never sets; the parameters of the
component that writes the form are not read. Where all values are read for
certain and none is `password`, compared without case and outer spaces, the
input SHALL be no password input: nothing registered, nothing withheld, no
note. Attributes that hold no `type` key SHALL leave the tag's own `type` in
force, and an input without one is a text input.

Only types are followed through functions and local variables: a `name` SHALL
be read only as a constant, as `f.Name` with constant parts, or through a
component's parameter. The registration is generated code: after an edit of a
function, a constant or a component that generation follows, `templstack
generate` has to run again. Of a type declared per build (an alias that each of
two constrained files declares) generation reads the methods of the build it
runs for, and another build may give another `type`.

#### Scenario: A constant, a function, a method
- **WHEN** an input's type is a constant of a literal spread, a string type of its own converted to `string`, a function, one that calls others, a function's local, a method, an embedded or a generic type's method, or a condition in the tag between a constant and a function, none of them `password`
- **THEN** nothing is registered or withheld and there is no note (`internal/templgen` `TestLiteralTypes`, the rows `the report's`, `a literal's constant`, `such a constant as a string`, `a function`, `a function that calls others`, `a function's local`, `a method`, `an embedded method`, `a generic method`, `a condition in the tag`)

#### Scenario: A local variable
- **WHEN** an input's type is a local of the template, set once more in a branch, with a constant or with a function of the package
- **THEN** nothing is registered or withheld and there is no note (`internal/templgen` `TestLiteralTypes`, the rows `a local`, `a local of a function`)

#### Scenario: A component's parameter
- **WHEN** the form calls a component that writes `type={ typ }` with a function that returns no `password`, and with one that may return it
- **THEN** the first registers nothing and the second registers the input's name, neither withholds (`internal/templgen` `TestLiteralTypes`, the rows `a component's`, `a component's password`)

#### Scenario: An exported component, or one also used as a value
- **WHEN** the form calls, with `text`, a component that is exported, also held in a variable, passed on or used as a function value, and only renders such a value
- **THEN** nothing is registered or withheld (`internal/templgen` `TestLiteralTypes`, the rows `an exported component's`, `the report's, in an exported component`, `a component also in a variable`, `a component also passed on`, `a component also a function value`, `a component only in a variable`; `TestLiteralTypesOfOtherBuilds`, the rows `a component a Go file does not call`, `a component a Go file calls`)

#### Scenario: A password passed to such a component
- **WHEN** the form calls an exported component, or one also used as a value, with `password`
- **THEN** the input's name is registered and nothing is withheld (`internal/templgen` `TestLiteralTypes`, the rows `an exported component's password`, `a password of one also a value`)

#### Scenario: Attributes held, returned or joined
- **WHEN** the spread attributes are a local, spread on two inputs, a local with a `type` key added, returned by a function, built up by a function, a local of `templ.Attributes` given an unnamed map, or two of them joined, none with `password`
- **THEN** nothing is registered or withheld and there is no note (`internal/templgen` `TestLiteralTypes`, the rows `attributes in a local`, `a key added`, `attributes of a function`, `attributes a function grows`, `a map literal`, `attributes joined`, `beside Field`)

#### Scenario: Attributes without a type
- **WHEN** an input's spread attributes hold no `type`, with no `type` in the tag, and with `type="password"` written after the spread
- **THEN** the first is a text input, the second registers its name, and neither withholds (`internal/templgen` `TestLiteralTypes`, the rows `no type in them`, `no type in them, the tag's own`)

#### Scenario: Constants of every build
- **WHEN** an input's type is a constant declared from another, or repeated in its group, another package's constant written as a literal, or a constant of the component
- **THEN** the values are not withheld and there is no note (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `constants of every build`, `another package's constant`, `a constant of the component`)

#### Scenario: A page with a type a function gives
- **WHEN** a page's form writes an input with `{ templ.Attributes{"type": dateType(false)}... }`, `dateType` returning `date` or `text`, and fails on a document submission with the default
- **THEN** member `o` holds the other values and the descriptor lists no sensitive field (`internal/templgen/pagetest` `TestLiteralPasswordsWithheld`, the form `pagetest.typed`)

### Requirement: A type generation cannot follow may be a password's
An input's `type` SHALL count as one generation cannot read for certain, and so
as one that may be `password`, when any value it may have cannot be followed or
is not certain, among them: another package's function; a function literal or
an interface's method; a function that calls itself or names its result; a
parameter of a Go function; a package variable; a field; a variable set from
several results, by an operator such as `+=` or by a `range`; a variable whose
address is taken or that has a method called on it; a value computed at run
time; a parameter of a component that the component sets, that takes `...`, of
the component that writes the form, or of a component that renders itself,
directly, as a value or through other functions of the package; attributes
passed to a component; a key that is no constant, or whose value cannot be
followed; a map that another variable or function also holds; attributes of any
other type than `templ.Attributes` or an unnamed map, which list their own,
`templ.OrderedAttributes` among them; a value of a string type of its own, which
templ prints by its `String` method; a function or a constant of a file that
only some builds compile, and a constant of another package declared from other
constants; and a `type` bound to a signal with `Attr` or `Attrs`, whatever the
tag writes first. A `name` bound so is not read for certain either. What
generation sees of such a value is a guess. For a component that renders
itself, directly or through other functions of the package, the arguments that
the calls within that cycle give its parameters SHALL be guesses too, for the
`type` and for the `name`.

#### Scenario: Functions that cannot be followed
- **WHEN** an input's type comes from a function that calls itself, one with a named result, a function literal, a parameter of a function, another package's function or an interface's method
- **THEN** the form's values are withheld, nothing is registered and there is a note (`internal/templgen` `TestLiteralTypes`, the rows `a function that calls itself`, `a named result`, `a function literal`, `a parameter of a function`, `another package's`, `an interface's method`)

#### Scenario: Variables that cannot be followed
- **WHEN** an input's type is a package variable, a field, a local of two results, one added to with `+=`, one set through its address or by a pointer method, a `range`'s, a local a `range` sets, or a local set from a call with itself
- **THEN** the form's values are withheld, nothing is registered and there is a note (`internal/templgen` `TestLiteralTypes`, the rows `a package variable`, `a field`, `a local of two results`, `a local added to`, `a local by its address`, `a local by a pointer method`, `a range's`, `a local a range sets`, `a local set from itself`)

#### Scenario: Parameters that are not read
- **WHEN** a component sets its `typ` parameter, to a computed value, to a constant or to itself, takes `...`, or the component that writes the form takes the type as its own parameter
- **THEN** the form's values are withheld and there is a note (`internal/templgen` `TestLiteralTypes`, the rows `a component's, set there`, `a component's parameter set`, `a component's arguments`, `a form component's own parameter`; `TestLiteralParameterSetToItself`)

#### Scenario: A component that renders itself
- **WHEN** the form calls, with `text`, a component that calls itself and never passes `password`
- **THEN** the form's values are withheld, nothing is registered and there is a note (`internal/templgen` `TestLiteralTypes`, the row `one that never passes a password`)

#### Scenario: What a component passes itself
- **WHEN** the form calls, with `text`, a component that calls itself, two that call one another, entered from either of them, one that renders itself as a value, or one that a helper function renders in it, and within that cycle `password` is passed as the type, also beside another `name`
- **THEN** each name seen is registered and the form's values are withheld with a note (`internal/templgen` `TestLiteralTypes`, the rows `a component that calls itself`, `two components that call another`, `a password two pass on`, `a password two pass on, from the other`, `a component that renders itself as a value`, `a component that a helper renders in it`, `a name one passes itself`)

#### Scenario: Attributes that cannot be followed
- **WHEN** an input's attributes get a key from a package variable or a key that is no constant, are held by another variable too, passed to a function, copied into, deleted from, cloned, passed to a component, are `templ.OrderedAttributes`, or give `type` a number, a bool or a pair
- **THEN** the form's values are withheld, nothing is registered and there is a note (`internal/templgen` `TestLiteralTypes`, the rows `a key added that is not constant`, `a key not constant added`, `attributes another name holds`, `attributes passed on`, `attributes copied into`, `attributes deleted from`, `attributes cloned`, `attributes passed in`, `attributes in order`, `a number`, `a bool`, `a pair`)

#### Scenario: Types that print or list themselves
- **WHEN** an input's type or name is a value of a string type with a `String` method, or its attributes are a map type with methods, also in a local, returned by a function or behind an interface
- **THEN** the form's values are withheld, nothing is registered and there is a note (`internal/templgen` `TestLiteralTypes`, the rows `a string type that prints itself`, `such a constant`, `such a function`, `such a component's`, `such a type in a map`, `such a name`, `a map that lists itself`, `such a map in a local`, `such a map of a function`, `such a map of a map literal`, `such a map behind an interface`)

#### Scenario: A bound type
- **WHEN** an input writes `type="text"` and then binds `type` to a signal with `Attr`, `Attrs` or `Join`
- **THEN** the form's values are withheld, nothing is registered and there is a note (`internal/templgen` `TestLiteralTypes`, the rows `a type bound after the tag's own`, `one of Attrs`, `one joined`)

#### Scenario: What only some builds compile
- **WHEN** an input's type is a function of a file for one system or with a build constraint, a constant of such a file, a constant that rests on it, or another package's constant declared from other constants
- **THEN** the form's values are withheld and there is a note (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `a function of a system's file`, `a function of a tagged file`, `a constant of a tagged file`, `a constant that rests on it`, `another package's, of others`)

#### Scenario: A name a function gives
- **WHEN** a password input's `name` is a call of a function of the package that returns a constant
- **THEN** the name is not followed: nothing is registered and the form's values are withheld with a note (`internal/templgen` `TestLiteralPasswords`, the row `a computed name`)

### Requirement: An input's name and type are the first that the tag writes
The `name` and the `type` of a hand-written input SHALL be the first of each
that the tag writes, in the order templ renders them, attribute names in any
case: constant attributes, their character references decoded; the keys of a
spread `templ.Attributes`, sorted; and the `name` of `f.Field` where it is
spread. What templ escapes, a value of an expression or of a spread, SHALL NOT
be decoded. One that is written only under a condition, or that may come from
one of several attributes, SHALL NOT settle it: a later one counts too.
Attributes that generation cannot read, and a key that is no constant, before
the first MAY carry either. A `name` or a `type` bound to a signal SHALL count
as not read whatever the tag wrote before it.

#### Scenario: The tag and a spread
- **WHEN** a spread writes `type` or `name` before, and after, the tag's own
- **THEN** the one written first counts (`internal/templgen` `TestLiteralTypes`, the rows `a password before the tag's type`, `a password after the tag's type`, `a text before the tag's password`, `a name before the tag's own`, `a name after the tag's own`)

#### Scenario: The keys of one spread
- **WHEN** a spread holds `name` and `NAME`, `TYPE` and `nAmE`, or `name` beside a key that is no constant
- **THEN** the first by the sorted keys counts, names are matched in any case, and the last registers `Pin` and withholds (`internal/templgen` `TestLiteralTypes`, the rows `two names of one spread`, `keys of any case`, `a name beside a key not constant`)

#### Scenario: Where f.Field is spread
- **WHEN** attributes with a `name` are spread before, and after, `f.Field` on a password input
- **THEN** before it both names are registered, the spread's and `Field`'s, and after it `Field`'s alone (`internal/templgen` `TestLiteralTypes`, the rows `a name before Field`, `a name in a local before Field`, `a name after Field`, `a name in a local after Field`)

#### Scenario: Attributes that cannot be read, beside f.Field
- **WHEN** attributes that generation cannot read are spread before, and after, `f.Field` on a password input
- **THEN** `Pin` is registered for both, and only the first withholds the values (`internal/templgen` `TestLiteralTypes`, the rows `unreadable attributes before Field`, `unreadable attributes after Field`)

#### Scenario: One that may be there
- **WHEN** a key `name` is added to attributes under a condition, before the tag's own `name`, or a condition in the tag chooses the name or the type
- **THEN** each of the names is registered (`internal/templgen` `TestLiteralTypes`, the rows `a name that may be there`; `TestLiteralPasswords`, the rows `a name in a condition`, `a type in a condition`)

#### Scenario: Character references in a constant attribute
- **WHEN** the tag writes `type="&#112;assword"` or `name="P&#105;n"`, also beside `f.Field`
- **THEN** they are read as `password` and `Pin`, and `Pin` is registered (`internal/templgen` `TestLiteralTypes`, the rows `a type of character references`, `a name of character references`, `such a type beside Field`)

#### Scenario: References that templ escapes
- **WHEN** an expression or a spread gives `"&#112;assword"` as a type, or `"P&#105;n"` as a name
- **THEN** they are not decoded: nothing is registered or withheld (`internal/templgen` `TestLiteralTypes`, the rows `references templ escapes`, `a name of references templ escapes`)

### Requirement: What a hand-written input registers and withholds
For an input that may have a `name`, with the values of its `type` as
generation sees them:

- the `type` read for certain and no `password` among its values: nothing SHALL
  be registered or withheld, whatever its name;
- `password` read for certain, and the `name` read for certain: the name SHALL
  be registered and nothing withheld, also where another value of the `type` is
  not certain;
- `password` among the values, and the `name` not read for certain: every
  `name` seen that is a field SHALL be registered and the values withheld;
- the `type` not read for certain and `password` seen only as a guess: every
  `name` seen that is a field SHALL be registered and the values withheld;
- the `type` not read for certain and no `password` seen: nothing SHALL be
  registered and the values withheld.

An input that certainly has no name SHALL register and withhold nothing.

The `name` that `f.Field` gives a password input SHALL be exempt from these
rules, since `f.Field` registers it itself or stops the block, unless its path
is only a guess, such as a constant of a file with build constraints: that path
SHALL be registered and the values withheld.

#### Scenario: Password and name read for certain
- **WHEN** an input has a `password` that generation reads for certain beside a value it cannot read, or a written `type="password"` and then a bound `type`
- **THEN** the name is registered and nothing is withheld (`internal/templgen` `TestLiteralTypes`, the rows `a password or what is unreadable`, `a bound type of a password`; `TestLiteralPasswords`, the row `a reactive type, a binding`)

#### Scenario: A password whose name is not read
- **WHEN** a password input's name is computed, bound, beside a key that is no constant, or of a string type of its own
- **THEN** the values are withheld, and the names seen are registered (`internal/templgen` `TestLiteralTypes`, the rows `a computed name, a followed type`, `a bound name of a password`, `a name beside a key not constant`, `a name of a string type of its own`)

#### Scenario: A name that only some builds compile
- **WHEN** a password input's name, or a row's by `f.Name`, is a constant of a file with a build constraint
- **THEN** `Pin`, or `Rows.0.Pin`, is registered and the values are withheld (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `a name of a tagged file`, `a row's name of a tagged file`)

#### Scenario: A password seen as a guess
- **WHEN** `password` is of a string type of its own, passed to a component in such a type or in attributes, given to a component that renders itself or sets the parameter, or added to attributes that another variable holds
- **THEN** the name is registered and the values are withheld (`internal/templgen` `TestLiteralTypes`, the rows `a password of a string type of its own`, `such a password of a component`, `a password in attributes passed in`, `a password of one that calls itself`, `a password of one that sets it`, `attributes seen by another name`)

#### Scenario: A password that only some builds compile
- **WHEN** an input's type is `password` by a constant or a function of a file with a build constraint
- **THEN** `Pin` is registered and the values are withheld (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `a password of a tagged file`, `a tagged function's password`)

#### Scenario: The path of f.Field on a password input
- **WHEN** `f.Field` on a password input takes a constant of a file with a build constraint, and then a constant of every build
- **THEN** both register `Pin`, and only the first withholds the values (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `a tagged file's name of Field`, `a name of Field in every build`)

#### Scenario: No name, or no field
- **WHEN** a password input has no name, or a name that is no field of the input
- **THEN** nothing is registered or withheld (`internal/templgen` `TestLiteralPasswords`, the rows `no name`, `a name that is no field`)

### Requirement: The notes about hand-written password inputs say first what a visitor sees
The note at an input that withholds the values SHALL read, `FORM` being the
form as the spread writes it and `TYPE` its input type without the package:
`after a failed submission the browser shows the form's initial values, not
what was typed, wherever it renders FORM.Values or FORM.Field itself on the 422
page (the HTML the server sent, and a submission in place, still show what was
typed): this <input> may be a password input, since generation cannot read its
name or its type, so no form of the input type TYPE, FORM among them, sends its
values with that page; write it with FORM.Field(path) and a constant type, before any
attributes that generation cannot read, or
give it a constant name (or f.Name with constant parts) and a type that is a
constant or that generation can follow to constants (docs/formfields.md, "A
password input written by hand"); name a password's field in ui.Sensitive in
any case`.

The note of a password input whose form's input type the generated code cannot
name SHALL read: `after a failed submission the browser shows this field empty,
not what was typed, wherever it renders FORM.Values itself, if the 422 page
holds the input as a password input, and may be sent what was typed if it does
not (a closed block): WHAT, written by hand, cannot be registered, since the
generated code cannot name its form's input type, TYPE (generic, declared in a
function, or unexported in another package); name its field in ui.Sensitive`,
`WHAT` being `the password input "PATH"`, or `an input that may be a
password's` where generation cannot read its name or type.

Where `TYPE` is a type parameter, the first note SHALL name, in place of `the
input type TYPE`, `the input types that the component NAME is called with (its
type parameter TYPE)`, and the second SHALL add `, a type parameter of the
component NAME` after `TYPE`. Where generation cannot tell which form the input
is in, the second SHALL say `the form's values` and name no type.

#### Scenario: The two notes
- **WHEN** `f`, of the input type `In`, has a password input of a computed name, and `k`, of the input type `Gen[int]`, has a password input `Pin` and one of a computed name
- **THEN** the three notes read as above, with `f` and `In`, then `k`, `Gen[int]` and `the password input "Pin"`, then `an input that may be a password's` (`internal/templgen` `TestWithheldNoteText`)

#### Scenario: The note as the command prints it
- **WHEN** `templstack generate` reads a form `f` of the input type `In` with a password input of a computed name
- **THEN** standard error holds the file, line and column, `note:` and the first note, and the exit status is 0 (`cmd/templstack` `TestWithheldValuesNote`)

#### Scenario: A generic form component
- **WHEN** a component with the type parameter `T` writes a form `h` with a password input of a computed name, and another is called with a form that the call does not show
- **THEN** the first note names `the input types that the component open is called with (its type parameter T), h among them`, and the second says `the form's values` and names no type (`internal/templgen` `TestWithheldNoteGeneric`)
