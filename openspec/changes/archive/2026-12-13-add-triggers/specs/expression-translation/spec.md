# Spec Delta

## ADDED Requirements

### Requirement: Handlers of two ints
A handler of type `func(int, int)`, the function of `on.SizeChange`, SHALL be
translated with its two parameters in order, receiving 64-bit integers.

#### Scenario: Width and height
- **WHEN** `on.SizeChange(func(w, h int) { area.Set(w * h) })` gets 200 and 50
- **THEN** `area` holds 10000
