package run

import "strconv"

// Money is a struct with methods of value receivers.
type Money struct{ Cents int }

// Label writes cents as units and two decimals, through Units, another
// method, and pad, a function.
func (m Money) Label() string {
	sign := ""
	c := m.Cents
	if c < 0 {
		sign = "-"
		c = -c
	}
	return sign + Money{Cents: c}.Units() + "," + pad(c%100)
}

// Units is the whole units of m.
func (m Money) Units() string { return strconv.Itoa(m.Cents / 100) }

func pad(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// Doubled changes its receiver, a copy, and returns the new cents.
func (m Money) Doubled() int {
	m.Cents *= 2
	m.Cents++
	return m.Cents
}

// Count is a named int.
type Count int

// Times wraps at 64 bits as Go's int does.
func (c Count) Times(k int) Count { return c * Count(k) }

// Plus adds k.
func (c Count) Plus(k Count) Count { return c + k }

// Half divides, and panics never: 2 is a constant.
func (c Count) Half() Count { return c / 2 }

// Per divides by k, which panics on zero.
func (c Count) Per(k int) Count { return c / Count(k) }

// Ratio is a named float64.
type Ratio float64

// Third divides r by 3.
func (r Ratio) Third() Ratio { return r / 3 }

// Flag is a named bool.
type Flag bool

// Not negates f.
func (f Flag) Not() Flag { return !f }

// Phase is a named string.
type Phase string

// Label switches on p.
func (p Phase) Label() string {
	switch p {
	case "draft":
		return "Draft"
	case "paid":
		return "Paid " + string(p)
	}
	return "?" + string(p)
}

// Purse is a slice type.
type Purse []Money

// Total loops over the entries, calling a method of each.
func (p Purse) Total() int {
	sum := 0
	for _, m := range p {
		sum += m.Doubled()
	}
	return sum
}

// Card embeds Money: Label is promoted.
type Card struct {
	Money
	Name string
}

// MethodStruct calls a method that calls another method and a function.
func MethodStruct(n int) string {
	m := Money{Cents: n}
	return m.Label() + "|" + Money.Label(Money{Cents: n * 3})
}

// MethodCopy: the receiver is a copy; the caller's value stays.
func MethodCopy(n int) string {
	m := Money{Cents: n}
	d := m.Doubled()
	e := m.Doubled()
	return strconv.Itoa(m.Cents) + "/" + strconv.Itoa(d) + "/" + strconv.Itoa(e)
}

// MethodInt chains methods of a named int at the 64-bit edges.
func MethodInt(n int) int {
	c := Count(n)
	return int(c.Times(3).Plus(Count(n)).Half())
}

// MethodPanics divides by zero inside a method.
func MethodPanics(n int) int {
	return int(Count(100).Per(n))
}

// MethodScalars calls methods of a named float64, bool and string.
func MethodScalars(n int) string {
	r := Ratio(n)
	f := Flag(n > 2)
	p := Phase("draft")
	if n > 0 {
		p = "paid"
	}
	if n > 5 {
		p = Phase(strconv.Itoa(n))
	}
	out := p.Label()
	if f.Not().Not() {
		out += "!"
	}
	if r.Third() > 1 {
		out += "+"
	}
	return out
}

// MethodSlice calls a method of a slice type and an element's method.
func MethodSlice(n int) int {
	p := Purse{{Cents: n}, {Cents: 2 * n}, {Cents: -n}}
	return p.Total()*1000 + p[1].Doubled()
}

// MethodPromoted calls a method promoted from an embedded field.
func MethodPromoted(c Card) string {
	suffix := "!"
	return c.Label() + c.Money.Units() + suffix
}
