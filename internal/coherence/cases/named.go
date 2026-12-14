package cases

// Celsius is a named type that must behave as its underlying float64.
type Celsius float64

// Count is a named type that must behave as its underlying int.
type Count int

// Label is a named type that must behave as its underlying string.
type Label string

// Flag is a named type that must behave as its underlying bool.
type Flag bool

// Named covers named types of the four scalar types and conversions between
// types with the same underlying type.
var Named = map[string]any{
	"namedFloatAdd":     func(a, b Celsius) Celsius { return a + b },
	"namedIntDiv":       func(a, b Count) Count { return a / b },
	"namedStringConcat": func(a, b Label) Label { return a + b },
	"namedBoolNot":      func(a Flag) Flag { return !a },
	"namedStringLess":   func(a, b Label) bool { return a < b },
	"namedToUnderlying": func(c Celsius) float64 { return float64(c) },
	"namedFromFloat":    func(x float64) Celsius { return Celsius(x) },
	"namedIntToFloat":   func(n Count) float64 { return float64(n) },
	"namedStringLen":    func(s Label) int { return len(s) },
}
