package api

import "github.com/yspoof/templstack/rx"

// Money is a struct with methods of value receivers.
type Money struct{ Cents int }

// Label writes the amount; it calls a method of its own type.
func (m Money) Label() string { return "$" + m.Units() }

// Units is the whole units of m, through a function.
func (m Money) Units() string { return units(m.Cents) }

func units(c int) string { return "u" + rx.Format(c/100) }

// Amount is a named int.
type Amount int

// Double returns twice a.
func (a Amount) Double() Amount { return a * 2 }

// Phase is a named string; its Label meets Money.Label.
type Phase string

// Label is the text of s.
func (s Phase) Label() string { return "[" + string(s) + "]" }

// Wallet is a slice type with a method that loops.
type Wallet []Money

// Total adds the cents of every entry.
func (w Wallet) Total() int {
	sum := 0
	for _, m := range w {
		sum += m.Cents
	}
	return sum
}

// Total is a function with the name of Wallet's method.
func Total(w Wallet) int { return len(w) }

// Priced holds Money as a field.
type Priced struct{ Price Money }

// Tagged embeds Money: Label is promoted from it.
type Tagged struct {
	Money
	Tag string
}

var (
	money   Money
	amount  Amount
	phase   Phase
	wallet  Wallet
	priced  Priced
	labeled Tagged
	monies  []Money
	at      int
)

// Methods calls methods of the package's types.
var Methods = map[string]any{
	"methodCall":     money.Label(),
	"methodExpr":     Money.Label(money),
	"methodField":    priced.Price.Label(),
	"methodIndex":    monies[at].Label(),
	"methodChain":    amount.Double().Double(),
	"methodSameName": money.Label() + phase.Label(),
	"methodAndFunc":  wallet.Total() + Total(wallet),
	"methodPromoted": labeled.Label(),
	"methodSignal":   Amount(count.Get()).Double(),
}
