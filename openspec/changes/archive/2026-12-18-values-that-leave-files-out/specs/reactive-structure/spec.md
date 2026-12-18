## ADDED Requirements

### Requirement: Value helpers in a declaration
A `{{ x := F(...) }}` of a block or a view whose `F` is `If`, `Format`,
`Append`, `With`, `Without`, `ParseInt` or `ParseDecimal` of package `rx`
SHALL declare a plain value, as any expression's: these compute a value from
their arguments, which the browser computes as the server does, and declare
no state. Over state it SHALL declare the value of the first render, as
`{{ x := s.Get() }}` does. It SHALL do so in a component of the page's package
and of another package alike, and it SHALL NOT stop the view with
`declares F`.

#### Scenario: Declared with a helper
- **WHEN** a component called by a page declares `{{ verb := If(edit, "Atualizar", "Criar") }}`, `{{ count := Format(n) }}`, `{{ items := Append([]int{1}, n) }}` and `{{ parsed := ParseInt("12") }}`, another package's component declares one with `If`, and a page declares `{{ label := If(open.Get(), "open", "closed") }}` over state
- **THEN** the views build and their golden shows each as a plain value (`internal/templgen` `TestValueHelpers`)
