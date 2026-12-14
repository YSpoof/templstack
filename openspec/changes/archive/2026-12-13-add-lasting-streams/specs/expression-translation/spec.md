## ADDED Requirements

### Requirement: Each in a trigger handler
`s.Each(...)` in the handler of a trigger (`on.Visible`, `on.Interval`,
`on.SizeChange`) SHALL be translated as in an event handler, with the same
rules, so a stream starts without a click.

#### Scenario: Stream started when visible
- **WHEN** a template holds `on.Visible(func() { Ticks.Each(func(v int) { n.Set(v) }) }, on.Once)`
- **THEN** generation succeeds and the trigger's expression is `(Ticks, n) => async () => { (await Ticks.each((v) => { n.set(v); })); }`
