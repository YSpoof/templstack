package cases

import "github.com/yspoof/templstack/rx"

// Address is a struct nested in Person.
type Address struct {
	City string
}

// Person has a field of every kind: scalar, slice and struct.
type Person struct {
	Name string
	Age  int
	Tags []string
	Home Address
}

// Point is comparable and holds floats, so not-a-number fields occur.
type Point struct {
	X, Y float64
}

// Vector has the same underlying type as Point.
type Vector Point

// Line nests comparable structs.
type Line struct {
	From, To Point
	Label    string
}

// Maß has field names outside ASCII, one of a named float type.
type Maß struct {
	Größe   int
	Ölstand Celsius
}

// Words is a named slice type.
type Words []string

// Composite covers structs and slices: value semantics, read-only slices,
// the ui helpers and index panics.
var Composite = map[string]any{
	"compositeFieldRead":         func(p Person) string { return p.Name },
	"compositeNestedFieldRead":   func(p Person) string { return p.Home.City },
	"compositeKeyedLiteral":      func(name string, age int) Person { return Person{Age: age, Name: name} },
	"compositePositionalLiteral": func(x, y float64) Point { return Point{x, y} },
	"compositeElidedLiteral":     func(x float64) []Point { return []Point{{X: x}, {}, {x, -x}} },
	"compositeFieldAssign": func(p Person, name string) Person {
		p.Name = name
		p.Home.City = name + "!"
		p.Age++
		p.Age *= 2
		return p
	},
	"compositeOriginalParam": func(p Person) string {
		q := p
		q.Name = "changed"
		return p.Name + q.Name
	},
	"compositeOriginalSignal": func(s rx.Signal[Person]) string {
		p := s.Get()
		p.Name = "changed"
		return s.Get().Name
	},
	"compositeOriginalElement": func(ps []Point) []Point {
		for _, p := range ps {
			p.X = 99
			_ = p
		}
		if len(ps) > 0 {
			q := ps[0]
			q.Y = 99
			_ = q
		}
		return ps
	},
	"compositePassReturn": func(p Person) Person {
		rename := func(q Person) Person {
			q.Name = q.Name + "?"
			return q
		}
		r := rename(p)
		return Person{Name: p.Name + r.Name, Age: r.Age, Home: r.Home}
	},
	"compositeEqual":         func(a, b Point) bool { return a == b },
	"compositeEqualNested":   func(a, b Line) bool { return a != b },
	"compositeEqualStrings":  func(a Address, b string) bool { return a == Address{City: b} },
	"compositeEqualSelf":     func(a Point) bool { return a == a },
	"compositeSliceLiteral":  func(a, b int) []int { return []int{a, b, a + b} },
	"compositeLen":           func(s []string) int { return len(s) },
	"compositeIndex":         func(s []int, i int) int { return s[i] },
	"compositeIndexConstant": func(s []int) int { return s[2] },
	// Two operations that panic with different messages: Go's compiler runs
	// them left to right, as JavaScript does, and these cases pin that.
	"compositeTwoIndexPanics":    func(s []int, i, j int) int { return s[i] + s[j] },
	"compositeIndexThenDivision": func(s []int, i, d int) int { return s[i] + 10/d },
	"compositeDivisionThenIndex": func(s []int, i, d int) int { return 10/d + s[i] },
	// Near the boundary of the order rule: Go moves calls ahead with their
	// arguments, which matches JavaScript when the call comes first.
	"compositeIndexInsideIf":  func(c bool, s []int, i int) int { return rx.If(c, s[i], -1) },
	"compositeIfThenIndex":    func(c bool, s []int, i int) int { return rx.If(c, s[i], 0) + s[2] },
	"compositeTwoIndexesInIf": func(c bool, s []int, i int) int { return rx.If(c, s[i], s[2]) },
	"compositeNestedIfFirst":  func(c bool, s []int, i int) int { return rx.If(c, rx.If(c, s[2], 0), s[i]) },
	"compositeGetBesideIndex": func(sig rx.Signal[int], s []int) int { return s[1] + sig.Get() },
	"compositeLenBesideIndex": func(s []int, i int) int { return s[i] + len(s) },
	"compositeIfWithoutPanic": func(c bool, s []int, i int) int { return s[i] + rx.If(c, 1, 0)*s[0] },
	"compositeRangeIndexValue": func(s []int) int {
		total := 0
		for i, v := range s {
			total += i * v
		}
		return total
	},
	"compositeRangeValue": func(s []string) string {
		out := ""
		for _, v := range s {
			out += v
		}
		return out
	},
	"compositeRangeIndex": func(s []float64) int {
		n := 0
		for i := range s {
			n += i + 1
		}
		for range s {
			n *= 2
		}
		return n
	},
	"compositeRangeBreakContinue": func(s []int) int {
		total := 0
		for _, v := range s {
			if v < 0 {
				continue
			}
			if v > 100 {
				break
			}
			total += v
		}
		return total
	},
	"compositeRangeStructSum": func(ps []Point) float64 {
		sum := 0.0
		for _, p := range ps {
			sum += p.X
		}
		return sum
	},
	// The closure changes the value of its own iteration only.
	"compositeRangeClosure": func(s []int) int {
		total := 0
		for i, v := range s {
			double := func() { v = v * 2 }
			double()
			total += v + i
		}
		return total
	},
	"compositeAppend":       func(s []int, v int) []int { return rx.Append(s, v, v+1) },
	"compositeAppendSpread": func(a, b []string) []string { return rx.Append(a, b...) },
	"compositeWith":         func(s []string, i int) []string { return rx.With(s, i, "x") },
	"compositeWithout":      func(s []int, i int) []int { return rx.Without(s, i) },
	"compositeHelperInput": func(s []int) []int {
		t := rx.Append(s, 1)
		_ = rx.With(t, 0, 7)
		return t
	},
	"compositeSignalStruct": func(s rx.Signal[Person]) {
		p := s.Get()
		p.Age = p.Age + 1
		p.Tags = rx.Append(p.Tags, "new")
		s.Set(p)
	},
	"compositeSignalSlice":       func(s rx.Signal[[]int], v int) { s.Set(rx.Append(s.Get(), v)) },
	"compositeSignalSliceStruct": func(s rx.Signal[[]Point]) float64 { return float64(len(s.Get())) },
	// The copy shares the slice, which nobody can change.
	"compositeSliceFieldShared": func(p Person) []string {
		q := p
		q.Name = "x"
		return q.Tags
	},
	"compositeZeroStruct":         func() Person { var p Person; return p },
	"compositeZeroSlice":          func() []int { var s []int; return s },
	"compositeConversion":         func(p Point) Vector { return Vector(p) },
	"compositeNonASCIIFields":     func(m Maß) float64 { return float64(m.Größe) + float64(m.Ölstand) },
	"compositeSliceOfStructsSize": func(ps []Person) int { return len(ps) },
	"compositeNamedSlice":         func(n Words) Words { return rx.Append(n, "z") },
}

// DerivedValues covers reading an rx.Computed.
var DerivedValues = map[string]any{
	"derivedRead":         func(total rx.Computed[int]) int { return total.Get() + 1 },
	"derivedBesideSignal": func(total rx.Computed[int], count rx.Signal[int]) { count.Set(count.Get() + total.Get()) },
	"derivedStructField":  func(p rx.Computed[Person]) string { return p.Get().Name + p.Get().Home.City },
}
