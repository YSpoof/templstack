package api

import (
	"maps"
	"time"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// Row could be captured as a whole; an expression that only reads its
// fields captures the fields it reads.
type Row struct {
	ID    int
	Name  string
	Price int
	Owner Person
}

// Person is a struct field of Row.
type Person struct{ Name, Mail string }

// Stamped holds a field that cannot travel, a time.Time, beside one that
// can.
type Stamped struct {
	ID int
	At time.Time
}

// EmbedRow promotes ID from the embedded RowBase; PtrRow through a pointer.
type (
	EmbedRow struct {
		RowBase
		Name string
	}
	PtrRow struct {
		*RowBase
		Name string
	}
	RowBase struct{ ID int }
)

var (
	pick    rx.Signal[int]
	picked  rx.Signal[string]
	pickRow rx.Signal[Row]
	row     Row
	rowB    Row
	rowPtr  *Row
	stamped Stamped
	er      EmbedRow
	pr      PtrRow
)

// sameRow takes a whole row: passing row to it uses the whole value.
func sameRow(a, b Row) bool { return a.ID == b.ID && a.Name == b.Name }

// cents formats an amount in cents.
func cents(n int) string { return rx.Format(n/100) + "." + rx.Format(n%100) }

// FieldCaptures maps a test name to an expression that reads fields of a
// captured struct.
var FieldCaptures = map[string]any{
	"fieldOne":       pick.Get() == row.ID,
	"fieldTwo":       rx.Format(row.ID) + row.Name,
	"fieldNested":    row.Owner.Name,
	"fieldTwice":     row.ID + row.ID,
	"fieldSubStruct": row.Owner == rowB.Owner,
	"fieldWhole":     sameRow(row, rowB),
	"fieldMixed":     sameRow(row, rowB) && row.ID > 0 && rowB.Name != "",
	"fieldPointer":   rowPtr.ID,
	"fieldEmbedded":  er.ID + 1,
	"fieldEmbedPtr":  pr.ID,
	"fieldAfter":     func() { ui.After(time.Second, func() { pick.Set(row.ID) }) },
	"fieldArgument":  cents(row.Price),
	"fieldSibling":   stamped.ID,
	"fieldStampedAt": stamped.At.IsZero(),
	"fieldStampedAs": stamped.At == time.Time{},
	"fieldStamped":   stamped == Stamped{},
	"fieldSignal":    pickRow.Get().ID == row.ID,
}

// fieldRows stands for a template component that takes a row as a
// parameter and ranges over rows: both are captured variables.
func fieldRows(card Row, rows []Row) map[string]any {
	cases := map[string]any{"fieldParam": func() { picked.Set(card.Owner.Name) }}
	for _, r := range rows {
		maps.Copy(cases, map[string]any{"fieldLoop": func() { pick.Set(r.ID) }})
		id := r.ID
		maps.Copy(cases, map[string]any{"fieldByHand": func() { pick.Set(id) }})
		choose := func() { pick.Set(r.ID) }
		maps.Copy(cases, map[string]any{"fieldShared": func() { choose() }})
		chooseParen := func() { pick.Set((r).ID) }
		maps.Copy(cases, map[string]any{"fieldSharedParen": func() { chooseParen() }})
	}
	return cases
}
