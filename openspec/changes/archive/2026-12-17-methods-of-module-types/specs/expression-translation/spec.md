## ADDED Requirements

### Requirement: Methods of module types are functions of their receiver
A method with a value receiver, declared on a named type of the expression's package or of a package of the module that `Sources` gives, SHALL be translated as a function whose first parameter is the receiver, named after its type and its name, `Money$Label`, and defined once per expression as a function is. The forms `x.M(...)`, the method expression `T.M(x, ...)`, a receiver that is a field (captured as a field path), an element, the result of a call or a signal's value SHALL give the same function. A method's body SHALL follow every rule of a called function, the receiver counting as a parameter, and a method SHALL call other methods and functions. Two types with a method of one name, and a method and a function of one name, SHALL be separate functions.

#### Scenario: A call and a method expression
- **WHEN** `money.Label()` and `Money.Label(money)` are translated, `Label` calling the method `Units`, which calls the function `units`
- **THEN** both give `(money) => { const Money$Label = (m) => { return ("$" + Money$Units(m)); }; const Money$Units = (m$1) => { return units(m$1.Cents); }; const units = (c) => { return ("u" + $.text($.div(c, 100n))); }; return Money$Label(money); }` and capture `money`

#### Scenario: A field, an element and a chain
- **WHEN** `priced.Price.Label()`, `monies[at].Label()` and `amount.Double().Double()` are translated
- **THEN** the receivers are the capture `priced_Price` (a field path, expression `priced.Price`), `$.index(monies, at)` and `Amount$Double(Amount$Double(amount))`

#### Scenario: A signal's value
- **WHEN** `Amount(count.Get()).Double()` is translated
- **THEN** the output is `(count) => { const Amount$Double = (a) => { return $.mul(a, 2n); }; return Amount$Double(count.get()); }`

#### Scenario: A method name two types share
- **WHEN** `money.Label() + phase.Label()` is translated, `Money` a struct and `Phase` a string
- **THEN** the output defines `Money$Label` and `Phase$Label`, two functions

#### Scenario: A method and a function of one name
- **WHEN** `wallet.Total() + Total(wallet)` is translated, `Total` a method of the slice type `Wallet` and a function
- **THEN** the output defines `Wallet$Total` and `Total`, and calls each

### Requirement: Promoted methods
A method promoted from an embedded field, `card.Label()` for `type Card struct{ Money }`, SHALL be called on that field: `Money$Label(card_Money)`, with `card.Money` captured as a field path. A struct with an embedded field is no value the browser holds, so the receiver SHALL be a variable of the template or a field path of one.

#### Scenario: A promoted method
- **WHEN** `labeled.Label()` is translated, `Label` promoted from the embedded `Money` of `labeled`
- **THEN** the output calls `Money$Label(labeled_Money)`, captures `Money` with the expression `labeled.Money`

#### Scenario: Promoted, run
- **WHEN** the program `MethodPromoted` calls `c.Label()` and `c.Money.Units()` on a `Card` and runs in Go and in Node
- **THEN** both give the same text for a card with 1234 cents and for the zero card

### Requirement: Methods of other packages of the module
A method of a type of another package of the module SHALL be named after its package, its type and its name, `masks$Mask$Apply`, and defined once per expression under the rules of the functions of other packages.

#### Scenario: Another package's method
- **WHEN** `m.Apply(s)` and `masks.Mask.Apply(m, s)` are translated
- **THEN** both give `(m$1, s$1) => { const masks$Mask$Apply = (m, s) => { return s; }; return masks$Mask$Apply(m$1, s$1); }`

#### Scenario: A method that calls the package's function
- **WHEN** `item.Label()` is translated, a method of `masks.Item` that calls `masks.Tag`
- **THEN** the output defines `masks$Item$Label` and `masks$Tag` and returns `masks$Item$Label(item)`

### Requirement: The receiver is a copy
A method's receiver SHALL be a copy, as in Go: a method that assigns to its receiver's field SHALL change its own copy only.

#### Scenario: A method that changes its receiver
- **WHEN** the program `MethodCopy` calls `m.Doubled()` twice on a `Money{Cents: n}` and writes `m.Cents` and the two results, and runs in Go and in Node
- **THEN** both write the same text for 0, 3 and -4: the caller's cents stay

### Requirement: Methods give Go's results
A method of a struct, a named `int`, `float64`, `bool`, `string` or a slice type SHALL give the result Go gives, for each value of a run table: 64-bit wrapping of a named `int`, the run-time panic of an integer division by zero in a method, methods that call methods and functions, and the loop of a slice type's method over its entries.

#### Scenario: Structs and calls of methods
- **WHEN** `MethodStruct` calls `m.Label()` (which calls `Units` and a function) and `Money.Label(...)` for 0, 5, 1234, -1234 and -7
- **THEN** Node gives Go's text for each

