package rejected

// Counts is a map: no value type, so no receiver of a method a template
// calls.
type Counts map[string]int

// Size has a receiver whose underlying type is a map.
func (c Counts) Size() int { return len(c) }

// Signals is a channel: no value type either.
type Signals chan int

// Cap has a receiver whose underlying type is a channel.
func (s Signals) Cap() int { return cap(s) }

// Pay is a method of Bill with no result: what a handler would run.
func (o Bill) Pay() {}

// Ticket embeds Bill: Total is promoted from it, and a Ticket is no value
// (an embedded field), so its receiver must be a variable declared outside
// the expression or a field path of one.
type Ticket struct {
	Bill
	Seat string
}

// makeTicket returns a Ticket.
func makeTicket() Ticket { return Ticket{} }

var (
	counts  Counts
	signals Signals
	tickets []Ticket
)

// Receivers calls methods whose receiver cannot be one in a template.
var Receivers = []any{
	func() int { return counts.Size() },              // want "receiver of Counts.Size of type rejected.Counts is not supported"
	func() int { return signals.Cap() },              // want "receiver of Signals.Cap of type rejected.Signals is not supported"
	func() int { return makeTicket().Total() },       // want "result of makeTicket of type rejected.Ticket is not supported"
	func() int { return tickets[0].Total() },         // want "indexing a []rejected.Ticket is not supported"
	func() int { return Ticket{Bill: bill}.Total() }, // want "composite literal of type rejected.Ticket with the embedded field Bill of rejected.Ticket is not supported"
	func(t Ticket) int { return t.Total() },          // want "parameter of type rejected.Ticket with the embedded field Bill of rejected.Ticket is not supported"
	bill.Pay,                                         // want "using method Bill.Pay except to call it"
	func() func() { return bill.Pay },                // want "using method Bill.Pay except to call it"
	func() int { var t Ticket; return t.Total() },    // want "var of type rejected.Ticket with the embedded field Bill of rejected.Ticket is not supported"
}
