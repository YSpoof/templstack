package rejected

import "fmt"

// Add has a pointer receiver: it could change its caller's value.
func (o *Bill) Add(n int) int { return o.Cents + n }

// Rated reads a package variable.
func (o Bill) Rated() int { return o.Cents * rate }

// Num calls itself through Even and Odd.
type Num int

// Even calls Odd.
func (n Num) Even() bool {
	if n == 0 {
		return true
	}
	return (n - 1).Odd()
}

// Odd calls Even.
func (n Num) Odd() bool {
	if n == 0 {
		return false
	}
	return (n - 1).Even()
}

// Labeler is an interface of the package.
type Labeler interface{ Label() string }

// PointerCard promotes Total through an embedded pointer.
type PointerCard struct{ *Bill }

// inner is unexported; HiddenCard promotes Get from it.
type inner struct{ N int }

// Get is a method of an unexported type.
func (i inner) Get() int { return i.N }

// HiddenCard embeds an unexported type.
type HiddenCard struct{ inner }

// Box is generic.
type Box[T any] struct{ V T }

// Get is a method of a generic type.
func (b Box[T]) Get() T { return b.V }

// Len is a method of a type with an unexported field.
func (h Hidden) Len() int { return h.secret }

// viaAdd calls a method with a pointer receiver from its body.
func viaAdd(o Bill) int { return o.Add(1) }

// Stock holds a sized integer: a value of translated code only, which
// does not travel.
type Stock struct{ Units int64 }

// Count is a method of Stock.
func (s Stock) Count() int { return int(s.Units) }

// StockCard embeds Stock: Count is promoted from it.
type StockCard struct {
	Stock
	Name string
}

var (
	billp      *Bill
	stringer   fmt.Stringer
	labeler    Labeler
	pointCard  PointerCard
	hiddenCard HiddenCard
	stockCard  StockCard
	boxed      Box[int]
)

// Methods calls methods that cannot be translated.
var Methods = []any{
	func() int { return bill.Add(1) },              // want "the method Bill.Add has a pointer receiver: a template calls methods with value receivers only; declare it on Bill, or write a function"
	func() int { return viaAdd(bill) },             // want "in function viaAdd: the method Bill.Add has a pointer receiver"
	func() int { return billp.Total() },            // want "calling billp.Total through a pointer is not supported in a reactive expression; pass the value"
	func() int { return (*Bill).Total(billp) },     // want "calling (*Bill).Total through a pointer is not supported"
	func() string { return stringer.String() },     // want "calling stringer.String through an interface, whose method is chosen at run time, is not supported"
	func() string { return labeler.Label() },       // want "calling labeler.Label through an interface"
	func() int { return pointCard.Total() },        // want "calling pointCard.Total, promoted through the embedded pointer *Bill, is not supported"
	func() int { return hiddenCard.Get() },         // want "calling hiddenCard.Get, promoted from the unexported embedded field inner, is not supported"
	func() int { return stockCard.Count() },        // want "capturing stockCard.Stock of type rejected.Stock with the field Stock.Units of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)"
	func() int { return boxed.Get() },              // want "calling method Box.Get of the generic type Box is not supported"
	func() int { return hidden.Len() },             // want "receiver of Hidden.Len of type rejected.Hidden with the unexported field secret of rejected.Hidden is not supported"
	func() int { return bill.Rated() },             // want "in method Bill.Rated: using package variable rate is not supported"
	func() bool { return Num(3).Even() },           // want "in method Num.Odd: recursive call of Num.Even through Num.Odd is not supported"
	func() int { f := bill.Total; return f() },     // want "using method Bill.Total except to call it"
	func() int { f := Bill.Total; return f(bill) }, // want "using method Bill.Total except to call it"
}

// PromotedSized is refused where captures travel only (BrowserLocals).
var PromotedSized = map[string]any{"promotedSized": stockCard.Count()}