#### Scenario: A named int at the 64-bit edges
- **WHEN** `MethodInt` chains `Times`, `Plus` and `Half` of a named int for 0, 7, -7, the largest and the smallest `int` and 2^62
- **THEN** Node gives Go's result for each

#### Scenario: A division by zero
- **WHEN** `MethodPanics` divides by the argument inside a method for 0, 3 and -7
- **THEN** Node and Go agree, the zero giving the same outcome (a panic) in both

#### Scenario: Scalar types
- **WHEN** `MethodScalars` calls methods of a named `float64`, `bool` and `string` for 0, 1, 3, 4 and 9
- **THEN** Node gives Go's text for each

#### Scenario: A slice type
- **WHEN** `MethodSlice` calls the method of a slice type that loops over its entries calling a method of each, and an element's method, for 0, 2 and -5
- **THEN** Node gives Go's result for each

### Requirement: Methods that cannot be translated
A method SHALL be refused, naming what stops it and what to write instead, when: it has a pointer receiver (`the method Bill.Add has a pointer receiver: a template calls methods with value receivers only; declare it on Bill, or write a function`, also when a function called from the expression calls it, in which case the message starts `in function viaAdd:`); it is called through a pointer (`calling billp.Total through a pointer is not supported in a reactive expression; pass the value`, also the method expression `(*Bill).Total(billp)`); it is called through an interface (`calling stringer.String through an interface, whose method is chosen at run time, is not supported in a reactive expression; call it on a value of its concrete type`); it is promoted through an embedded pointer (`calling pointCard.Total, promoted through the embedded pointer *Bill, is not supported`) or from an unexported embedded field (`calling hiddenCard.Get, promoted from the unexported embedded field inner, is not supported`); it is a method of a generic type (`calling method Box.Get of the generic type Box is not supported`); its receiver's type has an unexported field (`receiver of Hidden.Len of type rejected.Hidden with the unexported field secret of rejected.Hidden is not supported`); its body reads a package variable (`in method Bill.Rated: using package variable rate is not supported`) or calls itself through other methods (`in method Num.Odd: recursive call of Num.Even through Num.Odd is not supported`); or it is used other than by calling it, as a method value or a method expression kept in a variable (`using method Bill.Total except to call it`). A rejection in a method's body SHALL name the method.

#### Scenario: A pointer receiver
- **WHEN** `bill.Add(1)` is translated, `Add` declared on `*Bill`, and `viaAdd(bill)` whose body calls it
- **THEN** the errors are `the method Bill.Add has a pointer receiver: a template calls methods with value receivers only; declare it on Bill, or write a function` and `in function viaAdd: the method Bill.Add has a pointer receiver...`

#### Scenario: Through a pointer
- **WHEN** `billp.Total()` and `(*Bill).Total(billp)` are translated, `billp` a `*Bill`
- **THEN** the errors are `calling billp.Total through a pointer is not supported in a reactive expression; pass the value` and one that starts `calling (*Bill).Total through a pointer is not supported`

#### Scenario: Through an interface
- **WHEN** `stringer.String()` and `labeler.Label()` are translated, `stringer` a `fmt.Stringer` and `labeler` an interface of the package
- **THEN** the errors say `calling stringer.String through an interface, whose method is chosen at run time, is not supported` and `calling labeler.Label through an interface`

#### Scenario: Promoted from a pointer or an unexported field
- **WHEN** `pointCard.Total()` and `hiddenCard.Get()` are translated
- **THEN** the errors are `calling pointCard.Total, promoted through the embedded pointer *Bill, is not supported` and `calling hiddenCard.Get, promoted from the unexported embedded field inner, is not supported`

#### Scenario: A generic type and a hidden field
- **WHEN** `boxed.Get()` and `hidden.Len()` are translated
- **THEN** the errors are `calling method Box.Get of the generic type Box is not supported` and `receiver of Hidden.Len of type rejected.Hidden with the unexported field secret of rejected.Hidden is not supported`

#### Scenario: A body that is refused
- **WHEN** `bill.Rated()` is translated, reading a package variable, and `Num(3).Even()`, whose `Even` and `Odd` call each other
- **THEN** the errors are `in method Bill.Rated: using package variable rate is not supported` and `in method Num.Odd: recursive call of Num.Even through Num.Odd is not supported`

#### Scenario: A method that is not called
- **WHEN** `f := bill.Total; return f()` and `f := Bill.Total; return f(bill)` are translated
- **THEN** both errors read `using method Bill.Total except to call it`

#### Scenario: A pointer receiver of another package
- **WHEN** `m.Grow()` is translated, `Grow` declared on `*masks.Mask`
- **THEN** the error is `the method masks.Mask.Grow has a pointer receiver: a template calls methods with value receivers only; declare it on Mask, or write a function`
