package api

import "github.com/yspoof/templstack/rx"

// Address is a nested struct.
type Address struct {
	City string
}

// User is a struct with every kind of field.
type User struct {
	Name    string
	Age     int
	Tags    []string
	Address Address
}

// Point is comparable.
type Point struct {
	X, Y float64
}

// Item has a price to sum.
type Item struct {
	Price int
}

var (
	user  rx.Signal[User]
	tags  rx.Signal[[]string]
	users []User
	// deepest nests slices and structs as deep as the value codec allows.
	deepest [][][][][][][]struct{}
)

// Composite maps a test name to an expression with structs and slices.
var Composite = map[string]any{
	"signalStructCopy": func() {
		u := user.Get()
		u.Name = "x"
		user.Set(u)
	},
	"rangeSum": func(items []Item) int {
		total := 0
		for _, it := range items {
			total += it.Price
		}
		return total
	},
	"rangeIndex": func(s []string) int {
		n := 0
		for i := range s {
			n += i
		}
		for range s {
			n++
		}
		return n
	},
	"appendSignal":  func() { tags.Set(rx.Append(tags.Get(), "new")) },
	"appendSpread":  func(a, b []int) []int { return rx.Append(a, b...) },
	"withWithout":   func(s []int) []int { return rx.Without(rx.With(s, 0, 9), 1) },
	"nestedAssign":  func(u User) User { u.Address.City = "x"; u.Age++; u.Age *= 2; return u },
	"keyedLiteral":  func() User { return User{Age: 3, Name: "a"} },
	"positional":    func() Point { return Point{1, 2.5} },
	"sliceLiteral":  func() []Point { return []Point{{X: 1}, {}} },
	"structEqual":   func(a, b Point) bool { return a == b && a != Point{} },
	"index":         func(s []int, i int) int { return s[i] + len(s) },
	"zeroComposite": func() int { var u User; var s []int; return len(u.Tags) + len(s) + u.Age },
	"typesCapture":  func() int { return len(users) + len(user.Get().Tags) },
	"deepest":       func() int { return len(deepest) },
}
