// Package optionalcapture holds expressions that capture an optional
// string, a *string, which travels as null or the string (type ?t, code o).
package optionalcapture

import (
	"strconv"

	"github.com/yspoof/templstack/rx"
)

var (
	lang  *string
	shown rx.Signal[string]

	agree   *bool
	count   *int
	rate    *float64
	wide    *int64
	choice  Choice
	picks   []*int
	chosen  rx.Signal[*bool]
	choices rx.Signal[[]Choice]
)

// Choice holds optional values, which travel as null or the scalar.
type Choice struct {
	News  *bool
	Count *int
	Rate  *float64
	Note  *string
}

// Cases maps a test name to the expression under test.
var Cases = map[string]any{
	// A handler that captures the optional string.
	"handler": func() { shown.Set(*lang) },
	// A function value that captures it, given to a component.
	"funcValue": func(n int) string {
		if lang == nil {
			return "/" + strconv.Itoa(n)
		}
		return "/" + *lang + "/" + strconv.Itoa(n)
	},
	// Captures of optional values of every scalar, a struct and a slice of
	// them, and signals that hold them.
	"values": func() bool {
		return agree != nil && *agree && count != nil && rate != nil && choice.News == nil && len(picks) > 0 && chosen.Get() != nil && len(choices.Get()) > 0
	},
	// A handler that sets a signal of an optional bool to nil and to a
	// value of another.
	"setOptional": func() {
		chosen.Set(nil)
		chosen.Set(choice.News)
	},
	// An optional int64 is a value of translated code but does not travel.
	"wide": func() bool { return wide != nil },
}
